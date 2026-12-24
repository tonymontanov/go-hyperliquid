# Security: go-hyperliquid

- Signing keys and exact signing behaviour live in [internal/signing](../internal/signing/); signing material is never logged or copied into fixtures.
- Action and signing tests use deterministic synthetic vectors. Never put real keys, private paths, internal project references or account data into public files, fixtures, logs or reports.
- Use local fixtures; never contact live services from routine tests. `make smoke` accesses the network and `make vectors` regenerates fixtures; both require explicit authorization. Testnet confirmation, publication, tagging, committing and pushing require separate authorization.
- Preserve the module path and public signatures unless the task specifically changes them.
- Report suspected leaks or vulnerabilities to the repository operator; do not disclose them outside the private workspace.
