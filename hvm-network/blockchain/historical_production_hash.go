package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
)

// historicalProductionBlockHash reproduces the pre-canonical HashBurst block
// identity used by persisted production history. It is not a live consensus
// hash and must never be accepted by ordinary block validation.
func historicalProductionBlockHash(b *Block) string {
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
