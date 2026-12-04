# HashBurst HVM Mainnet — Final Production Acceptance

## Release status

HashBurst HVM Mainnet completed the R8U production rollout and Final
Production Acceptance on 2026-12-04.

The production network is active.

This document records the accepted production state used to prepare the
`v1.0.0-mainnet` release. It does not replace cryptographic release
artifacts, signed manifests, provenance records, SBOMs, or operational
evidence.

## Accepted repository and artifact provenance

- R8U acceptance master: `abfedf91bc5cdb364d2411049ac95bbd4ba84202`
- Artifact source commit: `3265136b60838e62ac186dd4b2f76168e7a14e6a`
- Signed mainnet runtime SHA-256: `3f6ce334a0f9fd98c23194147e8506278335bb9223f03861238677f942cd659a`
- Signed EVM gateway SHA-256: `f5950c136f53e36faa59740e8601967d86ae44a908be0e373ffba829e8c90301`
- Production signature SHA-256: `c67d4e0b1a4b86eb02b26f8bd6f7c7a37e451d2c19efa2038677f8273ae8439e`
- Mainnet configuration digest: `86a9c1e1ed65c2e3afcaf469a3155fad94add9e88a2b90e5bc80e0c2e33b3fb3`

The production package includes the signed runtime artifacts together with
`MANIFEST.json`, `PROVENANCE.json`, `SBOM.cdx.json`,
`SHA256SUMS`, `SHA256SUMS.sig`, and `SOURCE_COMMIT`.

## Mainnet

- Network: HashBurst HVM Mainnet
- Chain ID: `4735489`
- EVM chain ID: `0x484201`
- Validator federation: `4/4` accepted
- Signed production runtime: `4/4`
- Public observer/RPC: accepted
- Public EVM JSON-RPC: accepted
- Federation/consensus reactor: accepted
- Spending capability: enabled

## Testnet preservation

The separate HashBurst HVM Testnet remains operational.

- Chain ID: `4735490`
- EVM chain ID: `0x484202`
- Public observer: accepted
- Public RPC/EVM plane: accepted
- Testnet preservation: PASS

The testnet remains a separate signing and network domain.

## Key boundaries

Final Production Acceptance verified the production key boundaries without
exporting private key material.

- Founder private key used during acceptance: **NO**
- Validator private keys exported: **NO**
- Validator consensus and P2P private-key files remain node-local.
- No validator restart was performed by Final Production Acceptance.
- No blockchain-state mutation was performed by Final Production Acceptance.

## Public services

The production acceptance verified:

- Mainnet public observer/network endpoint
- Mainnet EVM JSON-RPC
- Testnet public observer/network endpoint
- Testnet EVM JSON-RPC
- public gateway services
- nginx configuration
- HashBurst public website/API publication

## R8U acceptance

The authoritative acceptance marker is:

```text
HVM_R8U_FINAL_PRODUCTION_ACCEPTANCE_OK
```

Final acceptance evidence:

```text
r8u-final-production-acceptance-abfedf91bc5cdb364d2411049ac95bbd4ba84202-20261204T175623Z.log
SHA256=e52ebc0e74e18835258bcd6ec53cc52359e42172f9f18621b3a13a21d2692471
```

The operational evidence remains outside the Git repository in the protected
mainnet evidence store.

## Economic genesis and legacy import

The economic-genesis and legacy-import implementation is documented
separately in `GENESIS-IMPORT.md` and the associated activation inputs.

Final Production Acceptance proves the accepted production network state. It
does **not**, by itself, constitute additional evidence that a specific legacy
production import was executed. Release documentation must therefore not make
a stronger legacy-import claim without separate production evidence.

## Release boundary

R8U production acceptance is complete.

The `v1.0.0-mainnet` tag must be created only after this
documentation/release-metadata change is reviewed, CI passes, and the PR is
merged into `master`.

No consensus, ledger, runtime, validator configuration, signing-key, or
blockchain-state change is authorized by this documentation update.
