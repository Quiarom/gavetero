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

const LANDING_COPY = {
  en: {
    badge: "Open-source • Single Go binary • Read-only",
    heroLine1: "Talk to your home router —",
    heroLine2: "safely, from CLI or AI",
    heroSubPrefix: "The missing CLI, local API, and ",
    heroSubStrong: "built-in MCP server",
    heroSubSuffix:
      " for home routers — modern TP-Link models and older ISP gateways alike. See who is connected, check active port mappings via universal UPnP IGD without a password, and never flash firmware.",
    ctaDashboard: "Open Live Dashboard",
    ctaAssistant: "Try AI Assistant",
    ctaApi: "Explore /v0 API",
    copy: "Copy",
    copied: "Copied",
    copyJson: "Copy JSON",
    quickstart: {
      install: {
        label: "Install (Linux / macOS)",
        command: "curl -sSf https://raw.githubusercontent.com/Quiarom/gavetero/main/install.sh | bash && gvt inspect",
        hint: "Single Go binary with built-in sample router — try it in 10 seconds with zero hardware or API keys."
      },
      upnp: {
        label: "Modern Routers (UPnP — No Password)",
        command: "gvt inspect --live --upnp --host 192.168.1.1",
        hint: "Universal read-only UPnP IGD: reads WAN status, uptime, identity, and active port mappings on modern routers without a password."
      },
      mcp: {
        label: "MCP (Claude / Cursor / Hermes)",
        command: "claude mcp add gavetero -- gvt mcp",
        hint: "Zero extra API keys. Strictly read-only tools annotated with readOnlyHint=true (add --live --upnp --host <ip> for real routers)."
      },
      connect: {
        label: "BYO AI (Ollama / OpenAI / GMI)",
        command: "gvt connect",
        hint: "Interactive CLI menu: pick local Ollama (no key), OpenAI, OpenRouter, GMI Cloud, or custom."
      }
    },
    pills: [
      "Universal UPnP IGD • TP-Link WR841N • Sercomm • gvt capture",
      "MCP • Ollama • OpenAI • OpenRouter • GMI",
      "100% Read-Only • Local-First • SBOM + SHA-256"
    ],
    rulesTitle: "Four Simple Rules Gavetero Never Breaks",
    rulesSub: "Built for homelabs and everyday home networks — backed by automated CI tests, not promises.",
    rules: [
      {
        title: "Looks, Never Touches",
        body: "Strictly read-only. Gavetero cannot change settings, reboot your router, or flash firmware — enforced by architecture tests in CI."
      },
      {
        title: 'Never Guesses "Safe"',
        body: "If a setting cannot be read, Gavetero reports unsupported_or_unverified or unavailable — never silently false."
      },
      {
        title: "Stays on Your Network",
        body: "Only binds to local loopback and private LAN gateways. Your router password never touches disk or model prompts, and device names are treated as untrusted data."
      },
      {
        title: "Bring Your Own AI",
        body: "Connect Claude Code, Cursor, Hermes, or OpenClaw via built-in gvt mcp with zero API keys — or pick local Ollama via gvt connect."
      }
    ],
    apiEyebrow: "LOCAL HTTP CONTRACT (/v0)",
    apiTitle: "Try the Local JSON API Surface",
    apiSub: "Sample envelopes from the built-in mock router (docs/CONTRACT_V0.md).",
    sceneBadge: "Why Honest Evidence Matters",
    sceneTitle: "From Clunky Web Panels to Answers You Can Actually Trust",
    sceneLead: 'Ask your assistant "Is my Wi-Fi exposed?" via gvt mcp or gvt ask:',
    sceneSteps: [
      "1. Checks inspect_router & list_clients to see verified device identity, WAN status, and DHCP leases.",
      "2. Runs check_security_surface across wireless, WPS, DMZ, UPnP, remote management, and forwarding.",
      "3. Clearly separates verified facts from unverified settings — zero silent assumptions, zero risk of changing your router."
    ],
    bottomTitle: "Ready to inspect your router?",
    bottomSub: "Explore the built-in sample router in the dashboard right now, run gvt detect, or create a sanitized capture with gvt capture.",
    bottomDashboard: "Open Dashboard",
    bottomRequest: "Add Your Router (gvt capture)"
  },
  es: {
    badge: "Open-source • Un solo binario Go • Solo lectura",
    heroLine1: "Habla con tu router de casa —",
    heroLine2: "seguro, desde CLI o tu IA",
    heroSubPrefix: "El CLI, API local y ",
    heroSubStrong: "servidor MCP nativo",
    heroSubSuffix:
      " que le faltaban a tu router — tanto modelos modernos (TP-Link Archer/Deco) como módems antiguos de operadora. Mira quién está conectado, revisa puertos abiertos vía UPnP IGD sin contraseña y sin flashear firmware.",
    ctaDashboard: "Abrir Dashboard",
    ctaAssistant: "Probar Asistente IA",
    ctaApi: "Explorar API /v0",
    copy: "Copiar",
    copied: "Copiado",
    copyJson: "Copiar JSON",
    quickstart: {
      install: {
        label: "Instalar (Linux / macOS)",
        command: "curl -sSf https://raw.githubusercontent.com/Quiarom/gavetero/main/install.sh | bash && gvt inspect",
        hint: "Un solo binario Go con router de ejemplo incluido — pruébalo en 10 segundos sin router ni API keys."
      },
      upnp: {
        label: "Routers modernos (UPnP — Sin clave)",
        command: "gvt inspect --live --upnp --host 192.168.1.1",
        hint: "UPnP IGD universal en solo lectura: lee estado WAN, uptime, identidad y puertos abiertos en routers modernos sin pedir contraseña."
      },
      mcp: {
        label: "MCP (Claude / Cursor / Hermes)",
        command: "claude mcp add gavetero -- gvt mcp",
        hint: "Cero API keys extra. Herramientas strictly read-only con readOnlyHint=true (usa --live --upnp --host <ip> en routers reales)."
      },
      connect: {
        label: "Tu propia IA (Ollama / OpenAI / GMI)",
        command: "gvt connect",
        hint: "Menú interactivo en terminal: elige Ollama local (sin clave), OpenAI, OpenRouter, GMI Cloud o endpoint propio."
      }
    },
    pills: [
      "UPnP IGD universal • TP-Link WR841N • Sercomm • gvt capture",
      "MCP • Ollama • OpenAI • OpenRouter • GMI",
      "100% Solo lectura • Local-First • SBOM + SHA-256"
    ],
    rulesTitle: "Cuatro reglas simples que Gavetero nunca rompe",
    rulesSub: "Hecho para homelabs y redes de casa — respaldado por tests automáticos en CI, no promesas.",
    rules: [
      {
        title: "Mira, nunca toca",
        body: "Estrictamente solo lectura. Gavetero no puede cambiar ajustes, reiniciar tu router ni tocar el firmware — garantizado por tests de arquitectura en CI."
      },
      {
        title: 'Nunca adivina "seguro"',
        body: "Si un ajuste no se puede leer, Gavetero responde unsupported_or_unverified o unavailable — jamás asume false en silencio."
      },
      {
        title: "Se queda en tu red local",
        body: "Solo escucha en loopback y puertas de enlace privadas (RFC1918). Tu contraseña nunca toca disco ni prompts, y los nombres de dispositivos se tratan como datos no confiables."
      },
      {
        title: "Trae tu propia IA",
        body: "Conecta Claude Code, Cursor, Hermes u OpenClaw con gvt mcp sin API keys extra — o configura Ollama local con gvt connect."
      }
    ],
    apiEyebrow: "CONTRATO HTTP LOCAL (/v0)",
    apiTitle: "Prueba la superficie JSON local",
    apiSub: "Sobres reales del router de ejemplo integrado (docs/CONTRACT_V0.md).",
    sceneBadge: "Por qué importa la evidencia honesta",
    sceneTitle: "De paneles web lentos a respuestas en las que puedes confiar",
    sceneLead: 'Pregúntale a tu asistente "¿Está expuesto mi Wi-Fi?" vía gvt mcp o gvt ask:',
    sceneSteps: [
      "1. Consulta inspect_router y list_clients para leer identidad verificada, estado WAN y concesiones DHCP.",
      "2. Ejecuta check_security_surface sobre Wi-Fi, WPS, DMZ, UPnP, gestión remota y port forwarding.",
      "3. Separa claramente hechos verificados de ajustes no verificados — cero suposiciones silenciosas y cero riesgo de modificar tu router."
    ],
    bottomTitle: "¿Listo para inspeccionar tu router?",
    bottomSub: "Explora el router de ejemplo en el dashboard ahora mismo, ejecuta gvt detect o genera una captura sanitizada con gvt capture.",
    bottomDashboard: "Abrir Dashboard",
    bottomRequest: "Añadir tu router (gvt capture)"
  }
};

export function LandingPage({ lang = "en", onOpenDashboard, onOpenAssistant }) {
  const [selectedEndpoint, setSelectedEndpoint] = useState("/v0/device");
  const [quickstartTab, setQuickstartTab] = useState("install");
  const [copiedKey, setCopiedKey] = useState("");

  const copy = LANDING_COPY[lang] || LANDING_COPY.en;
  const endpointData = mockObservations[selectedEndpoint];
  const activeQuickstart = copy.quickstart[quickstartTab] || copy.quickstart.install;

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
            <span>{copy.badge}</span>
          </div>

          <h1 className="text-4xl font-extrabold tracking-tight text-white sm:text-6xl font-sans">
            {copy.heroLine1} <br className="hidden sm:block" />
            <span className="bg-gradient-to-r from-emerald-400 via-teal-300 to-cyan-400 bg-clip-text text-transparent">
              {copy.heroLine2}
            </span>
          </h1>

          <p className="mt-6 text-lg text-slate-300 max-w-3xl mx-auto leading-relaxed">
            {copy.heroSubPrefix}
            <strong className="text-emerald-400 font-semibold">{copy.heroSubStrong}</strong>
            {copy.heroSubSuffix}
          </p>

          <div className="mt-10 flex flex-wrap items-center justify-center gap-4">
            <Button
              size="lg"
              onClick={onOpenDashboard}
              className="gap-2 bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-semibold shadow-lg shadow-emerald-950/40"
            >
              {copy.ctaDashboard}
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
                {copy.ctaAssistant}
              </Button>
            )}
            <a
              href="#api-explorer"
              className="inline-flex items-center gap-2 rounded-lg border border-slate-800 bg-slate-950 px-5 py-2.5 text-sm font-medium text-slate-300 hover:bg-slate-900 transition-colors"
            >
              <Code2 className="h-4 w-4 text-cyan-400" />
              {copy.ctaApi}
            </a>
          </div>

          {/* Interactive CLI / MCP / UPnP Quickstart Box */}
          <div className="mt-12 mx-auto max-w-3xl text-left rounded-xl border border-slate-800 bg-slate-950 overflow-hidden shadow-2xl">
            <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-800 px-3 py-2 bg-slate-900/70">
              <div className="flex flex-wrap gap-1.5">
                {Object.entries(copy.quickstart).map(([key, tab]) => (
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
                <span>{copiedKey === "quickstart" ? copy.copied : copy.copy}</span>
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
              {copy.pills[0]}
            </div>
            <div className="flex items-center gap-1.5 px-3 py-1 rounded-md border border-slate-800 bg-slate-900/60 font-mono">
              <Cpu className="h-3 w-3 text-cyan-400" />
              {copy.pills[1]}
            </div>
            <div className="flex items-center gap-1.5 px-3 py-1 rounded-md border border-slate-800 bg-slate-900/60 font-mono">
              <Lock className="h-3 w-3 text-amber-400" />
              {copy.pills[2]}
            </div>
          </div>
        </div>
      </section>

      {/* Plain-Language Safety Guarantees */}
      <section className="mx-auto max-w-6xl px-4 sm:px-6">
        <div className="text-center mb-12">
          <h2 className="text-2xl font-bold tracking-tight text-white sm:text-3xl">
            {copy.rulesTitle}
          </h2>
          <p className="mt-2 text-sm text-slate-400 max-w-xl mx-auto">
            {copy.rulesSub}
          </p>
        </div>

        <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-4">
          <Card className="border-slate-800 bg-slate-900/40">
            <CardHeader>
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-emerald-500/10 text-emerald-400 mb-2">
                <Eye className="h-5 w-5" />
              </div>
              <CardTitle>{copy.rules[0].title}</CardTitle>
              <CardDescription>{copy.rules[0].body}</CardDescription>
            </CardHeader>
          </Card>

          <Card className="border-slate-800 bg-slate-900/40">
            <CardHeader>
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-amber-500/10 text-amber-400 mb-2">
                <ShieldCheck className="h-5 w-5" />
              </div>
              <CardTitle>{copy.rules[1].title}</CardTitle>
              <CardDescription>{copy.rules[1].body}</CardDescription>
            </CardHeader>
          </Card>

          <Card className="border-slate-800 bg-slate-900/40">
            <CardHeader>
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-cyan-500/10 text-cyan-400 mb-2">
                <Lock className="h-5 w-5" />
              </div>
              <CardTitle>{copy.rules[2].title}</CardTitle>
              <CardDescription>{copy.rules[2].body}</CardDescription>
            </CardHeader>
          </Card>

          <Card className="border-slate-800 bg-slate-900/40">
            <CardHeader>
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-purple-500/10 text-purple-400 mb-2">
                <Cpu className="h-5 w-5" />
              </div>
              <CardTitle>{copy.rules[3].title}</CardTitle>
              <CardDescription>{copy.rules[3].body}</CardDescription>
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
              <span>{copy.apiEyebrow}</span>
            </div>
            <h2 className="text-2xl font-bold tracking-tight text-white sm:text-3xl">
              {copy.apiTitle}
            </h2>
            <p className="mt-1 text-sm text-slate-400">{copy.apiSub}</p>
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
              <span>{copiedKey === "api" ? copy.copied : copy.copyJson}</span>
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
              {copy.sceneBadge}
            </div>
            <h2 className="text-2xl font-bold tracking-tight text-white sm:text-3xl">
              {copy.sceneTitle}
            </h2>
            <p className="mt-3 text-sm text-slate-300 leading-relaxed">
              {copy.sceneLead}
            </p>

            <div className="mt-6 space-y-3 font-mono text-xs">
              {copy.sceneSteps.map((step) => (
                <div
                  key={step}
                  className="flex items-center gap-3 rounded-lg border border-slate-800 bg-slate-950/80 p-3 text-slate-300"
                >
                  <CheckCircle2 className="h-4 w-4 text-emerald-400 shrink-0" />
                  <span>{step}</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>

      {/* Bottom CTA */}
      <section className="mx-auto max-w-4xl px-4 text-center">
        <h3 className="text-xl font-bold text-white mb-3">{copy.bottomTitle}</h3>
        <p className="text-sm text-slate-400 mb-6">{copy.bottomSub}</p>
        <div className="inline-flex flex-wrap items-center justify-center gap-3">
          <Button size="sm" onClick={onOpenDashboard} className="bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-semibold">
            {copy.bottomDashboard}
          </Button>
          <a
            href="https://github.com/Quiarom/gavetero/issues/new?template=router_capture.yml"
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-2 rounded-md border border-slate-700 bg-slate-900 px-4 py-2 text-xs font-medium text-slate-200 hover:bg-slate-800 transition-colors"
          >
            {copy.bottomRequest}
          </a>
        </div>
      </section>
    </div>
  );
}
