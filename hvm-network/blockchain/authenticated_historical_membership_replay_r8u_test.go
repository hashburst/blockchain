package blockchain

import (
	"strings"
	"testing"
	"time"
)

func r8uHistoricalMembershipFixture() *Block {
	b := &Block{
		Version:         BlockVersionV2,
		ProtocolChainID: 4735489,
		Index:           1,
		Timestamp:       time.Unix(1794166071, 520063515).UTC(),
		PrevHash:        "977b557f6be840d9e6c9fadc7e1eb0bb6e1b7a49f228bbc3d04d96cb222cd97b",
		ProofOfTime:     -5525551911051244016,
		ProofOfWork:     32726,
		HBTStateRoot:    "3ecbdd552d475572a18eae76a7fae24cf557f2f9c1f33c219bef5a4360e71362",
		HVMStateRoot:    "ba2eae8aa315f0566035e0adaeab85d80d7e5648b49732194290d1333a34a4ca",
		ReceiptsRoot:    "efef164a143cfb65b0e6d9592c3c2e9451626e60e7c2de9a92459ebf9a0047de",
		ValidatorSetRoot:   "0xe46e646a20a6ab131906dae555adaa5acd127fda05d94c7493922b43b7818580",
		ValidatorStateRoot: "0xdca0a785d3507f43f3ef2f87d112c7f6f41689155bcf8c603aec192e2c271a49",
		MembershipStateRoot: "",
	}
	b.Hash = historicalProductionV2BlockHash(b)
	return b
}

func TestR8UAuthenticatedHistoricalMembershipReplayBoundary(t *testing.T) {
	bc := &Blockchain{
		authenticatedGenesisHash:       strings.Repeat("11", 32),
		authenticatedCheckpointHeight: 8,
		authenticatedCheckpointHash:   strings.Repeat("22", 32),
	}

	historical := r8uHistoricalMembershipFixture()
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
