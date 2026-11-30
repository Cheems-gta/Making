# Making

Making is an independent Go networking-core project, designed to run without the Doreena GUI or Android runtime.

## Android native engine — 2026-11-30 stable snapshot candidate

The native Go source used by the Android Doreena rollback build is now available in [native/quic](native/quic/). This is distinct from the Windows standalone foundation below. Source base: Cheems-Core `148b1034255a4a097695baf6c173c1f545a51ae1`; integration patches: Cheems-Clash `ed2a86db83e54426b8e55f61d6d9bf17eff3c6bd` (the Android rollback workflow-only rebuild was `dbc51cb6`). The Android UI and experimental automatic recovery are not included. The Go module path is intentionally preserved for existing imports. The native TUN adapter requires the Android host integration and is not a standalone Windows VPN.

Includes the existing transports, native tunnel counters, DNS cancellation and cache fixes, stream relay and UDP fixes, and the existing regression tests. See [provenance](native/quic/SNAPSHOT.md), the retained [GPL license](native/quic/COPYING) and [third-party notices](native/quic/THIRD_PARTY_NOTICES.md). Source sync is not a new device verification or a guarantee of network performance. TLS verification bypass is insecure; use trusted certificates and verified endpoints.

## Standalone v0.1 — foundation preview

**This is a proof-of-concept TCP proxy runtime, not the full Android Making transport engine.**
The current published Go source supports:

- Authenticated loopback SOCKS5 CONNECT and HTTP CONNECT listeners
- TCP forwarding through an **existing upstream HTTP or SOCKS5 proxy**
- JSON configuration with explicitly required upstream (no silent DIRECT fallback)
- Windows x64 cross-compilation, Go unit and local end-to-end regression tests

**Not implemented in standalone v0.1:** Hysteria2, AnyTLS, TUIC, VLESS, VMess, UDP, TUN, YAML subscriptions, Windows system-proxy control or a GUI. A local READY message is not proof of working remote transport.

## Build from source

Go 1.23 or newer:

```bash
go test ./...
go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o Making-Standalone-Windows-x64.exe ./cmd/making
```

The GitHub Actions **Build Making Standalone Windows** workflow runs the tests and builds a Windows x64 EXE artifact on pushes to main or manual dispatch.

## Run

Copy `config.example.json` to `config.json`, set an appropriately strong local password and the URL of a trusted upstream HTTP/SOCKS5 proxy, then run:

```powershell
.\Making-Standalone-Windows-x64.exe -config config.json
```

Only loopback listeners are allowed. Keep `config.json` private; the repository's `.gitignore` excludes it. Never commit real subscriptions, passwords, tokens or signing keys.

## Cross-platform engine roadmap

- Integrate the established Go transport source and document upstream provenance and licensing
- Introduce common configuration and control API
- Port Hysteria2 and AnyTLS independently of Android's VPNService and gomobile
- Add Windows system-proxy integration and optional TUN
- Extend Linux/macOS/Android support after transport testing

The existing Android engine is in [Cheems-Core / making-latest](https://github.com/Cheems-gta/Cheems-Core/tree/making-latest); the Doreena frontend is in [Cheems-Clash](https://github.com/Cheems-gta/Cheems-Clash). These projects must not be confused with this standalone foundation.

## License notice

The historical Making transport tree includes GPL-covered code and third-party dependencies. This standalone foundation is published as source; a definitive redistribution license for project-authored files must be confirmed with the rights holder(s). Do not assume importing GPL-covered upstream code changes its license. Preserve applicable upstream notices when porting code.
