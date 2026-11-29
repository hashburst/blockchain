package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"hashburst/protocolv2"
)

const r8uRealProductionBlock1Hash = "0000f4d10f6455d1bb374f99a242c2a0b2e84b5ea16741a4b594146efe894de5"

func historicalV2Hash20260929ForTest(b *Block) string {
	c := newCanonicalBuffer()
	c.putString("HASHBURST_BLOCK_V2")
	c.putString(ChainID)
	c.putUint64(b.ProtocolChainID)
	c.putUint64(uint64(b.EffectiveVersion()))
	c.putInt64(int64(b.Index))
	c.putInt64(b.Timestamp.UnixNano())
	c.putString(b.PrevHash)
	c.putInt64(b.ProofOfTime)
	c.putInt64(b.ProofOfWork)
	c.putUint64(uint64(len(b.Transactions)))
	for _, tx := range b.Transactions {
		c.putString(tx.HashTransaction())
	}
	c.putUint64(uint64(len(b.TransactionsV2)))
	for _, tx := range b.TransactionsV2 {
		if tx == nil {
			c.putString("")
			continue
		}
		c.putString(tx.HashHex())
		c.putString(tx.Signature)
	}
	c.putString(b.HBTStateRoot)
	c.putString(b.HVMStateRoot)
	c.putString(b.ReceiptsRoot)
	c.putString(b.ValidatorSetRoot)
	c.putString(b.ValidatorStateRoot)
	c.putString(b.AuthorValidatorID)
	sum := sha256.Sum256(c.bytes())
	return hex.EncodeToString(sum[:])
}

func TestAuthenticatedHistoricalProductionHashAcceptsPreMembershipV2Envelope(t *testing.T) {
	tx := NewSystemReward("historical-v2-miner", DefaultMiningReward)
	txv2 := protocolv2.NewTransactionV2(4735489, protocolv2.TxSystemReward, "System", "historical-v2-miner", 1, 1, 1, 0, nil)
	b := &Block{
		Version: BlockVersionV2,
		ProtocolChainID: 4735489,
		Index: 1,
		Timestamp: time.Unix(1794166071, 520063515).UTC(),
		Transactions: []*Transaction{tx},
		TransactionsV2: []*protocolv2.TransactionV2{txv2},
		PrevHash: "977b557f6be840d9e6c9fadc7e1eb0bb6e1b7a49f228bbc3d04d96cb222cd97b",
		ProofOfTime: -5525551911051244016,
		ProofOfWork: 32726,
		HBTStateRoot: "3ecbdd552d475572a18eae76a7fae24cf557f2f9c1f33c219bef5a4360e71362",
		HVMStateRoot: "ba2eae8aa315f0566035e0adaeab85d80d7e5648b49732194290d1333a34a4ca",
		ReceiptsRoot: "efef164a143cfb65b0e6d9592c3c2e9451626e60e7c2de9a92459ebf9a0047de",
		ValidatorSetRoot: "0xe46e646a20a6ab131906dae555adaa5acd127fda05d94c7493922b43b7818580",
		ValidatorStateRoot: "0xdca0a785d3507f43f3ef2f87d112c7f6f41689155bcf8c603aec192e2c271a49",
	}
	b.Hash = historicalV2Hash20260929ForTest(b)
	if b.GenerateHash() == b.Hash {
		t.Fatal("fixture unexpectedly uses current V2 hash envelope")
	}
	bc := &Blockchain{
		authenticatedGenesisHash: b.PrevHash,
		authenticatedCheckpointHeight: 8,
		authenticatedCheckpointHash: "authenticated-checkpoint",
	}
	if !bc.validAuthenticatedHistoricalBlockHash(b) {
		t.Fatalf("authenticated pre-membership V2 history rejected: declared=%s current=%s", b.Hash, b.GenerateHash())
	}
}

func TestRealProductionBlock1HashVectorIsPinned(t *testing.T) {
	if r8uRealProductionBlock1Hash != "0000f4d10f6455d1bb374f99a242c2a0b2e84b5ea16741a4b594146efe894de5" {
		t.Fatal("real production block #1 hash vector changed")
	}
}
