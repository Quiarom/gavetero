# Gavetero

> **The missing CLI, local API, and MCP server for your home router. See who's connected, check if your Wi-Fi is exposed, and ask your AI — read-only, local-first, all in one Go binary.**

[![CI](https://github.com/Quiarom/gavetero/actions/workflows/ci.yml/badge.svg)](.github/workflows/ci.yml)
[![Go 1.25+](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Read-Only](https://img.shields.io/badge/Mode-Read--Only-22c55e)](internal/architecture_test.go)

---

## Why Gavetero?

Whether you run a **modern TP-Link Archer** in your homelab or an **older ISP router** at home, almost no consumer router gives you a clean CLI, a local JSON API, or an MCP server.

To answer simple questions — *"Who is on my Wi-Fi?"*, *"Is remote management or WPS open?"*, *"Is my WAN up?"* — you usually have to fight a slow web UI, install a cloud phone app, or risk flashing custom firmware.

Gavetero gives your router a safe, local interface **without touching its firmware**:

- **Looks, never touches.** Strictly read-only — it can never change settings, reboot, or brick your router.
- **Never guesses.** If Gavetero can't read a setting on your router, it tells you *"I couldn't check this"* — never *"safe"*.
- **Stays on your network.** Runs locally on your machine. Your router password is read from stdin/env and cleared from memory; weird device names on your Wi-Fi can't trick your AI.
- **Bring your own AI (or skip AI completely).** Plug `gvt mcp` directly into **Claude Code, Cursor, Hermes, OpenCode, or OpenClaw** with zero extra API keys — or run `gvt connect` to pick **Ollama (100% local), OpenAI, OpenRouter, GMI Cloud**, or any OpenAI-compatible endpoint.

---

## Try it in 10 seconds (no router or API key needed)

### 1. Install (Linux & macOS — amd64 / arm64)

One command, no sudo, no Go required, SHA-256 checksum verified:

```sh
curl -sSf https://raw.githubusercontent.com/Quiarom/gavetero/main/install.sh | bash
```

*(Building from source? Run `make install-user`.)*

### 2. Inspect the built-in sample router

```sh
gvt inspect
```

Every fresh install ships with sample router data embedded inside the binary, clearly labeled `mock` so you can test the CLI, JSON output, and MCP flow before pointing it at a real router.

### 3. Plug into Claude Code, Cursor, Hermes, or OpenClaw (MCP — zero API keys)

```sh
# Claude Code (one command)
claude mcp add gavetero -- gvt mcp

# Or print the JSON config for Cursor, Claude Desktop, Hermes, OpenCode, or OpenClaw
gvt integrations mcp json
```

All 5 MCP tools (`detect_router`, `inspect_router`, `list_clients`, `check_security_surface`, `doctor_local_env`) are annotated `readOnlyHint: true` and `destructiveHint: false`.

### 4. Inspect your real router (read-only)

```sh
# Check your local environment and gateway (works on Linux + macOS, ignores VPN interfaces)
gvt doctor

# Identify your router and check if universal read-only UPnP IGD is available
gvt detect

# Modern routers with UPnP IGD (WAN status, uptime, identity, active port mappings — NO password needed!)
gvt inspect --live --upnp --host 192.168.1.1
gvt mcp --live --upnp --host 192.168.1.1

# Or full vendor adapter inspection (password via stdin, never via --password flag)
echo "$ROUTER_ADMIN_PASSWORD" | \
  gvt inspect --live --host 192.168.1.1 --router-password-stdin
```

### 5. Optional: ask questions directly in your terminal (`gvt connect` + `gvt ask`)

```sh
# Interactive menu: choose Ollama (100% local), OpenAI, OpenRouter, GMI Cloud, or custom
gvt connect

# Or configure local Ollama in one command (no API key needed)
gvt connect --provider ollama --model qwen2.5:7b

# Ask in English, Spanish, or any language — answers match your question's language
gvt ask "Is my Wi-Fi exposed?"
gvt ask "Who is connected right now?" --live --host 192.168.1.1 --router-password-stdin
```

---

## The Router Check Scene (why "unknown" is never "safe")

Imagine you ask an AI assistant: *"Is WPS or remote management turned on in my router?"*

1. Gavetero queries your router's local management endpoints in read-only mode.
2. Your router returns DHCP clients and WAN status, but responds `HTTP 501` on the WPS and remote-management endpoints.
3. A naive script or LLM sees "no data" and reassures you: *"WPS is off, your network looks safe!"*
4. **Gavetero refuses to guess.** It marks those checks as `unsupported_or_unverified` and tells you clearly what it **did** verify and what it **could not** check.

---

## Supported Routers

Gavetero is built for **both modern and older home routers** — no firmware replacement needed. We only mark a router as **Verified** once its login and read-only parsing are proven against real hardware captures:

| Router family | Status | Notes |
| :--- | :--- | :--- |
| **Built-in Sample Router** | Ready out of the box | Embedded mock data for instant CLI / MCP / Dashboard testing |
| **Universal UPnP IGD (Modern & ISP routers)** | Ready (`--upnp`, ADR 0007) | Read-only WAN status, uptime, identity & active port mappings — **no router password required** |
| **TP-Link WR841N / userRpm** | Verified (hardware) | Read-only status, identity, DHCP clients, capability matrix |
| **Sercomm (AT904X & ISP gateways)** | Experimental (ADR 0006) | Auto-detected via `/data/user_lang.json`; read-only JSON-RPC |
| **Modern TP-Link (Archer / Deco)** | UPnP baseline + full adapter roadmap ([Issue #3](https://github.com/Quiarom/gavetero/issues/3)) | Detected by `gvt detect`; run `gvt capture <ip>` to help verify full adapter |
| **ASUS / Huawei / Sagemcom / others** | UPnP baseline + community-driven | Detected by `gvt detect`; add full adapter via `gvt capture <ip>` |

> **Don't see full adapter support for your router yet?** Run **`gvt capture <your-router-ip>`** — it collects unauthenticated read-only fingerprints, automatically strips passwords, cookies, MACs, SSIDs, tokens, and public IPs, and saves a compact JSON file you can attach to a [**New Router Support**](https://github.com/Quiarom/gavetero/issues/new?template=router_capture.yml) issue without writing Go.

---

## Web Landing Page, Local Dashboard & Desktop App

Gavetero also includes a bilingual (**EN / ES**) web UI (`frontend/`) with:
- **Overview & Interactive `/v0` API Explorer** (try the JSON response format right in your browser)
- **Local Dashboard** (inspect WAN status, DHCP leases, and honest capability badges against sample data or `router-core serve`)
- **AI Assistant view** + optional **Tauri Desktop shell** (`frontend/src-tauri`)

```sh
cd frontend && npm install && npm run dev
```

---

## CLI Reference

```text
gvt inspect                              # read router state (sample router by default; --live --upnp for passwordless UPnP IGD)
gvt detect [host]                        # check reachability, router family, and UPnP IGD availability
gvt capture [host]                       # create a sanitized read-only capture JSON for adding a new router model
gvt doctor                               # check CLI, config, AI provider, gateway, and adapters (no router contact)
gvt mcp [--live --upnp --host <ip>]      # run read-only stdio MCP server (zero API key needed)
gvt connect / gvt auth                   # interactive provider menu (Ollama, OpenAI, OpenRouter, GMI, custom)
gvt auth status | logout                 # inspect or remove stored API keys from OS keyring
gvt ask "<question>" [--dry-run]         # ask a plain-language question via your connected AI provider
gvt integrations install <agent>         # install SKILL.md for claude-code, cursor, hermes, opencode, openclaw, omp
gvt integrations mcp [client]            # print ready-to-paste MCP config snippet
gvt version                              # print build version
```

---

## Under the Hood (For Engineers)

### Architecture

Gavetero compiles into a single static Go binary (`CGO_ENABLED=0`) that embeds its local HTTP runtime (`router-core`), reasoning sidecar (`router-core-agent`), sample fixtures, and installable agent skill:

```text
┌────────────────────────────────────────────────────────────────┐
│                          gvt / gavetero                        │
│  ┌──────────────┐   ┌──────────────────┐   ┌────────────────┐  │
│  │  router-core │◄──│  gvt mcp (stdio) │   │ router-core-   │  │
│  │  (HTTP /v0)  │◄──│  or gvt inspect  │   │ agent (BYO LLM)│  │
│  └──────▲───────┘   └──────────────────┘   └────────────────┘  │
│         │ read-only local HTTP / UPnP IGD (RFC1918 only)       │
└─────────┼──────────────────────────────────────────────────────┘
          │
   ┌──────┴─────────────────────────────┐
   │  Home Router (Modern or Old)       │  ← real router on LAN
   │  UPnP IGD / TP-Link / Sercomm /    │     or embedded mock data
   │  Built-in Sample Router            │
   └────────────────────────────────────┘
```

### The 4-State Observation Contract (`/v0`)

Every live observation follows the [v0 observation contract](docs/CONTRACT_V0.md) and carries one of four explicit states (mock responses always carry `mode: "mock"`, `provenance: "fixture"`, and `state: "mock"` — never `verified`):

| State | Meaning | Example |
| :--- | :--- | :--- |
| `verified` | Live router returned usable data | Firmware version or UPnP port mappings read from router |
| `absent` | Source was read and had no entries | Empty observed DHCP lease list or 0 UPnP port mappings |
| `unsupported_or_unverified` | Router or adapter doesn't verify this yet | HTTP 501 on WPS or unverified capability |
| `unavailable` | Network or parse error | Timeout reaching router IP |

### Honest Proof (Automated Guardrails)

Security and honesty guarantees are enforced automatically in CI on every PR:

- **Read-only enforcement:** [`internal/architecture_test.go`](internal/architecture_test.go) fails CI if mutating HTTP calls (`POST`/`PUT`/`DELETE`) enter router runtime paths (with narrow, audited read-only exemptions for Sercomm JSON-RPC in [ADR 0006](docs/adr/0006-sercomm-read-adapter.md) and UPnP IGD `GetStatusInfo`/`GetGenericPortMappingEntry` allowlist in [ADR 0007](docs/adr/0007-upnp-igd-universal-adapter.md)).
- **Secret boundary enforcement:** [`internal/secret_boundary_test.go`](internal/secret_boundary_test.go) asserts that router passwords, Wi-Fi PSKs, WPS PINs, cookies, and session tokens never appear in model-facing JSON.
- **Untrusted input isolation:** Router strings (SSIDs, DHCP hostnames, firmware labels) are wrapped in `domain.Untrusted` so LAN devices cannot prompt-inject your AI.
- **Supply-chain transparency:** Every tagged release publishes **SHA-256 checksums**, **SPDX SBOMs**, and **GitHub build provenance attestations** for Linux & macOS (`amd64` / `arm64`).
- **No doc drift:** [`internal/docs_contract_test.go`](internal/docs_contract_test.go) checks in CI that documentation never advertises retired limitations or removed commands.

### Development

```sh
make build          # compile gavetero + embedded sidecars + router-core-learn
make test           # go test ./...
make check          # gofmt + vet + go test -race + frontend tests
make install-user   # install gavetero + gvt symlink to ~/.local/bin
```

## License

MIT — see [LICENSE](LICENSE).
