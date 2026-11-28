# HashBurst G5 supply-chain gate

G5 has two distinct contexts: Continuous Integration (CI) validation and controlled production package creation. Neither context deploys a validator by itself.

Two independent builds from the same exact source commit must be byte-identical. The release bundle contains `hashburst-mainnet`, `hashburst-testnet`, `hvm-mainnet-evm-gateway`, `SOURCE_COMMIT`, `SHA256SUMS`, CycloneDX Software Bill of Materials (SBOM) `SBOM.cdx.json`, `MANIFEST.json` and `PROVENANCE.json`.

CI uses an ephemeral Ed25519 test key to prove signing/verification and tamper/unsigned rejection. That key is never a production identity.

## Production provenance identity

Production metadata must describe the actual environment:

    G5_BUILDER=founder-control-runner
    G5_BUILD_PROCESS=g5-production-release-v1

The production release signing key is a separate trust domain from builder, founder, validator-consensus and P2P identities. Its private material remains root-only on the Founder Control Runner and is never committed, uploaded as an artifact or distributed to fleet hosts.

## Rebuild rule

A production package is valid only for its exact `SOURCE_COMMIT`. Any later source or documentation merge that becomes the deployment baseline requires a fresh reproducible 2/2 build and new production metadata/signature before deployment pins may be updated. Older signed packages remain evidence but are not the current candidate.

The previously accepted production package demonstrated the complete 2/2 + metadata + production-signature procedure. After PR #173 and documentation consolidation it is superseded. The next G5 operation must build from the new documentation-merged master, then record exact artifact and signature SHA256 values.

## Deployment boundary

G5 success authorizes neither fleet mutation nor progression to .154. The reviewed production orchestrator must separately pin exact source/signature values; canary .153 must then complete rejoin, 4/4 federation and testnet preservation. See `docs/HVM-ROADMAP-STATUS.md`.
