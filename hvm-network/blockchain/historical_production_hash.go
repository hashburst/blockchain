package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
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

// historicalProductionV4BlockHash reproduces the APoW/V4 production envelope
// introduced by source 962d879160ad6d6cb291b1676bb793fa983eca24.
// That envelope includes the EVM and APoW domains but predates
// MembershipStateRoot in the live block hash. It is compatibility-only.
func historicalProductionV4BlockHash(b *Block) string {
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

// historicalProductionBlockHash selects only known historical production hash
// domains. It is not a live consensus hash and must never be accepted by
// ordinary block validation.
func historicalProductionBlockHash(b *Block) string {
	if b == nil {
		return ""
	}
	switch b.EffectiveVersion() {
	case BlockVersionV2:
		return historicalProductionV2BlockHash(b)
	case BlockVersionAPoW:
		return historicalProductionV4BlockHash(b)
	default:
		if b.EffectiveVersion() < BlockVersionV2 {
			return historicalProductionLegacyBlockHash(b)
		}
		return ""
	}
}

// validAuthenticatedHistoricalBlockHash is reachable only from verification of
// an existing production history whose genesis and configured checkpoint were
// already authenticated by openExistingBlockchain.
//
// Pre-V4 compatibility remains bounded at or below the authenticated checkpoint.
// Historical APoW/V4 compatibility is permitted only after that checkpoint;
// verifyChainFrom independently enforces PrevHash continuity for every block,
// cryptographically chaining that suffix to the authenticated checkpoint.
// Declared hashes are never trusted by themselves: the historical content hash
// must always recompute exactly.
func (bc *Blockchain) validAuthenticatedHistoricalBlockHash(b *Block) bool {
	if bc == nil ||
		b == nil ||
		bc.authenticatedGenesisHash == "" ||
		bc.authenticatedCheckpointHash == "" ||
		bc.authenticatedCheckpointHeight <= 0 ||
		b.Index <= 0 {
		return false
	}

	switch b.EffectiveVersion() {
	case BlockVersionAPoW:
		return b.Index > bc.authenticatedCheckpointHeight &&
			historicalProductionV4BlockHash(b) == b.Hash
	default:
		return b.Index <= bc.authenticatedCheckpointHeight &&
			historicalProductionBlockHash(b) == b.Hash
	}
}


// validAuthenticatedHistoricalMembershipCommitment permits replay of a
// production block written before MembershipStateRoot entered the block
// commitment domain. The exception is reachable only for an exact historical
// block whose content hash is independently authenticated by the existing-chain
// compatibility boundary. A non-empty MembershipStateRoot remains strict.
func (bc *Blockchain) validAuthenticatedHistoricalMembershipCommitment(b *Block, replayedRoot string) bool {
	if b == nil {
		return false
	}
	if strings.EqualFold(replayedRoot, b.MembershipStateRoot) {
		return true
	}
	return b.MembershipStateRoot == "" &&
		bc.validAuthenticatedHistoricalBlockHash(b)
}
