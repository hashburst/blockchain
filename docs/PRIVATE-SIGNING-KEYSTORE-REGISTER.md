# Private Signing & Keystore Register / Registro Privato Firme & Keystore

**Classification / Classificazione:** operational-security register. Never commit private keys, seed phrases, passwords, recovery secrets or raw keystore contents.

This living register records cryptographic roles and custody boundaries without secret material.

| Identity / Identita | Purpose / Scopo | Custody boundary / Confine | Public evidence allowed |
|---|---|---|---|
| Founder authorization | Economic/founder authorization | Offline founder signing computer; never GitHub, Control Runner, validator, API or dashboard | Public key/fingerprint, signed authorization, SHA256 |
| Production release signing | Sign production G5 `SHA256SUMS` | Root-only Founder Control Runner; separate from founder/validator keys | Public trust anchor, fingerprint, signature SHA256 |
| Validator consensus keys | Consensus participation | Local validator service identity/host | Public validator enrollment |
| Validator/P2P identities | Peer/network identity | Corresponding mainnet host/configuration | Public peer identity where required |
| Wallet/self-custody keys | Transaction authorization | User encrypted keystore/offline signer | Public address and signed transactions |

Founder, release, validator-consensus, P2P and wallet keys are distinct trust domains. Production G5 signing must never use founder or validator private keys.

Maintain for each operational identity: role, public fingerprint, public-key SHA256 where applicable, creation/rotation date, custody class, owner/service identity, allowed/forbidden use, revocation status and evidence reference. Secret values are deliberately excluded.

Current production builder identity is `founder-control-runner` with process `g5-production-release-v1`; release signing remains a separate identity. The next package must be rebuilt from the post-documentation master and receive new exact source/signature pins.
