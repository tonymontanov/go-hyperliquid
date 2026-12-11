# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow
[Semantic Versioning](https://semver.org/).

## [1.0.3] — 2026-12-11

### Fixed
- Closing a client during signing, REST requests or WebSocket subscriptions now cancels pending work and safely releases signing keys.

## [1.0.2] — 2026-10-25

### Added
- `perpetuals.AccountClient.GetUserRole(ctx, address)` — info `userRole`
  (weight 60): master / agent (with the master it signs for) / vault /
  sub-account / missing. Lets a desk detect the API wallet address used as the
  account address — the first live run of the desk connector traded blind that
  way (actions went through, every account-scoped read saw an empty account).

### Fixed
- Error classification: the exchange rejects a modify of a gone order with
  «Cannot modify canceled or filled order» (mainnet, 2026-10-25) — now
  `ReasonMissingOrder` / `IsMissingOrder`, like the cancel text.

### Verified live (mainnet, 2026-10-25, desk connector)
- Signing and action acceptance; `resting` / `filled` / `error` statuses;
  `batchModify` gives the replacement a NEW oid; cancel by oid and by cloid;
  «Order was never placed, already canceled, or filled.» on cancel.
- RTT: order ≈ 0.65–0.75 s, cancel ≈ 0.95–1.05 s (answer after block inclusion).
- `clearinghouseState` subscription pushes every ~5 s; 20-level `l2Book`
  every ~4–5 s; `bbo` ≈ 3 Hz on BTC.

## [1.0.1] — 2026-09-22

### Fixed
- CI: the signing allocation test pinned a platform-dependent absolute count
  (12 on darwin/arm64, 16 on linux/amd64 — the difference is inside decred's
  math/big inverse); it now asserts strictly fewer allocations than
  `ecdsa.SignCompact`.
- Lint: staticcheck ST1023 disabled (explicit `var x T = ...` is the house
  style); examples restructured so deferred cleanups run before exit;
  copy-on-write append in the WS subscription registry made explicit.

No behavioural change on the wire.

## [1.0.0] — 2026-09-22 — Perpetuals

First public release. The order path is verified against the official Python
SDK's signing vectors and an in-process exchange mock; live confirmation of
the exchange's acceptance of the docs-only `f` / `a` flags is still pending.

### Added
- Common layer: root `hyperliquid` package (`Client`, `Config`, error / logger /
  metrics re-exports, rate-limit events); `types` (`Fixed`, `Precision`, `Cloid`,
  requests, market and account types).
- Signing: hand-written MessagePack writer, L1 phantom-agent and user-signed
  EIP-712 schemes, pure-Go secp256k1 signer, lock-free per-signer nonce generator.
  30 reference vectors generated with the official Python SDK.
- Actions: `order`, `cancel`, `cancelByCloid`, `modify`, `batchModify`,
  `scheduleCancel`, `noop`, `updateLeverage`, `updateIsolatedMargin` (incl. the
  docs-only `f` / `a` flags, builder codes, `expiresAfter`, `vaultAddress`).
- Transports: REST (`/info`, `/exchange`, proxy / custom client), supervised
  WebSocket (resubscribe, keepalive, `post` requests).
- SDK-side rate-limit accounting: IP weight window, address-budget mirror,
  `RateLimitEventObserver`, optional local fail-fast guard.
- `perpetuals` section: Trading (REST and WS post), Account, MarketData, Stream.
- Examples `market-data` (keyless) and `simple-trade` (testnet, gated).
- Tooling: Makefile, golangci-lint config, GitHub Actions (fmt, vet, race,
  cgo-free build, lint), vector generator script.
- Shared WebSocket subscriptions: several consumers of one feed share a single
  exchange subscription; `ErrSubscriptionConflict` guards incompatible payloads.
- `Stream().WatchAccountState` (`clearinghouseState` snapshots) and
  `Stream().IsConnected()`.
- Own RFC 6979 signing routine on decred primitives (byte-identical to
  `ecdsa.SignCompact`, 12 allocations per signature instead of 29).

### Fixed (found by live smoke runs before the first release)
- `DefaultConfig()` + `Testnet = true` kept the mainnet URLs.
- Exchange statistics with more than 8 decimals failed `Fixed` decoding.
- One out-of-range `allMids` entry (testnet junk pair) failed the whole request.

[1.0.1]: https://github.com/tonymontanov/go-hyperliquid/releases/tag/v1.0.1
[1.0.0]: https://github.com/tonymontanov/go-hyperliquid/releases/tag/v1.0.0
