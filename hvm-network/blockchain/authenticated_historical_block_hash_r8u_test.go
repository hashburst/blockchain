package blockchain

import (
    "crypto/sha256"
    "encoding/hex"
    "testing"
	"time"
    )

func historicalProductionBlockHashForTest(b *Block) string {
    record := string(rune(b.Index)) + b.Timestamp.String() + b.PrevHash +
        string(rune(b.ProofOfTime)) + string(rune(b.ProofOfWork))
    for _, tx := range b.Transactions {
        record += tx.HashTransaction()
    }
    sum := sha256.Sum256([]byte(record))
    return hex.EncodeToString(sum[:])
}

func mineHistoricalProductionBlockForTest(b *Block, difficulty int) {
    for nonce := int64(0); ; nonce++ {
        b.ProofOfWork = nonce
        h := historicalProductionBlockHashForTest(b)
        if MeetsDifficultyAt(h, difficulty) {
            b.Hash = h
            return
        }
    }
}

func TestAuthenticatedProductionOpenAcceptsHistoricalBlockHashBeforePinnedCheckpoint(t *testing.T) {
    genesis := historicalLegacyGenesisFixture()
    reward := NewSystemReward("historical-miner", DefaultMiningReward)
    b := &Block{
        Version: BlockVersionLegacy,
        Index: 1,
        Timestamp: genesis.Timestamp.Add(time.Second),
        Transactions: []*Transaction{reward},
        PrevHash: genesis.Hash,
        ProofOfTime: PoH(genesis.ProofOfTime),
    }
    mineHistoricalProductionBlockForTest(b, DefaultProtocolV2Config().LegacyDifficulty())
    if b.GenerateHash() == b.Hash {
        t.Fatal("fixture unexpectedly uses the current block hash")
    }

    dir := t.TempDir()
    storage := NewChainStorage(dir)
    if err := storage.SaveBlock(genesis); err != nil { t.Fatal(err) }
    if err := storage.SaveBlock(b); err != nil { t.Fatal(err) }

    opened, err := OpenExistingBlockchainWithRecovery(
        dir, DefaultProtocolV2Config(), genesis.Hash, 1, b.Hash,
    )
    if err != nil {
        t.Fatalf("authenticated production history rejected historical block hash: %v", err)
    }
    defer opened.CloseHistory()
}

func TestOrdinaryValidationStillRejectsHistoricalBlockHash(t *testing.T) {
    genesis := NewGenesisBlock()
    reward := NewSystemReward("historical-miner", DefaultMiningReward)
    b := &Block{
        Version: BlockVersionLegacy,
        Index: 1,
        Timestamp: genesis.Timestamp.Add(time.Second),
        Transactions: []*Transaction{reward},
        PrevHash: genesis.Hash,
        ProofOfTime: PoH(genesis.ProofOfTime),
    }
    mineHistoricalProductionBlockForTest(b, DefaultProtocolV2Config().LegacyDifficulty())
    if err := ValidateBlockAgainstConfig(genesis, b, DefaultMiningReward, DefaultProtocolV2Config()); err == nil {
        t.Fatal("ordinary validation accepted historical compatibility hash")
    }
}
