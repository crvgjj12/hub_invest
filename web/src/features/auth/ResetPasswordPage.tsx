import { useEffect, useState, type FormEvent } from "react";
import { Eye, EyeOff, KeyRound } from "lucide-react";
import { Link, useNavigate } from "react-router";
import { Button } from "@/components/ui/Button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/Card";
import { useAuth } from "@/contexts/auth";
import { useToast } from "@/contexts/toast";
import { extractAndStripRecoveryTokens, type RecoveryPayload } from "./authUtils";

export default function ResetPasswordPage() {
  const { status, applyRecoveryTokens, completePasswordRecovery } = useAuth();
  const { notify } = useToast();
  const navigate = useNavigate();

  const [recoveryPayload] = useState<RecoveryPayload>(() => extractAndStripRecoveryTokens());
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [ready, setReady] = useState(() => recoveryPayload === null);
  const [submitting, setSubmitting] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  useEffect(() => {
    if (!recoveryPayload || status === "booting" || status === "config_error") return;
    let active = true;
    applyRecoveryTokens(recoveryPayload)
      .then(() => {
        if (active) setReady(true);
      })
      .catch((err: unknown) => {
        if (active) {
          setErrorMsg(
            err instanceof Error ? err.message : "Link de recuperação inválido ou expirado.",
          );
          setReady(true);
        }
      });
    return () => {
      active = false;
    };
  }, [applyRecoveryTokens, recoveryPayload, status]);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (submitting) return;
    if (password.length < 8) {
      setErrorMsg("A nova senha deve ter pelo menos 8 caracteres.");
      return;
    }
    if (password !== confirm) {
      setErrorMsg("As senhas não conferem.");
      return;
    }
    setSubmitting(true);
    setErrorMsg(null);
    try {
      await completePasswordRecovery(password);
      setPassword("");
      setConfirm("");
      notify("Senha atualizada. Faça login novamente.");
      navigate("/login", { replace: true });
    } catch (err: unknown) {
      setErrorMsg(err instanceof Error ? err.message : "Não foi possível atualizar a senha.");
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <main
      id="conteudo-principal"
      className="min-h-screen bg-bg text-fg flex items-center justify-center p-4"
    >
      <div className="w-full max-w-md">
        <Card>
          <CardHeader>
            <CardTitle as="h1" className="flex items-center gap-2 text-lg">
              <KeyRound className="h-4 w-4 text-accent" aria-hidden="true" />
              Redefinir senha
            </CardTitle>
            <CardDescription>Escolha uma nova senha para sua conta.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            {errorMsg && (
              <div
                role="alert"
                className="rounded-lg border border-destructive/40 bg-surface-elevated px-3 py-2 text-sm text-destructive"
              >
                {errorMsg}
              </div>
            )}

            <form onSubmit={handleSubmit} className="space-y-4" noValidate>
              <div className="space-y-1.5">
                <label htmlFor="new-password" className="block text-sm font-medium">
                  Nova senha
                </label>
                <div className="relative">
                  <input
                    id="new-password"
                    type={showPassword ? "text" : "password"}
                    autoComplete="new-password"
                    required
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    className="w-full rounded-lg border border-border-control bg-bg px-3 py-2.5 pr-11 text-sm text-fg"
                  />
                  <button
                    type="button"
                    onClick={() => setShowPassword((prev) => !prev)}
                    aria-label={showPassword ? "Ocultar senha" : "Mostrar senha"}
                    className="absolute right-1.5 top-1/2 -translate-y-1/2 rounded-md p-2 text-muted hover:text-fg cursor-pointer"
                  >
                    {showPassword ? (
                      <EyeOff className="h-4 w-4" aria-hidden="true" />
                    ) : (
                      <Eye className="h-4 w-4" aria-hidden="true" />
                    )}
                  </button>
                </div>
              </div>

              <div className="space-y-1.5">
                <label htmlFor="confirm-password" className="block text-sm font-medium">
                  Confirmar nova senha
                </label>
                <input
                  id="confirm-password"
                  type={showPassword ? "text" : "password"}
                  autoComplete="new-password"
                  required
                  value={confirm}
                  onChange={(e) => setConfirm(e.target.value)}
                  className="w-full rounded-lg border border-border-control bg-bg px-3 py-2.5 text-sm text-fg"
                />
              </div>

              <Button type="submit" className="w-full" disabled={submitting || !ready}>
                {submitting ? "Salvando…" : "Atualizar senha"}
              </Button>
            </form>

            <div className="text-center">
              <Link
                to="/login"
                className="text-xs text-muted underline-offset-4 hover:underline hover:text-fg"
              >
                Voltar para o login
              </Link>
            </div>
          </CardContent>
        </Card>
      </div>
    </main>
  );
}
