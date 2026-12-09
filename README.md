# Termux Community Bridge

TCB is a diagnostics and compatibility layer for community applications running on Android through Termux.

## Umbrel Community App Store

This repository now includes the Umbrel community-store descriptor:

- Store ID: `termuxbridge`
- Store name: `Termux Community Bridge`
- Store manifest: `umbrel-app-store.yml`

Add this repository URL in Umbrel's Community App Stores screen:

`https://github.com/brawlstarsarthurgg415-byte/termux-community-bridge`

**Important:** the store descriptor is in place, but no installable Umbrel app is published yet. TCB is currently a Termux CLI diagnostic tool; it does not yet have the containerized service and host-side bridge required for a useful Umbrel app. Adding the store can register the catalog, but it will not make TCB appear as an installable app yet.

The official Umbrel community-store format requires an `umbrel-app-store.yml` at the repository root, and each published app needs its own folder containing `umbrel-app.yml` and `docker-compose.yml`. App IDs must begin with the store ID. See the [official template](https://github.com/getumbrel/umbrel-community-app-store).

## Execution routes
- **Native**: runs directly in Termux.
- **Adapted**: needs a Termux-specific package, wrapper, or configuration.
- **VM**: needs a Linux guest for capabilities unavailable to Android apps.

## Current status
Milestone 0.1 is read-only diagnostics. It does not install packages, start services, mount filesystems, or modify user data.

## Build and run
    pkg install golang
    GOTOOLCHAIN=local go build -o tcb ./cmd/tcb
    ./tcb doctor
    ./tcb doctor --json

The binary uses only the Go standard library. Go 1.22+ is required to build.

## Roadmap
- [x] Read-only environment diagnostics
- [ ] Machine-readable app compatibility manifests
- [ ] Native / Adapted / VM classification
- [ ] Safe preflight checks and reproducible reports
- [ ] Umbrel app package and Termux host bridge

Compatibility is a testing goal, not a universal promise. Results will be reported per app and device profile.

## Safety
TCB will not silently install software or change device configuration. Future modifying operations must require explicit user action.

## Contributing
Include device model, Android version, Termux version, app version, exact command, and relevant logs. Never include passwords, tokens, or private keys.
