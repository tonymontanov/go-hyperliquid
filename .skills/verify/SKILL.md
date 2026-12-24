---
name: verify
description: Verify a change to the Hyperliquid SDK before reporting it done — pick a contract test for the changed behaviour, run it, check the observation and state what remains unverified. Use before saying works, fixed or done.
---

# Verify a change

Read [docs/testing.md](../../docs/testing.md). Run from the module root.

## Steps

1. State the expected observation and the failure it must catch. For a bug, reproduce the case before the fix.
2. Run a targeted contract check, for example:
   `go test -count=1 -v ./perpetuals -run '^TestCreateOrderRequestAndStatuses$'`
   Check the encoded order and individual statuses, including a rejected item and an unrecognized status. Unknown status must not be reported as accepted.
3. Check the neighbouring case. Use [nonce tests](../../internal/nonce/nonce_test.go) for concurrency changes and [action vectors](../../internal/action/vectors_test.go) for encoding changes.
4. `make check` covers formatting checks, vet and race tests; `make bench` covers affected hot paths. Preserve zero allocations for order encoding, nonce generation and price normalization. `make vectors` regenerates fixtures and `make smoke` accesses the network: both require explicit authorization.
5. For a hot path use `-run '^$' -bench` and `-benchmem -count=3` before and after; compare median `ns/op`, `B/op` and `allocs/op`.
6. Check that the selected tests ran: test names, assertions, skipped cases and exit status. No matching tests is no evidence.

## Report

Result first, then commands run, what they established, and any unverified property with its reason. A fixture verifies the implemented contract for those inputs; it cannot prove live venue behaviour.
