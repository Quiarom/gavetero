# ADR 0007: Universal Read-Only UPnP IGD Baseline Adapter

## Context

Home networks run hundreds of router models (modern TP-Link Archer/Deco, ASUS, Netgear, D-Link, ISP gateways). Vendor-specific web UI parsers take time to capture and verify against real hardware, which leaves first-time users without live router observations if their exact model is not in the adapter registry yet.

Most modern and legacy consumer routers implement the standard **UPnP Internet Gateway Device (IGD)** protocol on the local LAN (`WANIPConnection:1`, `WANIPConnection:2`, or `WANPPPConnection:1`), exposing:

- Device identity (`manufacturer`, `modelName`, `modelNumber`, `friendlyName`) via an HTTP `GET` XML description document.
- Live WAN status and uptime via SOAP `GetStatusInfo`.
- Active UPnP port mappings via SOAP `GetGenericPortMappingEntry`.

## Decision

1. **Introduce `internal/adapters/upnpigd`:** Implement `domain.RouterAdapter` (and `SecurityCapability`) using only the Go standard library (`net/http`, `encoding/xml`).
2. **Strict Read-Only SOAP Allowlist:** Although UPnP SOAP requires HTTP `POST`, `upnpigd` enforces an explicit compile-time allowlist containing **only** two read-only actions:
   - `GetStatusInfo`
   - `GetGenericPortMappingEntry`
   Mutating UPnP actions (`AddPortMapping`, `DeletePortMapping`, `ForceTermination`, `RequestConnection`) are rejected with `domain.ErrWriteForbidden` and covered by unit tests.
3. **Honest 4-State Boundaries:** UPnP IGD cannot observe Wi-Fi encryption, WPS, DMZ, remote management, or DHCP leases. Those capabilities return `domain.ErrUnverifiedEndpoint` (`unsupported_or_unverified`) and are never guessed as safe or empty.
4. **LAN-Only Safety:** Description URLs and control URLs are restricted to loopback / RFC1918 IP addresses matching the target router, with a 2 MiB response body cap and no cross-host redirects.
5. **Fallback & Opt-in Activation:** `router-core serve` supports `--upnp` (no router admin password needed) and falls back to UPnP IGD detection when vendor-specific login does not match a known family.
