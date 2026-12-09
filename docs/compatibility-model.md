# Compatibility model

Every app is evaluated against a specific device profile. A single global "Termux compatible" label is not reliable.

## Routes

- **native**: all required capabilities are available directly in Termux.
- **adapted**: a documented Termux-specific adapter or replacement is needed.
- **vm**: the app needs a Linux guest for kernel features, services, or runtime behavior unavailable to Android apps.
- **blocked**: a hard requirement cannot currently be met.
- **unknown**: not enough evidence has been collected.

## Evidence levels

- **detected**: a command or capability was found.
- **smoke-tested**: a non-destructive check passed.
- **verified**: the app's documented core workflow passed on the named device profile.
- **failed**: a reproducible test failed.

A command being present is not proof that an application works. For example, finding the Docker CLI does not prove that a Docker daemon is available.

## Safety

Preflight checks must be read-only. Installation, service startup, filesystem mounts, network exposure, and data migration require separate explicit user approval.
