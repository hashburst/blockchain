# HashBurst Technical Deployment & Forensic Evidence Manual
# Manuale Tecnico di Deployment & delle Evidenze Forensi

Updated / Aggiornato: 2026-11-28.

Every production transition is bound to an exact Git commit, reviewed Pull Request (PR), Continuous Integration (CI) result, artifact SHA256, signing identity and operational marker. Failed runs are retained when they prove a boundary or correction path. A rollback proves fail-closed recovery; it does not prove candidate success.

Software Bill of Materials (SBOM), provenance, manifest, checksums and production signatures belong to G5. Disaster Recovery (DR), rollback and upgrade evidence belong to G6. Federation acceptance belongs to G7.

## Network and rollout identity

Mainnet chain ID is 4735489. Testnet chain ID is 4735490 and remains separate. Production validator progression is .153 -> .154 -> .155 -> .157, one reviewed step at a time. .154 is forbidden until .153 completes candidate rejoin plus federation/testnet acceptance.

## Authenticated-genesis forensic sequence

A signed candidate reached .153 but failed existing-chain verification with `genesis mismatch`. Automatic rollback restored the prior runtime and safety boundary. PR #171 changed historical-genesis handling so authenticated production disk identity was not rejected merely because the current implementation generated a different hash. PR #172 pinned the corresponding package.

The next .153 canary reached `HVM_CHAIN_VERIFY_BEGIN blocks=2431` and again failed `state: verify existing chain: genesis mismatch`, isolating remaining current-structure assumptions.

PR #173 corrected the trust boundary: `OpenExistingBlockchain` authenticates persisted block zero against configured genesis and the configured checkpoint before historical compatibility is available. The compatibility helper retains identity/index/legacy constraints but does not reinterpret authenticated historical metadata through current codec assumptions. Generic/new genesis verification remains strict.

PR #173 evidence: base `ac2344e3ac927e708956cc77afc90ed44d49361d`; initial correction failed compilation because `strings.EqualFold` lacked the `strings` import; `2e227702e1c993bff2cf2d6cd5c5adab84b286cd` fixed compilation and exposed the old regression expectation; `7d4251c4ff32ba4a57c8b07da5ea054bf3f5c1ad` kept V2-metadata rejection on the strict path; six workflows passed; SHA-locked merge produced `9b5c38ba175303d96d9f1117a318196635d66629` with valid GitHub signature.

This is source acceptance, not proof that .153 can rejoin. That requires a fresh reproducible G5 package, production signature, exact orchestrator pin and successful canary.

## Evidence retention

Preserve failed run IDs, source SHA, package hashes, bounded journal windows, rollback bundle hashes and terminal markers. Deleting merged branches must never be used to erase failed evidence.

Next checkpoint: documentation merge -> G5 2/2 -> production signature -> pin PR -> .153 canary. Record success or fail-closed rollback before changing G6/G7 status.
