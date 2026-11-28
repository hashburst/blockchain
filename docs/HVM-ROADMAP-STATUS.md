# HashBurst HVM production roadmap status / Stato roadmap produzione HVM

Updated / Aggiornato: 2026-11-28. Documentation baseline: master `9b5c38ba175303d96d9f1117a318196635d66629`.

This living index separates completed evidence, failed-but-preserved evidence and pending production gates.

## G1-G7

| Gate | Status | Boundary |
|---|---|---|
| G1 Enrollment 4/4 | COMPLETE | Four-validator enrollment accepted. |
| G2 Validator Governance | COMPLETE for current rollout | Reviewed validator/governance controls. |
| G3 Anti-equivocation / replay | COMPLETE for current rollout | Replay/recovery/consensus regressions CI-gated. |
| G4 Genesis / network config | SOURCE COMPLETE; CANARY PENDING | Mainnet 4735489; authenticated historical disk-genesis fix merged via #173. |
| G5 Supply chain | REBUILD REQUIRED | Prior 2/2 production package is superseded; rebuild from post-documentation master. |
| G6 Operations / Disaster Recovery / Upgrade | IN PROGRESS | Rollback proven on .153; successful candidate rejoin still required. |
| G7 Production Federation Acceptance | PENDING | .153 must succeed before .154, then reviewed rolling acceptance. |

## Current sequence

Documentation merge -> reproducible G5 2/2 -> production signature -> exact source/signature pin -> canary 77.90.188.153 -> only after complete success advance 77.90.188.154 -> remaining reviewed rollout -> G7 -> v1.0.0-mainnet decision.

## Preserved failed evidence

Earlier .153 candidates reached existing-chain verification and failed `state: verify existing chain: genesis mismatch`; rollback restored runtime `cf111db0d141e76787b76cc319f97fa6a4608de2868d4ba0d94381ba853fb2b8`. Survivor liveness, mixed-fleet quorum, rollback preflight and testnet preservation were demonstrated.

PR #171 removed dependence on recomputing the historical genesis hash. PR #172 pinned that package. A subsequent canary reproduced the mismatch, isolating remaining structural reinterpretation.

PR #173 corrected the authenticated historical disk-genesis trust boundary. Its first head failed because `strings.EqualFold` lacked the Go `strings` import. Head `2e227702...` compiled but exposed a test retaining the old helper semantics. Head `7d4251c4...` kept V2-metadata rejection on the strict protocol-genesis path. Six workflows passed; SHA-locked merge produced `9b5c38ba175303d96d9f1117a318196635d66629`.

No successful .153 candidate rejoin is claimed. No .154 rollout is authorized.
