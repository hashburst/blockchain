package blockchain

import (
    "testing"
)

func TestAuthenticatedProductionOpenDoesNotReinterpretPinnedGenesisVersion(t *testing.T) {
    const pinned = "977b557f6be840d9e6c9fadc7e1eb0bb6e1b7a49f228bbc3d04d96cb222cd97b"

    dir := t.TempDir()
    storage := NewChainStorage(dir)

    historical := historicalLegacyGenesisFixture()
    historical.Hash = pinned

    // Production block zero has already been authenticated by its configured
    // identity before verifyChainFrom is entered. A version interpretation made
    // by the current Block implementation must not revoke that disk identity.
    historical.Version = BlockVersionV2
    if historical.EffectiveVersion() < BlockVersionV2 {
        t.Fatal("fixture did not exercise the production compatibility boundary")
    }
    if err := storage.SaveBlock(historical); err != nil {
        t.Fatal(err)
    }

    cfg := importFixtureConfig()
    opened, err := OpenExistingBlockchainWithRecovery(dir, cfg, pinned, 0, pinned)
    if err != nil {
        t.Fatalf("authenticated production open rejected pinned block zero: %v", err)
    }
    defer opened.CloseHistory()

    got, err := opened.BlockAt(0)
    if err != nil {
        t.Fatal(err)
    }
    if got.Hash != pinned {
        t.Fatalf("opened genesis identity changed: got %s want %s", got.Hash, pinned)
    }
}
