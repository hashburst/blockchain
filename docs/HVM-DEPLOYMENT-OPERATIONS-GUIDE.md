# HashBurst Deployment & Operations Guide / Guida HashBurst al Deployment & Operations

Updated / Aggiornato: 2026-11-28.

All production actions are fail-closed and SHA-locked. Never infer that a package is current from its filename.

## Controlled release flow

1. Freeze the reviewed `master` SHA.
2. Run G5 tests and two independent Go 1.26.0 builds from that exact source.
3. Require byte-identical mainnet, testnet and gateway artifacts.
4. Generate Software Bill of Materials (SBOM), manifest and provenance with the actual production builder identity.
5. Sign `SHA256SUMS` with the production release signing identity, never founder/validator keys.
6. Verify signature and every checksum as the deployment runner.
7. Update orchestrator exact source/signature pins only through reviewed PR/merge.
8. Run canary only on 77.90.188.153.
9. Require runtime hash, service health, chain ID 4735489, candidate rejoin, 4/4 federation and testnet preservation.
10. On failure, rollback .153 and stop. Do not advance .154.
11. Only after complete .153 success use a separately reviewed rolling step for .154.

## Recovery / Ripristino

Before upgrade validate rollback index and bundle for every validator. Rollback must restore the exact previous runtime and health. Preserve forensic bundle and logs. A restored target does not convert the failed candidate into success.

## Testnet preservation

Production operations must not migrate, overwrite or reuse testnet data/keys. The testnet sentinel must remain active/enabled/healthy throughout mainnet rolling operations.

## Troubleshooting classification

Package/signature or pin mismatch: stop before fleet mutation. Survivor liveness/quorum failure: restore and stop. Candidate service/rejoin failure: collect bounded journal, rollback and stop. Existing-chain `genesis mismatch`: state-verification failure, not network timeout. Successful rollback: Disaster Recovery evidence, not candidate acceptance.

## Current checkpoint

PR #173 is merged at `9b5c38ba175303d96d9f1117a318196635d66629`. After documentation consolidation the next allowed operational action is a fresh G5 reproducible build/package. Older signed packages are evidence only.
