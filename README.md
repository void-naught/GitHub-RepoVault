# RepoVault

**Alpha / experimental software.** Expect missing features, defects, data-model changes and breaking upgrades. Do not use for important data or expose it to the public internet.

RepoVault is intended to become a local-first repository library with optional GitHub account integration. The local library and GitHub stars will remain separate collections. Account linking will be optional; synchronisation will be explicit and opt-in.

## Current implementation status

This is an early development scaffold, **not a complete or production-ready application**. The current code provides:

- A Go HTTP service.
- A SQLite-backed local favourites list.
- Add, list and remove endpoints for local favourites.
- A minimal dark web interface.
- A health-check endpoint and a ZimaOS-oriented Docker Compose file.

Not implemented yet: local user authentication, CSRF protection, GitHub OAuth, starred-repository import/synchronisation, repository search/exploration, full Git clones, release monitoring, asset filtering, download queue/resume, retention policies, Android client, backup/restore and production security hardening.

**Security warning:** the current service has no login or access control. Anyone who can reach its HTTP port can view and modify its local favourites. Bind it only to a trusted isolated network. Do not port-forward it, expose it through a public reverse proxy, or use it with sensitive data.

## Build and run (development only)

Requirements: Go 1.23 or newer.

```sh
go mod tidy
go test ./...
go run ./cmd/repovault
```

Open `http://localhost:8080`. Set `REPOVAULT_DATA_DIR` to a writable persistent directory if you do not want the database stored under the working directory.

## Container / ZimaOS

`docker-compose.yml` uses standard Docker Compose runtime configuration and a top-level `x-casaos` metadata extension used by the current ZimaOS App Store packaging documentation. A normal manually imported Compose app can run from its standard Compose sections; the Store metadata is for ZimaOS app presentation/packaging.

The compose file currently references `ghcr.io/void-naught/repovault:0.1.0-alpha.1`. **That image has not been built or published. This Compose file is not installable until a matching image is published.**

## Alpha release policy

- No stability or data-loss guarantees.
- Back up the persistent data directory before upgrades or experiments.
- No automatic destructive migrations or cleanup should be introduced without explicit safeguards.
- Do not treat the current scaffold as a secure multi-user service.

## License

License has not yet been selected. All rights reserved by default until a license is added; do not assume this repository grants permission to redistribute or modify the code.
