import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  Eye,
  EyeOff,
  KeyRound,
  Lock,
  Monitor,
  Moon,
  ShieldAlert,
  ShieldCheck,
  Sun,
} from "lucide-react";
import { Navigate, useLocation } from "react-router";
import { Button } from "@/components/ui/Button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/Card";
import { ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useAuth, type TotpEnrollment } from "@/contexts/auth";
import { useTheme } from "@/contexts/theme";

// Checagem só de formato: a existência da conta continua a cargo do servidor.
const EMAIL_FORMAT = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;
const emailInvalido = (value: string) => !EMAIL_FORMAT.test(value.trim());

export default function LoginPage() {
  const {
    status,
    configError,
    lockReason,
    mfaFactorId,
    retryConfig,
    signInWithPassword,
    requestPasswordReset,
    enrollTotp,
    verifyTotp,
    lockSession,
  } = useAuth();
  const { theme, cycleTheme } = useTheme();
  const location = useLocation();

  const [mode, setMode] = useState<"login" | "forgot">("login");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [totpCode, setTotpCode] = useState("");
  const [enrollment, setEnrollment] = useState<TotpEnrollment | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [infoMsg, setInfoMsg] = useState<string | null>(null);
  const [emailError, setEmailError] = useState<string | null>(null);
  const emailRef = useRef<HTMLInputElement>(null);
  const forgotEmailRef = useRef<HTMLInputElement>(null);

  const stateObj = location.state as { from?: string } | null;
  const redirectTo = stateObj?.from && stateObj.from !== "/login" ? stateObj.from : "/";

  useEffect(() => {
    if (status !== "mfa_enroll" || enrollment) return;
    let active = true;
    enrollTotp()
      .then((res) => {
        if (active) {
          setErrorMsg(null);
          setEnrollment(res);
        }
      })
      .catch((err: unknown) => {
        if (active) {
          setErrorMsg(err instanceof Error ? err.message : "Erro ao iniciar MFA.");
        }
      });
    return () => {
      active = false;
    };
  }, [enrollTotp, enrollment, status]);

  if (status === "authenticated") {
    return <Navigate to={redirectTo} replace />;
  }

  const handleLogin = async (e: FormEvent) => {
    e.preventDefault();
    if (submitting) return;
    if (!email.trim() || !password) {
      setErrorMsg("Informe e-mail e senha.");
      return;
    }
    if (emailInvalido(email)) {
      setEmailError("Informe um e-mail válido, como nome@dominio.com.");
      emailRef.current?.focus();
      return;
    }
    setSubmitting(true);
    setErrorMsg(null);
    setInfoMsg(null);
    try {
      await signInWithPassword(email.trim(), password);
      setPassword("");
    } catch (err: unknown) {
      setErrorMsg(err instanceof Error ? err.message : "E-mail ou senha inválidos.");
    } finally {
      setSubmitting(false);
    }
  };

  const handleForgot = async (e: FormEvent) => {
    e.preventDefault();
    if (submitting) return;
    if (!email.trim()) {
      setErrorMsg("Informe seu e-mail.");
      return;
    }
    if (emailInvalido(email)) {
      setEmailError("Informe um e-mail válido, como nome@dominio.com.");
      forgotEmailRef.current?.focus();
      return;
    }
    setSubmitting(true);
    setErrorMsg(null);
    try {
      await requestPasswordReset(email.trim());
      setInfoMsg("Se o e-mail estiver cadastrado, enviaremos um link de recuperação.");
    } catch (err: unknown) {
      setErrorMsg(err instanceof Error ? err.message : "Não foi possível enviar o pedido.");
    } finally {
      setSubmitting(false);
    }
  };

  const handleCopiarChave = async () => {
    if (!enrollment) return;
    try {
      await navigator.clipboard.writeText(enrollment.secret);
      setInfoMsg("Chave copiada.");
    } catch {
      setInfoMsg("Não foi possível copiar automaticamente. Selecione a chave manual e copie.");
    }
  };

  const handleVerifyMfa = async (e: FormEvent) => {
    e.preventDefault();
    if (submitting) return;
    const factorId = mfaFactorId ?? enrollment?.factorId;
    if (!factorId || !/^\d{6}$/.test(totpCode.trim())) {
      setErrorMsg("Digite o código de 6 dígitos do aplicativo autenticador.");
      return;
    }
    setSubmitting(true);
    setErrorMsg(null);
    try {
      await verifyTotp(factorId, totpCode.trim());
      setTotpCode("");
      setEnrollment(null);
    } catch (err: unknown) {
      setErrorMsg(err instanceof Error ? err.message : "Código inválido.");
    } finally {
      setSubmitting(false);
    }
  };

  // Sem o cartão (carregando ou erro de configuração), a marca é o h1 da página.
  const Marca = status === "booting" || status === "config_error" ? "h1" : "span";

  return (
    <main
      id="conteudo-principal"
      className="min-h-screen bg-bg text-fg flex items-center justify-center p-4"
    >
      <a
        href="#conteudo-principal"
        className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:rounded-md focus:bg-accent focus:px-3 focus:py-2 focus:text-sm focus:font-medium focus:text-accent-fg"
      >
        Pular para o conteúdo
      </a>
      <div className="w-full max-w-md space-y-4">
        <div className="relative flex items-center justify-center gap-2.5">
          <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-hero text-hero-fg font-mono text-sm font-bold">
            HI
          </div>
          <Marca className="text-xl font-semibold tracking-tight">hub_invest</Marca>
          <Button
            variant="ghost"
            size="icon"
            className="absolute right-0"
            onClick={cycleTheme}
            aria-label={
              theme === "dark"
                ? "Tema escuro (alternar)"
                : theme === "light"
                  ? "Tema claro (alternar)"
                  : "Tema do sistema (alternar)"
            }
            title="Alternar tema"
          >
            {theme === "dark" ? (
              <Moon className="h-4 w-4" aria-hidden="true" />
            ) : theme === "light" ? (
              <Sun className="h-4 w-4" aria-hidden="true" />
            ) : (
              <Monitor className="h-4 w-4" aria-hidden="true" />
            )}
          </Button>
        </div>

        {status === "booting" && <LoadingSkeleton lines={4} label="Inicializando autenticação" />}

        {status === "config_error" && (
          <ErrorState
            title="Autenticação indisponível"
            message={
              configError ??
              "Verifique se o servidor local está rodando e se a configuração do Supabase foi informada."
            }
            onRetry={retryConfig}
          />
        )}

        {(status === "unauthenticated" || status === "mfa_verify" || status === "mfa_enroll") && (
          <Card>
            <CardHeader>
              <CardTitle as="h1" className="flex items-center gap-2 text-lg">
                {status === "unauthenticated" && mode === "login" && (
                  <>
                    <Lock className="h-4 w-4 text-accent" aria-hidden="true" />
                    Entrar na conta
                  </>
                )}
                {status === "unauthenticated" && mode === "forgot" && (
                  <>
                    <KeyRound className="h-4 w-4 text-accent" aria-hidden="true" />
                    Recuperar senha
                  </>
                )}
                {(status === "mfa_verify" || status === "mfa_enroll") && (
                  <>
                    <ShieldCheck className="h-4 w-4 text-accent" aria-hidden="true" />
                    Verificação em duas etapas (MFA)
                  </>
                )}
              </CardTitle>
              <CardDescription>
                {status === "unauthenticated" &&
                  mode === "login" &&
                  "Acesso restrito. Sua sessão permanece apenas em memória."}
                {status === "unauthenticated" &&
                  mode === "forgot" &&
                  "Informe seu e-mail para receber o link de redefinição."}
                {status === "mfa_verify" &&
                  "Digite o código de 6 dígitos gerado pelo seu aplicativo autenticador."}
                {status === "mfa_enroll" &&
                  "Configure o autenticador TOTP obrigatório para proteger seus dados."}
              </CardDescription>
            </CardHeader>

            <CardContent className="space-y-4">
              {lockReason === "inactivity" && (
                <div
                  role="status"
                  className="rounded-lg border border-warning/40 bg-surface-elevated px-3 py-2 text-xs text-fg"
                >
                  Sessão bloqueada por inatividade. Entre novamente para continuar.
                </div>
              )}
              {lockReason === "unauthorized" && (
                <div
                  role="status"
                  className="rounded-lg border border-warning/40 bg-surface-elevated px-3 py-2 text-xs text-fg"
                >
                  Sua sessão expirou. Faça login novamente.
                </div>
              )}

              {errorMsg && (
                <div
                  role="alert"
                  className="rounded-lg border border-destructive/40 bg-surface-elevated px-3 py-2 text-sm text-destructive"
                >
                  {errorMsg}
                </div>
              )}

              {infoMsg && (
                <div
                  role="status"
                  className="rounded-lg border border-accent/40 bg-surface-elevated px-3 py-2 text-sm text-fg"
                >
                  {infoMsg}
                </div>
              )}

              {status === "unauthenticated" && mode === "login" && (
                <form onSubmit={handleLogin} className="space-y-4" noValidate>
                  <div className="space-y-1.5">
                    <label htmlFor="login-email" className="block text-sm font-medium">
                      E-mail
                    </label>
                    <input
                      id="login-email"
                      ref={emailRef}
                      type="email"
                      inputMode="email"
                      autoComplete="email"
                      required
                      aria-invalid={emailError ? true : undefined}
                      value={email}
                      onChange={(e) => {
                        setEmail(e.target.value);
                        setEmailError(null);
                      }}
                      className="w-full rounded-lg border border-border-control bg-bg px-3 py-2.5 text-sm text-fg aria-[invalid=true]:border-destructive"
                    />
                    {emailError && (
                      <p id="login-email-erro" className="text-xs text-destructive">
                        {emailError}
                      </p>
                    )}
                  </div>

                  <div className="space-y-1.5">
                    <label htmlFor="login-password" className="block text-sm font-medium">
                      Senha
                    </label>
                    <div className="relative">
                      <input
                        id="login-password"
                        type={showPassword ? "text" : "password"}
                        autoComplete="current-password"
                        required
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        className="w-full rounded-lg border border-border-control bg-bg px-3 py-2.5 pr-11 text-sm text-fg"
                      />
                      <button
                        type="button"
                        onClick={() => setShowPassword((prev) => !prev)}
                        aria-label={showPassword ? "Ocultar senha" : "Mostrar senha"}
                        className="absolute right-1.5 top-1/2 inline-flex min-h-11 min-w-11 -translate-y-1/2 items-center justify-center rounded-md text-muted hover:text-fg cursor-pointer sm:min-h-9 sm:min-w-9"
                      >
                        {showPassword ? (
                          <EyeOff className="h-4 w-4" aria-hidden="true" />
                        ) : (
                          <Eye className="h-4 w-4" aria-hidden="true" />
                        )}
                      </button>
                    </div>
                  </div>

                  <Button type="submit" className="w-full" disabled={submitting}>
                    {submitting ? "Entrando…" : "Entrar"}
                  </Button>

                  <p className="text-center text-xs text-muted">
                    Acesso restrito: não há cadastro público. As contas são criadas pelo
                    administrador.
                  </p>

                  <div className="text-center">
                    <button
                      type="button"
                      onClick={() => {
                        setMode("forgot");
                        setErrorMsg(null);
                        setInfoMsg(null);
                      }}
                      className="text-xs text-muted underline-offset-4 hover:underline hover:text-fg cursor-pointer"
                    >
                      Esqueci minha senha
                    </button>
                  </div>
                </form>
              )}

              {status === "unauthenticated" && mode === "forgot" && (
                <form onSubmit={handleForgot} className="space-y-4" noValidate>
                  <div className="space-y-1.5">
                    <label htmlFor="forgot-email" className="block text-sm font-medium">
                      E-mail
                    </label>
                    <input
                      id="forgot-email"
                      ref={forgotEmailRef}
                      type="email"
                      inputMode="email"
                      autoComplete="email"
                      required
                      aria-invalid={emailError ? true : undefined}
                      value={email}
                      onChange={(e) => {
                        setEmail(e.target.value);
                        setEmailError(null);
                      }}
                      className="w-full rounded-lg border border-border-control bg-bg px-3 py-2.5 text-sm text-fg aria-[invalid=true]:border-destructive"
                    />
                    {emailError && (
                      <p id="forgot-email-erro" className="text-xs text-destructive">
                        {emailError}
                      </p>
                    )}
                  </div>

                  <Button type="submit" className="w-full" disabled={submitting}>
                    {submitting ? "Enviando…" : "Enviar link de recuperação"}
                  </Button>

                  <div className="text-center">
                    <button
                      type="button"
                      onClick={() => {
                        setMode("login");
                        setErrorMsg(null);
                        setInfoMsg(null);
                      }}
                      className="text-xs text-muted underline-offset-4 hover:underline hover:text-fg cursor-pointer"
                    >
                      Voltar para o login
                    </button>
                  </div>
                </form>
              )}

              {(status === "mfa_verify" || status === "mfa_enroll") && (
                <form onSubmit={handleVerifyMfa} className="space-y-4" noValidate>
                  {status === "mfa_enroll" && enrollment && (
                    <div className="space-y-3">
                      <div className="flex justify-center rounded-xl border border-border bg-white p-3">
                        <img
                          src={enrollment.qrCode}
                          alt="QR Code para configurar autenticador TOTP"
                          className="h-40 w-40"
                        />
                      </div>
                      <div className="rounded-lg border border-border bg-surface-elevated p-3 text-xs space-y-1">
                        <p className="font-medium text-fg">Chave manual (TOTP):</p>
                        <code className="block break-all font-mono text-fg">
                          {enrollment.secret}
                        </code>
                        <Button variant="secondary" size="sm" onClick={handleCopiarChave}>
                          Copiar chave
                        </Button>
                      </div>
                      <div
                        role="note"
                        className="flex items-start gap-2 rounded-lg border border-warning/50 bg-surface-elevated p-3 text-xs text-fg"
                      >
                        <ShieldAlert
                          className="h-4 w-4 shrink-0 text-warning mt-0.5"
                          aria-hidden="true"
                        />
                        <span>
                          Guarde a chave manual em um local seguro. Esta tela não gera códigos de
                          recuperação. Sem o autenticador e sem a chave, o acesso só volta com um
                          administrador.
                        </span>
                      </div>
                    </div>
                  )}

                  <div className="space-y-1.5">
                    <label htmlFor="mfa-code" className="block text-sm font-medium">
                      Código do autenticador (6 dígitos)
                    </label>
                    <input
                      id="mfa-code"
                      type="text"
                      inputMode="numeric"
                      autoComplete="one-time-code"
                      maxLength={6}
                      placeholder="000000"
                      value={totpCode}
                      onChange={(e) => setTotpCode(e.target.value.replace(/\D/g, ""))}
                      className="w-full rounded-lg border border-border-control bg-bg px-3 py-2.5 text-center font-mono text-lg tracking-widest text-fg"
                    />
                  </div>

                  <div className="flex gap-2">
                    <Button
                      type="button"
                      variant="secondary"
                      className="flex-1"
                      onClick={() => {
                        setEnrollment(null);
                        setTotpCode("");
                        void lockSession("manual");
                      }}
                    >
                      Cancelar
                    </Button>
                    <Button type="submit" className="flex-1" disabled={submitting}>
                      {submitting ? "Verificando…" : "Confirmar"}
                    </Button>
                  </div>
                </form>
              )}
            </CardContent>
          </Card>
        )}
      </div>
    </main>
  );
}

