# HVM Mainnet 4735489 - controlled production rollout

Mainnet chain ID 4735489 is a distinct network from testnet 4735490. Current work is a controlled rolling runtime acceptance, not a declaration that the full G7 production federation rollout is complete.

Validator runtime paths are `/etc/hashburst-hvm-mainnet` and `/var/lib/hashburst-hvm-mainnet`; mainnet RPC is loopback `127.0.0.1:18019` and P2P uses port 31317. Configuration pins network, protocol, genesis, checkpoint and identity. Testnet data, journals, keys and funding state must not be copied into mainnet.

## Current authenticated state boundary

Existing production history is opened fail-closed. `OpenExistingBlockchain` authenticates persisted block zero against the configured genesis identity and authenticates the configured checkpoint before historical compatibility is available. PR #173, merged as `9b5c38ba175303d96d9f1117a318196635d66629`, prevents current codec metadata assumptions from reinterpreting that already authenticated historical legacy genesis. Generic/new protocol genesis verification remains strict.

Earlier .153 canaries failed existing-chain verification with `genesis mismatch` and were rolled back to the prior runtime. Those failures and successful rollback boundaries are retained as evidence; they do not count as successful candidate acceptance.

## Current rollout boundary

The next candidate must be produced by a fresh G5 reproducible 2/2 build from the post-documentation master, signed by the production release identity, verified as the deployment runner and pinned exactly in the reviewed orchestrator.

The first and only permitted canary target is 77.90.188.153. A failure requires rollback and stop. Validator 77.90.188.154 cannot advance until .153 completes candidate rejoin, four-validator federation verification and testnet preservation.

## Economic and legacy history

The reviewed economic/genesis, founder-signing, legacy-freeze and migration artifacts in this directory remain historical inputs/evidence. They must not be interpreted as permission to bypass current G5-G7 gates or to recreate genesis on startup.

For current status and procedures see:
- `docs/HVM-ROADMAP-STATUS.md`
- `docs/HVM-TECHNICAL-DEPLOYMENT-FORENSIC-EVIDENCE-MANUAL.md`
- `docs/HVM-DEPLOYMENT-OPERATIONS-GUIDE.md`
- `docs/PRIVATE-SIGNING-KEYSTORE-REGISTER.md`
