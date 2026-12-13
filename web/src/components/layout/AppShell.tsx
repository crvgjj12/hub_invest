import { useQuery } from "@tanstack/react-query";
import {
  ArrowLeftRight,
  CalendarDays,
  CreditCard,
  Eye,
  EyeOff,
  History,
  FileText,
  LayoutDashboard,
  ListChecks,
  Lock,
  Monitor,
  Moon,
  PiggyBank,
  Repeat,
  ReceiptText,
  Sun,
  Target,
  Upload,
  Wallet,
} from "lucide-react";
import { useEffect } from "react";
import { NavLink, Outlet, useLocation, useNavigate } from "react-router";
import { apiClient } from "@/api/client";
import { Button } from "@/components/ui/Button";
import { useAuth } from "@/contexts/auth";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { useTheme } from "@/contexts/theme";
import { cn } from "@/lib/cn";

const NAV_ITEMS = [
  { to: "/", label: "Resumo", mobileLabel: "Resumo", icon: LayoutDashboard, end: true },
  { to: "/transacoes", label: "Transações", mobileLabel: "Gastos", icon: ArrowLeftRight, end: false },
  { to: "/recorrencias", label: "Recorrências", mobileLabel: "Fixos", icon: Repeat, end: false },
  { to: "/assinaturas", label: "Assinaturas", mobileLabel: "Assin.", icon: ReceiptText, end: false },
  { to: "/cartoes", label: "Cartões", mobileLabel: "Cartões", icon: CreditCard, end: false },
  { to: "/metas", label: "Metas", mobileLabel: "Metas", icon: Target, end: false },
  { to: "/vencimentos", label: "Vencimentos", mobileLabel: "Vencim.", icon: CalendarDays, end: false },
  { to: "/historico", label: "Histórico", mobileLabel: "Histórico", icon: History, end: false },
  { to: "/contas", label: "Contas", mobileLabel: "Contas", icon: Wallet, end: false },
  { to: "/orcamento", label: "Orçamento", mobileLabel: "Orçam.", icon: PiggyBank, end: false },
  { to: "/importar", label: "Importar", mobileLabel: "Importar", icon: Upload, end: false },
  { to: "/regras", label: "Regras", mobileLabel: "Regras", icon: ListChecks, end: false },
  { to: "/imposto-de-renda", label: "Imposto de Renda", mobileLabel: "IR", icon: FileText, end: false },
] as const;

// Igual ao <title> de web/index.html.
const DEFAULT_TITLE = "hub_invest — Finanças Pessoais";

const AUTOLOCK_OPTIONS = [5, 10, 15, 30, 60] as const;

export function AppShell() {
  const { isDiscrete, toggleDiscrete } = useDiscreteMode();
  const { theme, cycleTheme } = useTheme();
  const { autoLockMinutes, setAutoLockMinutes, lockSession } = useAuth();
  const navigate = useNavigate();
  const { pathname } = useLocation();

  // WCAG 2.4.2: só o nome da tela, nunca dado do usuário.
  useEffect(() => {
    const item = NAV_ITEMS.find(
      ({ to, end }) => pathname === to || (!end && pathname.startsWith(`${to}/`)),
    );
    const titulo = pathname === "/privacidade" ? "Privacidade" : item?.label;
    document.title = `${titulo ?? "Página não encontrada"} — hub_invest`;
    return () => {
      document.title = DEFAULT_TITLE;
    };
  }, [pathname]);

  const healthQuery = useQuery({
    queryKey: ["health"],
    queryFn: async () => {
      const { data, error } = await apiClient.GET("/api/health");
      if (error || !data) throw new Error("API indisponível");
      return data;
    },
  });

  const ThemeIcon = theme === "dark" ? Moon : theme === "light" ? Sun : Monitor;
  const themeLabel =
    theme === "dark"
      ? "Tema escuro (alternar)"
      : theme === "light"
        ? "Tema claro (alternar)"
        : "Tema do sistema (alternar)";

  const handleLock = async () => {
    await lockSession("manual");
    navigate("/login", { replace: true });
  };

  return (
    <div className="min-h-screen bg-bg text-fg flex flex-col lg:flex-row">
      <a
        href="#conteudo-principal"
        className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:rounded-md focus:bg-accent focus:px-3 focus:py-2 focus:text-sm focus:font-medium focus:text-accent-fg"
      >
        Pular para o conteúdo
      </a>

      {/* Sidebar Desktop */}
      <aside className="hidden lg:flex lg:w-60 lg:flex-col lg:border-r lg:border-border lg:bg-surface lg:shrink-0">
        <div className="flex h-14 items-center gap-2.5 border-b border-border px-5">
          <div className="flex h-7 w-7 items-center justify-center rounded-md bg-hero text-hero-fg font-mono text-xs font-bold">
            HI
          </div>
          <span className="font-semibold tracking-tight text-fg">hub_invest</span>
        </div>

        <nav aria-label="Navegação principal" className="flex-1 space-y-1 p-3">
          {NAV_ITEMS.map(({ to, label, icon: Icon, end }) => (
            <NavLink
              key={to}
              to={to}
              end={end}
              className={({ isActive }) =>
                cn(
                  "flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                  isActive
                    ? "bg-accent-soft text-fg font-semibold"
                    : "text-muted hover:bg-surface-elevated/60 hover:text-fg",
                )
              }
            >
              <Icon className="h-4 w-4 shrink-0" aria-hidden="true" />
              <span>{label}</span>
            </NavLink>
          ))}
        </nav>

        <div className="border-t border-border p-4 text-xs text-muted space-y-2">
          <NavLink to="/privacidade" className="flex min-h-11 items-center underline hover:text-fg">
            Privacidade
          </NavLink>
          <div role="status" className="flex items-center gap-2">
            <span
              className={cn(
                "h-2 w-2 rounded-full shrink-0",
                healthQuery.isSuccess
                  ? "bg-accent"
                  : healthQuery.isError
                    ? "bg-destructive"
                    : "bg-warning",
              )}
              aria-hidden="true"
            />
            <span>
              {healthQuery.isPending && "Verificando API…"}
              {healthQuery.isSuccess && `API online (${healthQuery.data.version ?? "dev"})`}
              {healthQuery.isError && "API offline"}
            </span>
          </div>
        </div>
      </aside>

      {/* Área Principal */}
      <div className="flex flex-1 flex-col min-w-0">
        <header className="sticky top-0 z-30 flex h-14 items-center justify-between gap-2 border-b border-border bg-surface px-4 sm:px-6">
          <div className="flex items-center gap-2 lg:hidden">
            <div className="flex h-7 w-7 items-center justify-center rounded-md bg-hero text-hero-fg font-mono text-xs font-bold">
              HI
            </div>
            <span className="font-semibold tracking-tight text-sm">hub_invest</span>
          </div>

          <div className="hidden lg:block text-xs text-muted">
            Planejamento financeiro pessoal
          </div>

          <div className="flex items-center gap-1 sm:gap-2">
            <label className="hidden sm:inline-flex items-center gap-1.5 text-xs text-muted">
              <span>Bloqueio</span>
              <select
                aria-label="Tempo de bloqueio automático"
                value={autoLockMinutes}
                onChange={(e) => setAutoLockMinutes(Number(e.target.value))}
                className="rounded-md border border-border-control bg-bg px-2 py-1 text-xs text-fg"
              >
                {AUTOLOCK_OPTIONS.map((min) => (
                  <option key={min} value={min}>
                    {min} min
                  </option>
                ))}
              </select>
            </label>

            <Button
              variant="ghost"
              size="sm"
              onClick={toggleDiscrete}
              aria-pressed={isDiscrete}
              aria-label={isDiscrete ? "Mostrar valores" : "Ocultar valores (modo discreto)"}
              title={isDiscrete ? "Mostrar valores" : "Ocultar valores"}
            >
              {isDiscrete ? (
                <EyeOff className="h-4 w-4" aria-hidden="true" />
              ) : (
                <Eye className="h-4 w-4" aria-hidden="true" />
              )}
              <span className="hidden md:inline">
                {isDiscrete ? "Valores ocultos" : "Modo discreto"}
              </span>
            </Button>

            <Button
              variant="ghost"
              size="icon"
              onClick={cycleTheme}
              aria-label={themeLabel}
              title={themeLabel}
            >
              <ThemeIcon className="h-4 w-4" aria-hidden="true" />
            </Button>

            <Button
              variant="secondary"
              size="sm"
              onClick={() => void handleLock()}
              aria-label="Sair e bloquear"
              title="Sair / Bloquear"
            >
              <Lock className="h-4 w-4" aria-hidden="true" />
              <span className="hidden sm:inline">Sair / Bloquear</span>
            </Button>
          </div>
        </header>

        <main
          id="conteudo-principal"
          tabIndex={-1}
          className="flex-1 px-4 py-6 pb-24 sm:px-6 lg:pb-8 max-w-5xl w-full mx-auto"
        >
          <Outlet />
          {/* No celular a barra está cheia: o link fica no fim da página Contas. */}
          {pathname === "/contas" && (
            <NavLink
              to="/privacidade"
              className="mt-6 flex min-h-11 items-center text-sm underline lg:hidden"
            >
              Privacidade
            </NavLink>
          )}
        </main>
      </div>

      {/* Navegação Inferior Mobile (360px+) */}
      <nav
        aria-label="Navegação móvel"
        className="fixed bottom-0 inset-x-0 z-40 grid grid-cols-6 border-t border-border bg-surface lg:hidden"
      >
        {NAV_ITEMS.map(({ to, mobileLabel, icon: Icon, end }) => (
          <NavLink
            key={to}
            to={to}
            end={end}
            className={({ isActive }) =>
              cn(
                "flex min-h-14 flex-col items-center justify-center gap-1 px-1 py-1.5 text-[11px] font-medium transition-colors",
                isActive ? "text-accent" : "text-muted hover:text-fg",
              )
            }
          >
            <Icon className="h-4 w-4 shrink-0" aria-hidden="true" />
            <span className="truncate max-w-full">{mobileLabel}</span>
          </NavLink>
        ))}
      </nav>
    </div>
  );
}
