# HashBurst distribution and production gates

This file distinguishes accepted source/evidence from production acceptance. It is not a declaration that the mainnet rollout is complete.

The living G1-G7 status is maintained in [../../docs/HVM-ROADMAP-STATUS.md](../../docs/HVM-ROADMAP-STATUS.md).

## Current production order

1. G1-G4 source/configuration boundaries are accepted for the current rollout; mainnet chain ID is 4735489 and testnet 4735490 remains separate.
2. After every source/documentation merge, G5 requires a fresh reproducible 2/2 production build from the exact master SHA, SBOM, manifest, provenance, SHA256 checksums and production release signature.
3. The deployment orchestrator must be reviewed and pinned to the exact artifact source commit and production signature SHA256.
4. G6 rolling acceptance begins only with validator 77.90.188.153. Survivor liveness, mixed-fleet quorum, candidate rejoin, 4/4 federation and testnet preservation are mandatory.
5. Any .153 failure triggers rollback and a mandatory stop. A successful rollback is Disaster Recovery evidence, not candidate acceptance.
6. 77.90.188.154 cannot advance until .153 has completed the full acceptance boundary. Remaining validators follow only through reviewed rolling steps.
7. G7 closes only after production federation acceptance. Immutable `v1.0.0-mainnet` is a later signed-release decision, not implied by CI success.

## Current checkpoint

PR #173 was SHA-locked merged as `9b5c38ba175303d96d9f1117a318196635d66629` after six successful workflows. It corrects authenticated historical disk-genesis compatibility while keeping generic protocol-genesis verification strict. A successful .153 candidate rejoin has not yet been demonstrated.

## Wallet integration contract

The wallet owns keys; the full node owns public state and transaction admission. The offline signer never exposes a remote unlock/sign endpoint. Founder, production-release, validator and wallet signing domains remain separate.

Implemented wallet work and platform-support claims must continue to be validated by their dedicated tests; they are not substitutes for G5-G7 production acceptance.

## Evidence

Failed canaries and their rollback evidence are retained. See [../../docs/HVM-TECHNICAL-DEPLOYMENT-FORENSIC-EVIDENCE-MANUAL.md](../../docs/HVM-TECHNICAL-DEPLOYMENT-FORENSIC-EVIDENCE-MANUAL.md) and [../../docs/HVM-DEPLOYMENT-OPERATIONS-GUIDE.md](../../docs/HVM-DEPLOYMENT-OPERATIONS-GUIDE.md).
