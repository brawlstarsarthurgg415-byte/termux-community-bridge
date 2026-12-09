# Termux Community Bridge

TCB is a read-only diagnostics and compatibility project for community software running on Android/Termux.

## Umbrel Community App Store

- Store ID: `termuxbridge`
- App ID: `termuxbridge-server`
- Store URL: `https://github.com/brawlstarsarthurgg415-byte/termux-community-bridge`

Add the store URL in Umbrel's Community App Stores screen. The store now contains an app package at `termuxbridge-server/`.

## TCB Server app

The Umbrel app provides a small web dashboard and JSON API:

- `/` — dashboard
- `/api/health` — service health
- `/api/doctor` — read-only environment report

The container is built for `linux/amd64` and `linux/arm64` and published to GHCR by GitHub Actions. The first published image must be made public in the GitHub Packages settings before Umbrel can pull it.

**Important limitation:** the current dashboard diagnoses its own container only. It does not inspect the Android/Termux host, control QEMU, or manage VMs. A separate Termux-side agent and an authenticated local connection are needed for host diagnostics. No privileged host mounts or Docker socket access are enabled.

## Build and run locally

    go test ./...
    go run ./cmd/server

Open `http://localhost:8080`.

Build the CLI:

    GOTOOLCHAIN=local go build -o tcb ./cmd/tcb
    ./tcb doctor
    ./tcb doctor --json

Go 1.22+ is required. The project uses the Go standard library.

## Compatibility model

- **Native**: runs directly in Termux.
- **Adapted**: needs a Termux-specific package, wrapper, or configuration.
- **VM**: needs a Linux guest for capabilities unavailable to Android apps.

Compatibility is tested per app and device profile; universal compatibility is not assumed.

## Safety

The current diagnostics are read-only. They do not install packages, start host services, mount filesystems, or modify user data. Never include passwords, tokens, or private keys in reports or issues.
