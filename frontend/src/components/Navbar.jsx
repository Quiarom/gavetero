import React from "react";
import { Database, LogOut, Radio } from "lucide-react";

/**
 * Renderiza la navegación y el estado de la fuente de datos activa.
 *
 * @param {object} props Propiedades de navegación y conexión.
 * @returns {React.JSX.Element} Barra superior de la aplicación.
 */
const NAV_COPY = {
  en: {
    overview: "Overview",
    assistant: "Assistant",
    dashboard: "Dashboard",
    localRouter: "Local router",
    disconnect: "Disconnect",
    localService: "Local Service",
    mockFixtures: "Mock Fixtures",
    toggleSourceTitle: "Switch between built-in sample router fixtures and local router-core serve",
    githubTitle: "View repository on GitHub",
    langTitle: "Switch language between English and Spanish"
  },
  es: {
    overview: "Inicio",
    assistant: "Asistente",
    dashboard: "Dashboard",
    localRouter: "Router local",
    disconnect: "Desconectar",
    localService: "Servicio local",
    mockFixtures: "Mock Fixtures",
    toggleSourceTitle: "Alternar entre fixtures de prueba y router-core serve local",
    githubTitle: "Ver repositorio en GitHub",
    langTitle: "Cambiar idioma entre inglés y español"
  }
};

export function Navbar({
  isLive,
  setIsLive,
  isDesktop = false,
  connection = null,
  onDisconnect,
  wanStatus: _wanStatus = "unknown",
  activeTab = "assistant",
  setActiveTab,
  lang = "en",
  setLang
}) {
  const t = NAV_COPY[lang] || NAV_COPY.en;

  return (
    <header className="sticky top-0 z-50 border-b-2 border-neutral-800 bg-black">
      <div className="w-full flex flex-col md:flex-row items-center justify-between px-4 sm:px-6 lg:px-8 py-3 gap-3 relative">
        <div className="flex items-center self-start md:self-auto py-1">
          <button
            type="button"
            onClick={() => !isDesktop && setActiveTab("landing")}
            className="font-bold text-white tracking-tight font-mono text-base sm:text-lg hover:text-primary transition-colors cursor-pointer"
          >
            gavetero
          </button>
        </div>

        <nav className="flex items-center justify-center gap-6 sm:gap-10 font-mono text-base sm:text-lg md:absolute md:left-1/2 md:-translate-x-1/2">
          {!isDesktop && (
            <button
              onClick={() => setActiveTab("landing")}
              className={`font-black uppercase tracking-wider transition-colors cursor-pointer ${
                activeTab === "landing"
                  ? "text-primary"
                  : "text-neutral-400 hover:text-white"
              }`}
            >
              {t.overview}
            </button>
          )}
          <button
            onClick={() => setActiveTab("assistant")}
            className={`font-black uppercase tracking-wider transition-colors cursor-pointer ${
              activeTab === "assistant"
                ? "text-primary"
                : "text-neutral-400 hover:text-white"
            }`}
          >
            {t.assistant}
          </button>
          <button
            onClick={() => setActiveTab("telemetry")}
            className={`font-black uppercase tracking-wider transition-colors cursor-pointer ${
              activeTab === "telemetry"
                ? "text-primary"
                : "text-neutral-400 hover:text-white"
            }`}
          >
            {t.dashboard}
          </button>
        </nav>

        <div className="flex items-center gap-3">
          {setLang && (
            <button
              type="button"
              onClick={() => setLang(lang === "en" ? "es" : "en")}
              title={t.langTitle}
              className="flex items-center gap-1 px-2.5 py-1.5 border-2 border-neutral-800 bg-neutral-900 text-xs font-mono font-bold uppercase text-neutral-300 hover:border-neutral-600 hover:text-white transition-colors cursor-pointer"
            >
              <span className={lang === "en" ? "text-primary" : "text-neutral-500"}>EN</span>
              <span className="text-neutral-600">/</span>
              <span className={lang === "es" ? "text-primary" : "text-neutral-500"}>ES</span>
            </button>
          )}

          {isDesktop ? (
            <>
              <div className="flex items-center gap-2 border-2 border-emerald-500/40 bg-emerald-500/10 px-3 py-1.5 font-mono text-xs font-bold uppercase text-emerald-300">
                <Radio className="h-3.5 w-3.5 animate-pulse" />
                <span>{connection?.host || t.localRouter}</span>
              </div>
              <button
                type="button"
                onClick={onDisconnect}
                className="flex items-center gap-2 border-2 border-neutral-700 bg-neutral-900 px-3 py-1.5 font-mono text-xs font-bold uppercase text-neutral-300 hover:border-rose-500/50 hover:text-rose-300"
              >
                <LogOut className="h-3.5 w-3.5" />
                {t.disconnect}
              </button>
            </>
          ) : (
            <button
              onClick={() => setIsLive(!isLive)}
              className={`flex items-center gap-2 px-3 py-1.5 border-2 text-xs font-mono font-bold uppercase transition-colors cursor-pointer ${
                isLive
                  ? "border-primary bg-primary text-white"
                  : "border-neutral-700 bg-neutral-900 text-neutral-300 hover:border-neutral-500"
              }`}
              title={t.toggleSourceTitle}
            >
              {isLive ? (
                <>
                  <Radio className="h-3.5 w-3.5 text-white animate-pulse" />
                  <span>{t.localService}</span>
                </>
              ) : (
                <>
                  <Database className="h-3.5 w-3.5 text-primary" />
                  <span>{t.mockFixtures}</span>
                </>
              )}
            </button>
          )}

          {!isDesktop && (
            <a
              href="https://github.com/Quiarom/gavetero"
              target="_blank"
              rel="noreferrer"
              className="flex h-9 w-9 items-center justify-center border-2 border-neutral-800 bg-neutral-900 text-neutral-300 hover:bg-neutral-800 hover:text-white hover:border-neutral-600 transition-colors"
              title={t.githubTitle}
            >
              <svg className="h-4 w-4 fill-current" viewBox="0 0 24 24">
                <path d="M12 0C5.37 0 0 5.37 0 12c0 5.31 3.435 9.795 8.205 11.385.6.105.825-.255.825-.57 0-.285-.015-1.23-.015-2.235-3.015.555-3.795-.735-4.035-1.41-.135-.345-.72-1.41-1.23-1.695-.42-.225-1.02-.78-.015-.795.945-.015 1.62.87 1.845 1.23 1.08 1.815 2.805 1.305 3.495.99.105-.78.42-1.305.765-1.605-2.67-.3-5.46-1.335-5.46-5.925 0-1.305.465-2.385 1.23-3.225-.12-.3-.54-1.53.12-3.18 0 0 1.005-.315 3.3 1.23.96-.27 1.98-.405 3-.405s2.04.135 3 .405c2.295-1.56 3.3-1.23 3.3-1.23.66 1.65.24 2.88.12 3.18.765.84 1.23 1.905 1.23 3.225 0 4.605-2.805 5.625-5.475 5.925.435.375.81 1.095.81 2.22 0 1.605-.015 2.895-.015 3.3 0 .315.225.69.825.57A12.02 12.02 0 0024 12c0-6.63-5.37-12-12-12z" />
              </svg>
            </a>
          )}
        </div>
      </div>
    </header>
  );
}

export default Navbar;
