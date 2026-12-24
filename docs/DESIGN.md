# Design principles: go-hyperliquid

The invariants are in [AGENTS.md](../AGENTS.md); this page names the boundaries to preserve.

## Layering

- Start at [NewClient](../client.go) and [Perpetuals](../perpetuals/). The [engine](../internal/engine/) coordinates actions, signing, transport and nonce allocation. Keep shared protocol logic below the section layer.

## Contract

- Preserve the exact encoding used by [actions](../internal/action/) and [signing](../internal/signing/). Check key order, omitted fields, vault selection and the signing domain against [vectors](../internal/action/vectors_test.go). Preserve nonce uniqueness across clients sharing a signer.
- Keep prices and sizes in [fixed-point types](../types/fixed.go). Validate against [precision rules](../types/precision.go) before I/O. Do not silently round. Preserve individual action outcomes and unrecognized payloads.
- Follow the file headers, typed declarations, initialisms and time suffixes in [handoff.md](../handoff.md). Use [codec](../internal/codec/) for JSON. Record verified protocol discrepancies in [API notes](API-NOTES.md).

## Hot path

- Preserve zero allocations for order encoding, nonce generation and price normalization; `make bench` checks them.
- Do not add reflection or allocations; measure before and after under identical conditions.
