# Android native engine source snapshot

- Upstream: https://github.com/Cheems-gta/Cheems-Core/tree/148b1034255a4a097695baf6c173c1f545a51ae1/native/quic
- Android integration source: https://github.com/Cheems-gta/Cheems-Clash/tree/ed2a86db83e54426b8e55f61d6d9bf17eff3c6bd/integration
- Android rollback build: https://github.com/Cheems-gta/Cheems-Clash/commit/dbc51cb62f94bff4296e4148aff8be31148bba0b

All upstream native/quic sources, tests and dependency manifests are retained. Native portions of patch_making_timeout.py (TUN close ordering and bounded shutdown, Stop order, HY2 and AnyTLS probes), patch_stream_relay.py (TCP relay and DNS deadline), automatic/tunnel.patch and automatic routing files are applied in the same order as the pinned Android build. The preflight and automatic-service patches target Java only and are not part of this native module. The Doreena Java/Kotlin UI, including traffic display and experimental recovery, is not included. The CN prefix data revision and license are included alongside the data. The upstream Go module import path is preserved. No subscriptions or credentials are added.

Run the native tests on Linux: `cd native/quic && go mod verify && go test ./... -count=1 -timeout=90s && go vet ./...`.

The root Windows foundation remains separate. No claim of native Windows TUN support or independent Android binary verification is made. The existing optional unverified TLS mode can permit server impersonation; do not disable verification for normal use.
