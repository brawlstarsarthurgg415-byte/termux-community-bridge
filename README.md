# Termux Community Bridge

TCB is a diagnostics and compatibility layer for community applications running on Android through Termux.

## Execution routes
- **Native**: runs directly in Termux.
- **Adapted**: needs a Termux-specific package, wrapper, or configuration.
- **VM**: needs a Linux guest for capabilities unavailable to Android apps.

## Current status
Milestone 0.1 is read-only diagnostics. It does not install packages, start services, mount filesystems, or modify user data.

## Build and run
    pkg install golang
    go build -o tcb ./cmd/tcb
    ./tcb doctor
    ./tcb doctor --json

The binary uses only the Go standard library. Go 1.22+ is required to build.

## Roadmap
- [x] Read-only environment diagnostics
- [ ] Machine-readable app compatibility manifests
- [ ] Native / Adapted / VM classification
- [ ] Safe preflight checks and reproducible reports
- [ ] Optional adapter for the Umbrel community app catalog

Compatibility is a testing goal, not a universal promise. Results will be reported per app and device profile.

## Safety
TCB will not silently install software or change device configuration. Future modifying operations must require explicit user action.

## Contributing
Include device model, Android version, Termux version, app version, exact command, and relevant logs. Never include passwords, tokens, or private keys.
