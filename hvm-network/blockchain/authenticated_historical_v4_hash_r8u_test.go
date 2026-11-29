package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"
)

func historicalV4Hash962d879ForTest(b *Block) string {
	if b == nil || b.EffectiveVersion() != BlockVersionAPoW {
		return ""
	}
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
		if tx == nil {
			return ""
		}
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

	c.putString("HASHBURST_EVM_CANCUN_V1")
	c.putUint64(uint64(len(b.EthereumTransactions)))
	for _, raw := range b.EthereumTransactions {
		c.putString(hex.EncodeToString(raw))
	}
	c.putString(b.EVMStateRoot)
	c.putString(b.EVMReceiptsRoot)
	c.putUint64(b.EVMGasUsed)

	c.putString("HASHBURST_APOW_BLOCK_V1")
	if b.APoW != nil {
		h := b.APoW.Digest()
		c.putString(hex.EncodeToString(h[:]))
		c.putString(b.APoW.Signature)
	} else {
		c.putString("")
		c.putString("")
	}

	sum := sha256.Sum256(c.bytes())
	return hex.EncodeToString(sum[:])
}

func r8uHistoricalV4Fixture(index int) *Block {
	b := &Block{
		Version:               BlockVersionAPoW,
		ProtocolChainID:       4735489,
		Index:                 index,
		Timestamp:             time.Unix(1794166071+int64(index), int64(index)).UTC(),
		PrevHash:              "authenticated-predecessor",
		ProofOfTime:           int64(index) * 17,
		ProofOfWork:           int64(index) * 31,
		HBTStateRoot:          "1111111111111111111111111111111111111111111111111111111111111111",
		HVMStateRoot:          "2222222222222222222222222222222222222222222222222222222222222222",
		ReceiptsRoot:          "3333333333333333333333333333333333333333333333333333333333333333",
		ValidatorSetRoot:      "4444444444444444444444444444444444444444444444444444444444444444",
		ValidatorStateRoot:    "5555555555555555555555555555555555555555555555555555555555555555",
		MembershipStateRoot:   "6666666666666666666666666666666666666666666666666666666666666666",
		EVMStateRoot:          "7777777777777777777777777777777777777777777777777777777777777777",
		EVMReceiptsRoot:       "8888888888888888888888888888888888888888888888888888888888888888",
		EVMGasUsed:            uint64(index),
	}
	b.Hash = historicalV4Hash962d879ForTest(b)
	return b
}

func TestAuthenticatedHistoricalProductionHashAcceptsV4SuffixAfterCheckpoint(t *testing.T) {
	b := r8uHistoricalV4Fixture(9)
	if b.GenerateHash() == b.Hash {
		t.Fatal("fixture unexpectedly uses current V4 hash envelope")
	}
	bc := &Blockchain{
		authenticatedGenesisHash:       "authenticated-genesis",
		authenticatedCheckpointHeight: 8,
		authenticatedCheckpointHash:   "authenticated-checkpoint",
	}
	if !bc.validAuthenticatedHistoricalBlockHash(b) {
		t.Fatalf("authenticated historical V4 suffix rejected: declared=%s current=%s", b.Hash, b.GenerateHash())
	}
}

func TestAuthenticatedHistoricalProductionHashRejectsV4AtOrBelowCheckpoint(t *testing.T) {
	b := r8uHistoricalV4Fixture(8)
	bc := &Blockchain{
		authenticatedGenesisHash:       "authenticated-genesis",
		authenticatedCheckpointHeight: 8,
		authenticatedCheckpointHash:   "authenticated-checkpoint",
	}
	if bc.validAuthenticatedHistoricalBlockHash(b) {
		t.Fatal("historical V4 must not cross into the authenticated V2 checkpoint domain")
	}
}

func TestAuthenticatedHistoricalProductionHashRejectsV4WithoutAuthenticatedBoundary(t *testing.T) {
	b := r8uHistoricalV4Fixture(9)
	if (&Blockchain{}).validAuthenticatedHistoricalBlockHash(b) {
		t.Fatal("historical V4 accepted without authenticated genesis/checkpoint boundary")
	}
}
