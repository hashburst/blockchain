package blockchain

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"hashburst/consensus"
	"hashburst/hvm"
	"hashburst/ledger"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// OpenExistingBlockchain never creates genesis or repairs an invalid chain.
// The caller must exclusively lock the directory for the entire node lifetime.
func OpenExistingBlockchain(dir string, cfg ProtocolV2Config, genesis string, checkpointHeight int, checkpointHash string) (*Blockchain, error) {
	return openExistingBlockchain(dir, cfg, genesis, checkpointHeight, checkpointHash, false, false)
}

// OpenExistingBlockchainWithRecovery permits only authenticated node-local caches.
// Offline audits and configuration migrations use OpenExistingBlockchain instead.
func OpenExistingBlockchainWithRecovery(dir string, cfg ProtocolV2Config, genesis string, checkpointHeight int, checkpointHash string) (*Blockchain, error) {
	return openExistingBlockchain(dir, cfg, genesis, checkpointHeight, checkpointHash, true, false)
}

// OpenExistingBlockchainForRecoveryBootstrap performs independent full
// verification/replay and stages a fresh current-format recovery checkpoint.
// It never restores an existing recovery cache and never replaces a live slot.
func OpenExistingBlockchainForRecoveryBootstrap(dir string, cfg ProtocolV2Config, genesis string, checkpointHeight int, checkpointHash string) (*Blockchain, error) {
	return openExistingBlockchain(dir, cfg, genesis, checkpointHeight, checkpointHash, false, true)
}
func openExistingBlockchain(dir string, cfg ProtocolV2Config, genesis string, checkpointHeight int, checkpointHash string, useCheckpoint bool, bootstrapCheckpoint bool) (*Blockchain, error) {
	started := time.Now()
	cfg = cfg.detached()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if !filepath.IsAbs(dir) || checkpointHeight < 0 {
		return nil, fmt.Errorf("absolute data directory and checkpoint required")
	}
	for _, name := range []string{chainFile, indexFile} {
		st, err := os.Lstat(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		if !st.Mode().IsRegular() {
			return nil, fmt.Errorf("not a regular state file: %s", name)
		}
	}
	storage := &ChainStorage{durable: true, dir: dir, datPath: filepath.Join(dir, chainFile), idxPath: filepath.Join(dir, indexFile)}
	reader, err := ledger.OpenLiveReader(dir, 8<<20, 512)
	if err != nil {
		return nil, err
	}
	storage.binaryPayload = reader.Format() == ledger.BinaryPayload
	storage.formatKnown = true
	success := false
	defer func() {
		if !success {
			reader.Close()
		}
	}()
	if reader.Count() > uint64(^uint(0)>>1) {
		return nil, fmt.Errorf("history too large")
	}
	count := int(reader.Count())
	if count == 0 || checkpointHeight >= count {
		return nil, fmt.Errorf("state missing checkpoint")
	}
	first, err := readHistoryBlock(reader, 0)
	if err != nil {
		return nil, err
	}
	checkpoint, err := readHistoryBlock(reader, checkpointHeight)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(first.Hash, genesis) || !strings.EqualFold(checkpoint.Hash, checkpointHash) {
		return nil, fmt.Errorf("genesis/checkpoint mismatch")
	}
	head, err := readHistoryBlock(reader, count-1)
	if err != nil {
		return nil, err
	}
	vote, err := consensus.OpenVoteJournal(filepath.Join(dir, "consensus-votes.jsonl"))
	if err != nil {
		return nil, err
	}
	bft, err := consensus.OpenBFTSignJournal(filepath.Join(dir, "consensus-bft-signatures.jsonl"))
	if err != nil {
		return nil, err
	}
	bc := &Blockchain{history: &indexedHistory{reader: reader, head: head}, MiningReward: DefaultMiningReward, storage: storage, state: NewState(), hvmEngine: hvm.NewEngine(nil, cfg.FeePolicy), validators: consensus.NewRegistry(cfg.Validator), voteJournal: vote, bftJournal: bft, receipts: make(map[string]hvm.Receipt), v2Config: cfg, authenticatedGenesisHash: genesis, authenticatedCheckpointHeight: checkpointHeight, authenticatedCheckpointHash: checkpointHash}
	bc.checkpointStartup = (useCheckpoint || bootstrapCheckpoint) && os.Getenv("HVM_FULL_REPLAY") != "1"
	if bootstrapCheckpoint {
		bc.checkpointStagePath = filepath.Join(dir, ".recovery-checkpoint-v3.staged")
		if _, e := os.Lstat(bc.checkpointStagePath); e == nil {
			return nil, fmt.Errorf("staged recovery checkpoint already exists")
		} else if !os.IsNotExist(e) {
			return nil, e
		}
	}
	if useCheckpoint && bc.checkpointStartup {
		seed, e := bc.loadRecoveryCheckpoint()
		if e == nil {
			bc.startupSeed = seed
			bc.checkpointHeight = seed.height
			log.Printf("HVM_CHECKPOINT_RESTORED height=%d suffix=%d", seed.height, count-seed.height-1)
		} else {
			log.Printf("HVM_CHECKPOINT_FALLBACK reason=%v", e)
		}
	}
	log.Printf("HVM_CHAIN_VERIFY_BEGIN blocks=%d", count)
	start := 1
	if bc.startupSeed != nil {
		start = bc.startupSeed.height + 1
	}
	if err := bc.verifyChainFrom(start); err != nil {
		return nil, fmt.Errorf("verify existing chain: %w", err)
	}
	log.Printf("HVM_CHAIN_REPLAY_BEGIN blocks=%d", count)
	if err := bc.rebuildProjections(nil); err != nil {
		return nil, fmt.Errorf("replay existing chain: %w", err)
	}
	bc.recoveryStatus = RecoveryStatus{Mode: "full", CheckpointHeight: -1, ReplayBlocks: count, ElapsedMillis: time.Since(started).Milliseconds()}
	if bc.startupSeed != nil {
		bc.recoveryStatus.Mode = "incremental"
		bc.recoveryStatus.CheckpointHeight = bc.startupSeed.height
		bc.recoveryStatus.ReplayBlocks = count - bc.startupSeed.height - 1
	}
	bc.startupSeed = nil
	bc.checkpointStartup = false
	bc.checkpointEnabled = useCheckpoint && os.Getenv("HVM_FULL_REPLAY") != "1"
	log.Printf("HVM_CHAIN_REPLAY_COMPLETE height=%d", bc.Height())
	for n := max(0, count-257); n < count; n++ {
		b, e := bc.blockAtLocked(n)
		if e != nil {
			return nil, e
		}
		bc.history.hashes[n%257] = &Block{Index: n, Hash: b.Hash}
	}
	success = true
	return bc, nil
}

// CheckValidatorRestart validates persisted locks/QCs without starting or signing.
func (bc *Blockchain) CheckValidatorRestart(validatorID string) error {
	_, err := bc.readRecovery(validatorID)
	return err
}

// Verify complete index/data agreement before the gob loader allocates frames.
func verifyPersistentIndex(dataPath, indexPath string) error {
	d, e := os.Open(dataPath)
	if e != nil {
		return e
	}
	defer d.Close()
	idx, e := os.Open(indexPath)
	if e != nil {
		return e
	}
	defer idx.Close()
	st, e := d.Stat()
	if e != nil {
		return e
	}
	reader := bufio.NewReaderSize(idx, 64<<10)
	var offset int64
	for n := uint64(0); ; n++ {
		var rec [20]byte
		_, e = io.ReadFull(reader, rec[:])
		if e == io.EOF {
			if offset != st.Size() {
				return fmt.Errorf("unindexed chain bytes")
			}
			return nil
		}
		if e != nil {
			return e
		}
		size := binary.BigEndian.Uint32(rec[16:])
		if binary.BigEndian.Uint64(rec[:8]) != n || binary.BigEndian.Uint64(rec[8:16]) != uint64(offset) || size < 4 || size > 64<<20 || int64(size) > st.Size()-offset {
			return fmt.Errorf("invalid persistent chain index")
		}
		var h [4]byte
		if _, e = d.ReadAt(h[:], offset); e != nil {
			return e
		}
		if string(h[:]) == "HBX2" {
			if size < ledger.FrameHeader || size > ledger.MaxRecord+ledger.FrameHeader {
				return fmt.Errorf("invalid binary frame size")
			}
			var header [ledger.FrameHeader]byte
			if _, e = d.ReadAt(header[:], offset); e != nil {
				return e
			}
			if binary.LittleEndian.Uint32(header[4:8]) != size-ledger.FrameHeader || binary.LittleEndian.Uint32(header[12:16]) != 0 {
				return fmt.Errorf("invalid binary frame header")
			}
		} else if binary.BigEndian.Uint32(h[:]) != size-4 {
			return fmt.Errorf("chain index/frame size mismatch")
		}
		offset += int64(size)
	}
}
