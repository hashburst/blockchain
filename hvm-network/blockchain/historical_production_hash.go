package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
)

// historicalProductionLegacyBlockHash reproduces the pre-canonical HashBurst
// legacy block identity used by persisted production history.
func historicalProductionLegacyBlockHash(b *Block) string {
	if b == nil {
		return ""
	}
	record := string(rune(b.Index)) + b.Timestamp.String() + b.PrevHash +
		string(rune(b.ProofOfTime)) + string(rune(b.ProofOfWork))
	for _, tx := range b.Transactions {
		if tx == nil {
			return ""
		}
		record += tx.HashTransaction()
	}
	sum := sha256.Sum256([]byte(record))
	return hex.EncodeToString(sum[:])
}

// historicalProductionV2BlockHash reproduces the canonical V2 block envelope
// that was in production before MembershipStateRoot was added to the live V2
// hash domain. It is compatibility-only and must never be used for new blocks.
func historicalProductionV2BlockHash(b *Block) string {
	if b == nil || b.EffectiveVersion() != BlockVersionV2 {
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

	sum := sha256.Sum256(c.bytes())
	return hex.EncodeToString(sum[:])
}

// historicalProductionBlockHash selects only known historical production hash
// domains. It is not a live consensus hash and must never be accepted by
// ordinary block validation.
func historicalProductionBlockHash(b *Block) string {
	if b == nil {
		return ""
	}
	if b.EffectiveVersion() == BlockVersionV2 {
		return historicalProductionV2BlockHash(b)
	}
	if b.EffectiveVersion() < BlockVersionV2 {
		return historicalProductionLegacyBlockHash(b)
	}
	return ""
}

// validAuthenticatedHistoricalBlockHash is reachable only for an existing
// production history whose genesis and configured checkpoint were already
// authenticated by openExistingBlockchain. The fallback remains bounded to
// blocks at or below that authenticated checkpoint and still recomputes their
// historical content hash; declared hashes are never trusted by themselves.
func (bc *Blockchain) validAuthenticatedHistoricalBlockHash(b *Block) bool {
	return bc != nil &&
		b != nil &&
		bc.authenticatedGenesisHash != "" &&
		bc.authenticatedCheckpointHash != "" &&
		bc.authenticatedCheckpointHeight > 0 &&
		b.Index > 0 &&
		b.Index <= bc.authenticatedCheckpointHeight &&
		historicalProductionBlockHash(b) == b.Hash
}
