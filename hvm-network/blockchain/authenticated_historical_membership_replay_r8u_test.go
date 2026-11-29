package blockchain

import (
	"strings"
	"testing"
)

func TestR8UAuthenticatedHistoricalMembershipReplayBoundary(t *testing.T) {
	bc := &Blockchain{
		authenticatedGenesisHash:       strings.Repeat("11", 32),
		authenticatedCheckpointHeight: 8,
		authenticatedCheckpointHash:   strings.Repeat("22", 32),
	}

	historical := historicalV4Fixture(9)
	historical.MembershipStateRoot = ""
	historical.Hash = historicalProductionV4BlockHash(historical)

	if !bc.validAuthenticatedHistoricalMembershipCommitment(historical, strings.Repeat("33", 32)) {
		t.Fatal("authenticated historical empty MembershipStateRoot rejected")
	}

	tampered := *historical
	tampered.ProofOfWork++
	if bc.validAuthenticatedHistoricalMembershipCommitment(&tampered, strings.Repeat("33", 32)) {
		t.Fatal("tampered historical block accepted")
	}

	committedMismatch := *historical
	committedMismatch.MembershipStateRoot = strings.Repeat("44", 32)
	if bc.validAuthenticatedHistoricalMembershipCommitment(&committedMismatch, strings.Repeat("33", 32)) {
		t.Fatal("non-empty mismatching MembershipStateRoot accepted")
	}

	if !bc.validAuthenticatedHistoricalMembershipCommitment(&committedMismatch, committedMismatch.MembershipStateRoot) {
		t.Fatal("ordinary matching MembershipStateRoot rejected")
	}

	untrusted := &Blockchain{}
	if untrusted.validAuthenticatedHistoricalMembershipCommitment(historical, strings.Repeat("33", 32)) {
		t.Fatal("historical membership compatibility accepted without authenticated production boundary")
	}
}
