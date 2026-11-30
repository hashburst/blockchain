package blockchain

import (
	"bytes"
	"compress/gzip"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"hashburst/consensus"
	"hashburst/hvm"
)

// RecoveryCheckpointV3Artifact is sanitized administrative metadata for a
// node-local staged recovery checkpoint. Path never identifies a portable
// bootstrap artifact: the authenticated payload remains bound to storage.dir.
type RecoveryCheckpointV3Artifact struct {
	Path    string
	Height  int
	Version int
	Slot    int
}

func (bc *Blockchain) stagedRecoveryCheckpointV3Path() string {
	return filepath.Join(bc.storage.dir, ".recovery-checkpoint-v3.staged")
}

// RecoveryCheckpointV3StagePath returns the fixed node-local staging path.
func (bc *Blockchain) RecoveryCheckpointV3StagePath() string {
	return bc.stagedRecoveryCheckpointV3Path()
}

func (bc *Blockchain) readRecoveryCheckpointV3Path(path string, key []byte) (*recoveryCheckpoint, error) {
	if bc.storage == nil || filepath.Clean(path) != path || filepath.Dir(path) != bc.storage.dir {
		return nil, fmt.Errorf("checkpoint path outside node-local storage")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() < 33 || info.Size() > checkpointMaxBytes {
		return nil, fmt.Errorf("invalid checkpoint file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(data[32:])
	if !hmac.Equal(data[:32], mac.Sum(nil)) {
		return nil, fmt.Errorf("checkpoint authentication failed")
	}
	zr, err := gzip.NewReader(bytes.NewReader(data[32:]))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(zr, checkpointMaxBytes+1))
	closeErr := zr.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if len(raw) > checkpointMaxBytes {
		return nil, fmt.Errorf("checkpoint expansion exceeds budget")
	}
	var cp recoveryCheckpoint
	if err = gob.NewDecoder(bytes.NewReader(raw)).Decode(&cp); err != nil {
		return nil, err
	}
	if cp.Version != checkpointFormat || cp.Config != bc.recoveryConfigHash() ||
		cp.Height < 1 || cp.Height >= bc.blockCountLocked()-evmReadHistoryLimit {
		return nil, fmt.Errorf("checkpoint version/config/height/window mismatch")
	}
	binding, err := bc.checkpointBinding()
	if err != nil {
		return nil, err
	}
	if cp.NodeBinding != binding {
		return nil, fmt.Errorf("checkpoint belongs to another node")
	}
	b, err := bc.blockAtLocked(cp.Height)
	if err != nil {
		return nil, err
	}
	if cp.Hash != b.Hash || b.FinalityCertificate == nil {
		return nil, fmt.Errorf("checkpoint head mismatch")
	}
	n, digest, _, err := checkpointPrefix(bc.storage, cp.Height, 0, nil)
	if err != nil {
		return nil, err
	}
	if n != cp.PrefixBytes || digest != cp.PrefixHash {
		return nil, fmt.Errorf("checkpoint chain prefix changed")
	}

	st := NewState()
	st.balances = cp.Balances
	st.sequences = cp.Sequences
	st.consumedImports = cp.ConsumedImports
	if st.Root() != b.HBTStateRoot {
		return nil, fmt.Errorf("checkpoint native root mismatch")
	}
	hs := hvm.NewStateDB()
	for k, v := range cp.HVM {
		hs.Set(k, v)
	}
	if hs.Root() != b.HVMStateRoot {
		return nil, fmt.Errorf("checkpoint HVM root mismatch")
	}
	if _, err = consensus.RestoreCheckpoint(bc.v2Config.Validator, cp.Validators, b.ValidatorStateRoot); err != nil {
		return nil, err
	}
	st.evm, err = restoreCheckpointEVM(cp.EVM)
	if err != nil {
		return nil, err
	}
	if err = checkEVMCommitments(b, st); err != nil {
		return nil, err
	}
	if _, err = consensus.RestoreMembershipState(cp.Membership); err != nil {
		return nil, fmt.Errorf("checkpoint membership state: %w", err)
	}
	return &cp, nil
}

// VerifyStagedRecoveryCheckpointV3 performs the same authentication, binding,
// canonical-prefix and projection-root checks required before installation.
func (bc *Blockchain) VerifyStagedRecoveryCheckpointV3(path string) (RecoveryCheckpointV3Artifact, error) {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	var out RecoveryCheckpointV3Artifact
	if path != bc.stagedRecoveryCheckpointV3Path() {
		return out, fmt.Errorf("unexpected staged recovery checkpoint path")
	}
	key, err := checkpointKey(bc.storage.dir, false)
	if err != nil {
		return out, err
	}
	cp, err := bc.readRecoveryCheckpointV3Path(path, key)
	if err != nil {
		return out, err
	}
	return RecoveryCheckpointV3Artifact{
		Path:    path,
		Height:  cp.Height,
		Version: cp.Version,
		Slot:    (cp.Height / checkpointInterval) % 2,
	}, nil
}

// InstallStagedRecoveryCheckpointV3 re-verifies the staged artifact while
// holding the chain lock, then atomically renames it over exactly one live slot.
func (bc *Blockchain) InstallStagedRecoveryCheckpointV3(path string) (RecoveryCheckpointV3Artifact, error) {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	var out RecoveryCheckpointV3Artifact
	if path != bc.stagedRecoveryCheckpointV3Path() {
		return out, fmt.Errorf("unexpected staged recovery checkpoint path")
	}
	key, err := checkpointKey(bc.storage.dir, false)
	if err != nil {
		return out, err
	}
	cp, err := bc.readRecoveryCheckpointV3Path(path, key)
	if err != nil {
		return out, err
	}
	slot := (cp.Height / checkpointInterval) % 2
	target := bc.checkpointPath(slot)
	if err = os.Rename(path, target); err != nil {
		return out, err
	}
	dir, err := os.Open(bc.storage.dir)
	if err != nil {
		return out, err
	}
	syncErr := dir.Sync()
	closeErr := dir.Close()
	if syncErr != nil {
		return out, syncErr
	}
	if closeErr != nil {
		return out, closeErr
	}
	return RecoveryCheckpointV3Artifact{
		Path:    target,
		Height:  cp.Height,
		Version: cp.Version,
		Slot:    slot,
	}, nil
}
