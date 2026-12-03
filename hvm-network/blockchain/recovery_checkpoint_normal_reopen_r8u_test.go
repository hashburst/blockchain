package blockchain

import (
    "os"
    "path/filepath"
    "testing"

    execution "hashburst/evm-execution"
)

// R8U production regression: the administrative v3 lifecycle runs in three
// separate processes. A checkpoint that verifies and installs successfully
// MUST remain eligible when the long-running runtime opens the same state with
// recovery enabled.
func TestRecoveryCheckpointV3InstallSurvivesNormalReopen(t *testing.T) {
    cfg := phase3CTestConfig()
    cfg.ChainID = execution.TestnetID
    cfg.EVM = &EVMConfig{ActivationHeight: 7, GasLimit: 1_000_000, BaseFeeWei: 1}
    s := setupPhase3DChainsWithConfig(t, cfg)
    n := s.nodes[0]
    n.storage.durable = true

    if err := os.WriteFile(filepath.Join(n.storage.dir, "runtime.pin"), []byte("r8u-v3-normal-reopen"), 0600); err != nil {
        t.Fatal(err)
    }
    for i := 0; i < 300; i++ {
        finalizeEVMFixture(t, s)
    }
    if _, err := checkpointKey(n.storage.dir, true); err != nil {
        t.Fatal(err)
    }

    // Process 1: independent full verification/replay and stage.
    boot, err := OpenExistingBlockchainForRecoveryBootstrap(
        n.storage.dir, n.v2Config, n.Blocks[0].Hash, 6, n.Blocks[6].Hash,
    )
    if err != nil {
        t.Fatal(err)
    }
    stagePath := boot.RecoveryCheckpointV3StagePath()
    staged, err := boot.VerifyStagedRecoveryCheckpointV3(stagePath)
    if err != nil {
        t.Fatal(err)
    }
    if err := boot.CloseHistory(); err != nil {
        t.Fatal(err)
    }

    // Process 2: the install command opens independently without recovery,
    // re-verifies the staged artifact, and atomically installs it.
    installer, err := OpenExistingBlockchain(
        n.storage.dir, n.v2Config, n.Blocks[0].Hash, 6, n.Blocks[6].Hash,
    )
    if err != nil {
        t.Fatal(err)
    }
    verified, err := installer.VerifyStagedRecoveryCheckpointV3(stagePath)
    if err != nil {
        t.Fatal(err)
    }
    installed, err := installer.InstallStagedRecoveryCheckpointV3(stagePath)
    if err != nil {
        t.Fatal(err)
    }
    if installed.Height != staged.Height || installed.Height != verified.Height ||
        installed.Version != checkpointFormat || installed.Slot != verified.Slot {
        t.Fatalf("v3 install metadata mismatch: staged=%+v verified=%+v installed=%+v", staged, verified, installed)
    }
    if err := installer.CloseHistory(); err != nil {
        t.Fatal(err)
    }

    // Process 3: exact normal runtime open. This is the production boundary
    // previously missing from the bootstrap/install test.
    runtime, err := OpenExistingBlockchainWithRecovery(
        n.storage.dir, n.v2Config, n.Blocks[0].Hash, 6, n.Blocks[6].Hash,
    )
    if err != nil {
        t.Fatal(err)
    }
    defer runtime.CloseHistory()

    status := runtime.RecoveryStatus()
    if status.Mode != "incremental" {
        t.Fatalf("installed v3 checkpoint was not restored on normal reopen: status=%+v", status)
    }
    if status.CheckpointHeight != installed.Height {
        t.Fatalf("normal reopen restored wrong checkpoint: got=%d want=%d status=%+v",
            status.CheckpointHeight, installed.Height, status)
    }
}
