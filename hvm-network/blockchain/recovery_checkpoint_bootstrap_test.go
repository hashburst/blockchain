package blockchain

import (
	"os"
	"path/filepath"
	"testing"

	execution "hashburst/evm-execution"
)

// R8U: a legacy v2 recovery cache must never be accepted as v3. Bootstrap
// always derives a fresh v3 snapshot from independently verified/replayed state.
func TestRecoveryCheckpointV3BootstrapStagedInstall(t *testing.T) {
	cfg := phase3CTestConfig()
	cfg.ChainID = execution.TestnetID
	cfg.EVM = &EVMConfig{ActivationHeight: 7, GasLimit: 1_000_000, BaseFeeWei: 1}
	s := setupPhase3DChainsWithConfig(t, cfg)
	n := s.nodes[0]
	n.storage.durable = true

	pin := filepath.Join(n.storage.dir, "runtime.pin")
	if err := os.WriteFile(pin, []byte("r8u-v3-bootstrap-node"), 0600); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 300; i++ {
		finalizeEVMFixture(t, s)
	}

	// Administrative bootstrap is deliberately explicit: stage first, verify
	// independently, then atomically install. Stage must not replace either slot.
	slot0 := n.checkpointPath(0)
	slot1 := n.checkpointPath(1)
	before0, err0 := os.ReadFile(slot0)
	before1, err1 := os.ReadFile(slot1)

	if _, err := checkpointKey(n.storage.dir, true); err != nil {
		t.Fatal(err)
	}
	boot, err := OpenExistingBlockchainForRecoveryBootstrap(
		n.storage.dir, n.v2Config, n.Blocks[0].Hash, 6, n.Blocks[6].Hash,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer boot.CloseHistory()
	stagePath := boot.RecoveryCheckpointV3StagePath()
	stage, err := boot.VerifyStagedRecoveryCheckpointV3(stagePath)
	if err != nil {
		t.Fatal(err)
	}
	if stage.Height != boot.Height()-evmReadHistoryLimit || stage.Version != checkpointFormat {
		t.Fatalf("unexpected staged checkpoint: %+v", stage)
	}
	if filepath.Dir(stage.Path) != n.storage.dir {
		t.Fatal("staged checkpoint must remain on the node-local filesystem")
	}

	if got, err := boot.VerifyStagedRecoveryCheckpointV3(stage.Path); err != nil {
		t.Fatal(err)
	} else if got.Height != stage.Height || got.Version != checkpointFormat {
		t.Fatalf("unexpected verified checkpoint: %+v", got)
	}

	// Staging alone cannot mutate either live recovery slot.
	if after, err := os.ReadFile(slot0); (err == nil) != (err0 == nil) ||
		(err == nil && string(after) != string(before0)) {
		t.Fatal("slot0 changed before atomic install")
	}
	if after, err := os.ReadFile(slot1); (err == nil) != (err1 == nil) ||
		(err == nil && string(after) != string(before1)) {
		t.Fatal("slot1 changed before atomic install")
	}

	installed, err := boot.InstallStagedRecoveryCheckpointV3(stage.Path)
	if err != nil {
		t.Fatal(err)
	}
	if installed.Height != stage.Height || installed.Version != checkpointFormat {
		t.Fatalf("installed checkpoint differs from verified stage: %+v", installed)
	}
	if _, err := os.Stat(stage.Path); !os.IsNotExist(err) {
		t.Fatal("staged checkpoint still present after atomic install")
	}

	key, err := checkpointKey(boot.storage.dir, false)
	if err != nil {
		t.Fatal(err)
	}
	cp, err := boot.readCheckpoint(installed.Slot, key)
	if err != nil {
		t.Fatal(err)
	}
	if cp.Version != checkpointFormat || cp.Height != stage.Height {
		t.Fatal("installed slot is not the current v3 checkpoint")
	}
}

// A staged artifact is node-local and must remain authenticated and bound.
// Tampering after staging must fail verification and therefore cannot install.
func TestRecoveryCheckpointV3BootstrapRejectsTamperedStage(t *testing.T) {
	cfg := phase3CTestConfig()
	cfg.ChainID = execution.TestnetID
	cfg.EVM = &EVMConfig{ActivationHeight: 7, GasLimit: 1_000_000, BaseFeeWei: 1}
	s := setupPhase3DChainsWithConfig(t, cfg)
	n := s.nodes[0]
	n.storage.durable = true
	if err := os.WriteFile(filepath.Join(n.storage.dir, "runtime.pin"), []byte("r8u-v3-bootstrap-tamper"), 0600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 300; i++ {
		finalizeEVMFixture(t, s)
	}

	if _, err := checkpointKey(n.storage.dir, true); err != nil {
		t.Fatal(err)
	}
	boot, err := OpenExistingBlockchainForRecoveryBootstrap(
		n.storage.dir, n.v2Config, n.Blocks[0].Hash, 6, n.Blocks[6].Hash,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer boot.CloseHistory()
	stagePath := boot.RecoveryCheckpointV3StagePath()
	stage, err := boot.VerifyStagedRecoveryCheckpointV3(stagePath)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(stage.Path)
	if err != nil {
		t.Fatal(err)
	}
	b[len(b)/2] ^= 1
	if err = os.WriteFile(stage.Path, b, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = boot.VerifyStagedRecoveryCheckpointV3(stage.Path); err == nil {
		t.Fatal("tampered staged checkpoint accepted")
	}
	if _, err = boot.InstallStagedRecoveryCheckpointV3(stage.Path); err == nil {
		t.Fatal("tampered staged checkpoint installed")
	}
}
