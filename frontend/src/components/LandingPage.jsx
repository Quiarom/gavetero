import React, { useState } from "react";
import {
  ShieldCheck,
  Cpu,
  Lock,
  Radio,
  ArrowRight,
  CheckCircle2,
  Code2,
  Sparkles,
  Terminal,
  Eye,
  Copy,
  Check,
  Bot
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardHeader, CardTitle, CardDescription } from "@/components/ui/card";
import { mockObservations } from "@/data/mockData";

const QUICKSTART_TABS = {
  install: {
    label: "Install (Linux / macOS)",
    command: "curl -sSf https://raw.githubusercontent.com/Quiarom/gavetero/main/install.sh | bash && gvt inspect",
    hint: "Single Go binary with built-in sample router — try it in 10 seconds with zero hardware or API keys."
  },
  mcp: {
    label: "MCP (Claude / Cursor / Hermes)",
    command: "claude mcp add gavetero -- gvt mcp",
    hint: "Zero extra API keys. Strictly read-only tools annotated with readOnlyHint=true."
  },
  connect: {
    label: "BYO AI (Ollama / OpenAI / GMI)",
    command: "gvt connect",
    hint: "Interactive CLI menu: pick local Ollama (no key), OpenAI, OpenRouter, GMI Cloud, or custom."
  }
};

export function LandingPage({ onOpenDashboard, onOpenAssistant }) {
  const [selectedEndpoint, setSelectedEndpoint] = useState("/v0/device");
  const [quickstartTab, setQuickstartTab] = useState("install");
  const [copiedKey, setCopiedKey] = useState("");

  const endpointData = mockObservations[selectedEndpoint];
  const activeQuickstart = QUICKSTART_TABS[quickstartTab];

  const copyToClipboard = (text, key) => {
    navigator.clipboard?.writeText(text);
    setCopiedKey(key);
    setTimeout(() => setCopiedKey(""), 2000);
  };

  return (
    <div className="space-y-24 py-8 pb-20">
      {/* Hero Section (ISO 24495 Plain Language) */}
      <section className="relative overflow-hidden pt-6 pb-12 sm:pt-12">
        <div className="absolute inset-0 -z-10 bg-neutral-950" />

        <div className="mx-auto max-w-5xl text-center px-4 sm:px-6">
          <div className="inline-flex items-center gap-2 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-3 py-1 text-xs font-medium text-emerald-400 mb-8">
            <Sparkles className="h-3.5 w-3.5" />
            <span>Open-source • Single Go binary • Read-only</span>
          </div>

          <h1 className="text-4xl font-extrabold tracking-tight text-white sm:text-6xl font-sans">
            Talk to your home router — <br className="hidden sm:block" />
            <span className="bg-gradient-to-r from-emerald-400 via-teal-300 to-cyan-400 bg-clip-text text-transparent">
              safely, from CLI or AI
            </span>
          </h1>

          <p className="mt-6 text-lg text-slate-300 max-w-3xl mx-auto leading-relaxed">
            The missing CLI, local API, and <strong className="text-emerald-400 font-semibold">built-in MCP server</strong> for home routers — modern TP-Link models and older ISP gateways alike. See who is connected, check if your Wi-Fi is exposed, and never flash firmware.
          </p>

          <div className="mt-10 flex flex-wrap items-center justify-center gap-4">
            <Button
              size="lg"
              onClick={onOpenDashboard}
              className="gap-2 bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-semibold shadow-lg shadow-emerald-950/40"
            >
              Open Live Dashboard
              <ArrowRight className="h-4 w-4" />
            </Button>
            {onOpenAssistant && (
              <Button
                size="lg"
                variant="outline"
                onClick={onOpenAssistant}
                className="gap-2 border-slate-700 bg-slate-900/80 text-slate-200 hover:bg-slate-800"
              >
                <Bot className="h-4 w-4 text-emerald-400" />
                Try AI Assistant
              </Button>
            )}
            <a
              href="#api-explorer"
              className="inline-flex items-center gap-2 rounded-lg border border-slate-800 bg-slate-950 px-5 py-2.5 text-sm font-medium text-slate-300 hover:bg-slate-900 transition-colors"
            >
              <Code2 className="h-4 w-4 text-cyan-400" />
              Explore /v0 API
            </a>
          </div>

          {/* Interactive CLI / MCP Quickstart Box */}
          <div className="mt-12 mx-auto max-w-3xl text-left rounded-xl border border-slate-800 bg-slate-950 overflow-hidden shadow-2xl">
            <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-800 px-3 py-2 bg-slate-900/70">
              <div className="flex flex-wrap gap-1.5">
                {Object.entries(QUICKSTART_TABS).map(([key, tab]) => (
                  <button
                    key={key}
                    type="button"
                    onClick={() => setQuickstartTab(key)}
                    className={`px-3 py-1 rounded-md text-xs font-mono transition-colors cursor-pointer ${
                      quickstartTab === key
                        ? "bg-emerald-500/20 text-emerald-300 border border-emerald-500/40"
                        : "text-slate-400 hover:text-slate-200"
                    }`}
                  >
                    {tab.label}
                  </button>
                ))}
              </div>
              <button
                type="button"
                onClick={() => copyToClipboard(activeQuickstart.command, "quickstart")}
                className="flex items-center gap-1.5 text-xs text-slate-400 hover:text-slate-200 font-mono transition-colors cursor-pointer px-2 py-1"
              >
                {copiedKey === "quickstart" ? <Check className="h-3.5 w-3.5 text-emerald-400" /> : <Copy className="h-3.5 w-3.5" />}
                <span>{copiedKey === "quickstart" ? "Copied" : "Copy"}</span>
              </button>
            </div>
            <div className="p-4 font-mono text-xs sm:text-sm text-emerald-300 overflow-x-auto flex items-center gap-2">
              <Terminal className="h-4 w-4 text-slate-500 shrink-0" />
              <code>{activeQuickstart.command}</code>
            </div>
            <div className="px-4 pb-3 text-xs text-slate-400">
              {activeQuickstart.hint}
            </div>
          </div>

          {/* Plain-language highlight pills */}
          <div className="mt-8 flex flex-wrap items-center justify-center gap-3 text-xs text-slate-400">
            <div className="flex items-center gap-1.5 px-3 py-1 rounded-md border border-slate-800 bg-slate-900/60 font-mono">
              <Radio className="h-3 w-3 text-emerald-400" />
              TP-Link WR841N • Sercomm • Modern Archer (roadmap)
            </div>
            <div className="flex items-center gap-1.5 px-3 py-1 rounded-md border border-slate-800 bg-slate-900/60 font-mono">
              <Cpu className="h-3 w-3 text-cyan-400" />
              MCP • Ollama • OpenAI • OpenRouter • GMI
            </div>
            <div className="flex items-center gap-1.5 px-3 py-1 rounded-md border border-slate-800 bg-slate-900/60 font-mono">
              <Lock className="h-3 w-3 text-amber-400" />
              100% Read-Only • Local-First • SBOM + SHA-256
            </div>
          </div>
        </div>
      </section>

      {/* Plain-Language Safety Guarantees */}
      <section className="mx-auto max-w-6xl px-4 sm:px-6">
        <div className="text-center mb-12">
          <h2 className="text-2xl font-bold tracking-tight text-white sm:text-3xl">
            Four Simple Rules Gavetero Never Breaks
          </h2>
          <p className="mt-2 text-sm text-slate-400 max-w-xl mx-auto">
            Built for homelabs and everyday home networks — backed by automated CI tests, not promises.
          </p>
        </div>

        <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-4">
          <Card className="border-slate-800 bg-slate-900/40">
            <CardHeader>
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-emerald-500/10 text-emerald-400 mb-2">
                <Eye className="h-5 w-5" />
              </div>
              <CardTitle>Looks, Never Touches</CardTitle>
              <CardDescription>
                Strictly read-only. Gavetero cannot change settings, reboot your router, or flash firmware — enforced by architecture tests in CI.
              </CardDescription>
            </CardHeader>
          </Card>

          <Card className="border-slate-800 bg-slate-900/40">
            <CardHeader>
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-amber-500/10 text-amber-400 mb-2">
                <ShieldCheck className="h-5 w-5" />
              </div>
              <CardTitle>Never Guesses "Safe"</CardTitle>
              <CardDescription>
                If a setting cannot be read, Gavetero reports <code className="text-amber-300">unsupported_or_unverified</code> or <code className="text-amber-300">unavailable</code> — never silently <code className="text-amber-300">false</code>.
              </CardDescription>
            </CardHeader>
          </Card>

          <Card className="border-slate-800 bg-slate-900/40">
            <CardHeader>
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-cyan-500/10 text-cyan-400 mb-2">
                <Lock className="h-5 w-5" />
              </div>
              <CardTitle>Stays on Your Network</CardTitle>
              <CardDescription>
                Only binds to local loopback and private LAN gateways. Your router password never touches disk or model prompts, and device names are treated as untrusted data.
              </CardDescription>
            </CardHeader>
          </Card>

          <Card className="border-slate-800 bg-slate-900/40">
            <CardHeader>
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-purple-500/10 text-purple-400 mb-2">
                <Cpu className="h-5 w-5" />
              </div>
              <CardTitle>Bring Your Own AI</CardTitle>
              <CardDescription>
                Connect Claude Code, Cursor, Hermes, or OpenClaw via built-in <code className="text-purple-300">gvt mcp</code> with zero API keys — or pick local Ollama via <code className="text-purple-300">gvt connect</code>.
              </CardDescription>
            </CardHeader>
          </Card>
        </div>
      </section>

      {/* Interactive API Explorer */}
      <section id="api-explorer" className="mx-auto max-w-6xl px-4 sm:px-6">
        <div className="flex flex-col md:flex-row md:items-end justify-between mb-8 gap-4">
          <div>
            <div className="inline-flex items-center gap-1.5 text-xs font-mono text-emerald-400 mb-2">
              <Code2 className="h-4 w-4" />
              <span>LOCAL HTTP CONTRACT (/v0)</span>
            </div>
            <h2 className="text-2xl font-bold tracking-tight text-white sm:text-3xl">
              Try the Local JSON API Surface
            </h2>
            <p className="mt-1 text-sm text-slate-400">
              Sample envelopes from the built-in mock router (<code className="text-slate-300">docs/CONTRACT_V0.md</code>).
            </p>
          </div>

          <div className="flex flex-wrap gap-2">
            {[
              "/v0/device",
              "/v0/status",
              "/v0/clients",
              "/v0/capabilities",
              "/v0/security/dmz"
            ].map((endpoint) => (
              <button
                key={endpoint}
                type="button"
                onClick={() => setSelectedEndpoint(endpoint)}
                className={`px-3 py-1.5 rounded-lg text-xs font-mono transition-colors cursor-pointer ${
                  selectedEndpoint === endpoint
                    ? "bg-emerald-500/20 text-emerald-300 border border-emerald-500/40"
                    : "bg-slate-900 text-slate-400 border border-slate-800 hover:text-slate-200"
                }`}
              >
                {endpoint}
              </button>
            ))}
          </div>
        </div>

        <div className="rounded-xl border border-slate-800 bg-slate-950 overflow-hidden shadow-2xl">
          <div className="flex items-center justify-between border-b border-slate-800 px-4 py-3 bg-slate-900/60">
            <div className="flex items-center gap-3">
              <span className="rounded bg-emerald-500/20 px-2 py-0.5 text-xs font-mono font-semibold text-emerald-400">
                GET
              </span>
              <span className="text-xs font-mono text-slate-200">
                http://127.0.0.1:8484{selectedEndpoint}
              </span>
            </div>
            <button
              type="button"
              onClick={() => copyToClipboard(JSON.stringify(endpointData, null, 2), "api")}
              className="flex items-center gap-1.5 text-xs text-slate-400 hover:text-slate-200 font-mono transition-colors cursor-pointer"
            >
              {copiedKey === "api" ? <Check className="h-3.5 w-3.5 text-emerald-400" /> : <Copy className="h-3.5 w-3.5" />}
              <span>{copiedKey === "api" ? "Copied" : "Copy JSON"}</span>
            </button>
          </div>
          <div className="p-4 overflow-x-auto max-h-96">
            <pre className="font-mono text-xs text-slate-300 leading-relaxed">
              {JSON.stringify(endpointData, null, 2)}
            </pre>
          </div>
        </div>
      </section>

      {/* The Router Check Scene + Supported Routers */}
      <section className="mx-auto max-w-6xl px-4 sm:px-6">
        <div className="rounded-2xl border border-slate-800/80 bg-gradient-to-b from-slate-900/60 to-slate-950 p-8 sm:p-12 shadow-xl">
          <div className="max-w-3xl">
            <div className="inline-flex items-center gap-2 rounded-md bg-emerald-500/10 px-2.5 py-1 text-xs font-medium text-emerald-400 mb-4 border border-emerald-500/20">
              <ShieldCheck className="h-3.5 w-3.5" />
              Why Honest Evidence Matters
            </div>
            <h2 className="text-2xl font-bold tracking-tight text-white sm:text-3xl">
              From Clunky Web Panels to Answers You Can Actually Trust
            </h2>
            <p className="mt-3 text-sm text-slate-300 leading-relaxed">
              Ask your assistant{" "}
              <span className="text-emerald-400 font-mono font-medium">&quot;Is my Wi-Fi exposed?&quot;</span>{" "}
              via <code className="text-slate-200">gvt mcp</code> or <code className="text-slate-200">gvt ask</code>:
            </p>

            <div className="mt-6 space-y-3 font-mono text-xs">
              <div className="flex items-center gap-3 rounded-lg border border-slate-800 bg-slate-950/80 p-3 text-slate-300">
                <CheckCircle2 className="h-4 w-4 text-emerald-400 shrink-0" />
                <span>1. Checks <strong className="text-white">inspect_router</strong> &amp; <strong className="text-white">list_clients</strong> to see verified device identity, WAN status, and DHCP leases.</span>
              </div>
              <div className="flex items-center gap-3 rounded-lg border border-slate-800 bg-slate-950/80 p-3 text-slate-300">
                <CheckCircle2 className="h-4 w-4 text-emerald-400 shrink-0" />
                <span>2. Runs <strong className="text-white">check_security_surface</strong> across wireless, WPS, DMZ, UPnP, remote management, and forwarding.</span>
              </div>
              <div className="flex items-center gap-3 rounded-lg border border-slate-800 bg-slate-950/80 p-3 text-slate-300">
                <CheckCircle2 className="h-4 w-4 text-emerald-400 shrink-0" />
                <span>3. Clearly separates <strong className="text-white">verified facts</strong> from <strong className="text-amber-300">unverified settings</strong> — zero silent assumptions, zero risk of changing your router.</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Bottom CTA */}
      <section className="mx-auto max-w-4xl px-4 text-center">
        <h3 className="text-xl font-bold text-white mb-3">Ready to inspect your router?</h3>
        <p className="text-sm text-slate-400 mb-6">
          Explore the built-in sample router in the dashboard right now, or run <code className="text-slate-300">gvt detect</code> on your home network.
        </p>
        <div className="inline-flex flex-wrap items-center justify-center gap-3">
          <Button size="sm" onClick={onOpenDashboard} className="bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-semibold">
            Open Dashboard
          </Button>
          <a
            href="https://github.com/Quiarom/gavetero/issues/new?template=router_capture.yml"
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-2 rounded-md border border-slate-700 bg-slate-900 px-4 py-2 text-xs font-medium text-slate-200 hover:bg-slate-800 transition-colors"
          >
            Request / Add Your Router Model
          </a>
        </div>
      </section>
    </div>
  );
}
