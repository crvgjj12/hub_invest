import { useMemo, useState, type FormEvent } from "react";
import { Info, Wallet } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { cn } from "@/lib/cn";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/Card";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { useToast } from "@/contexts/toast";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { Field } from "./Field";
import { ACCOUNT_KIND_LABELS } from "./labels";
import { formatBRL, parseBRL } from "@/lib/money";
import {
  ApiError,
  isCursorInvalido,
  isNotFound,
  useAccountsQuery,
  useCreateAccount,
  useDeleteAccount,
  useUpdateAccount,
  friendlyError,
  type Account,
  type AccountCreate,
  type AccountUpdate,
} from "./api";

type AccountKind = Account["kind"];

const ACCOUNT_KINDS = Object.keys(ACCOUNT_KIND_LABELS) as AccountKind[];

type FormState = { mode: "create" } | { mode: "edit"; account: Account };

export function AccountsSection() {
  const [includeArchived, setIncludeArchived] = useState(false);
  const [form, setForm] = useState<FormState | null>(null);
  const query = useAccountsQuery(includeArchived);
  const accounts = useMemo(() => query.data?.pages.flatMap((p) => p.items) ?? [], [query.data]);

  return (
    <Card>
      <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <CardTitle>Contas</CardTitle>
          <CardDescription>Saldo calculado pela API a partir das transações.</CardDescription>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <label className="flex items-center gap-2 text-sm">
            <input
              type="checkbox"
              checked={includeArchived}
              onChange={(e) => setIncludeArchived(e.target.checked)}
              className="h-4 w-4"
            />
            Mostrar arquivadas
          </label>
          <Button size="sm" onClick={() => setForm({ mode: "create" })}>
            Nova conta
          </Button>
        </div>
      </CardHeader>

      <CardContent className="space-y-4">
        {form && (
          <AccountForm
            key={form.mode === "edit" ? form.account.id : "new"}
            state={form}
            onDone={() => setForm(null)}
          />
        )}

        {query.isPending && <LoadingSkeleton lines={3} label="Carregando contas" />}

        {query.isError && (
          <ErrorState
            title={isCursorInvalido(query.error) ? "A lista expirou" : "Não foi possível carregar"}
            message={
              isCursorInvalido(query.error)
                ? "A paginação ficou desatualizada. Recarregue a lista."
                : friendlyError(query.error)
            }
            onRetry={() => query.refetch()}
          />
        )}

        {query.isSuccess && accounts.length === 0 && (
          <EmptyState
            icon={<Wallet className="h-5 w-5" aria-hidden="true" />}
            title="Nenhuma conta cadastrada"
            description="Cadastre uma conta para acompanhar o saldo."
          />
        )}

        {accounts.length > 0 && (
          <ul className="divide-y divide-border rounded-lg border border-border">
            {accounts.map((account) => (
              <AccountRow
                key={account.id}
                account={account}
                onEdit={() => setForm({ mode: "edit", account })}
              />
            ))}
          </ul>
        )}

        {query.hasNextPage && (
          <div className="flex justify-center">
            <Button
              variant="secondary"
              size="sm"
              onClick={() => query.fetchNextPage()}
              disabled={query.isFetchingNextPage}
            >
              {query.isFetchingNextPage ? "Carregando…" : "Carregar mais"}
            </Button>
          </div>
        )}
      </CardContent>
    </Card>
  );
}

function AccountRow({ account, onEdit }: { account: Account; onEdit: () => void }) {
  const deleteAccount = useDeleteAccount();
  const toast = useToast();
  const [confirming, setConfirming] = useState(false);

  async function handleDelete() {
    try {
      await deleteAccount.mutateAsync(account.id);
      toast.notify("Conta excluída.", "success");
    } catch (error) {
      toast.notify(
        isNotFound(error) ? "Esta conta já não está disponível." : friendlyError(error),
        "error",
      );
    } finally {
      setConfirming(false);
    }
  }

  return (
    <li className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
      <div className="min-w-0">
        <p className="font-medium">
          {account.name}
          {account.archived && (
            <span className="ml-2 rounded bg-surface-elevated px-2 py-0.5 text-xs text-muted">
              Arquivada
            </span>
          )}
        </p>
        <p className="text-sm text-muted">
          {ACCOUNT_KIND_LABELS[account.kind]}
          {account.institution ? ` · ${account.institution}` : ""}
        </p>
      </div>
      <div className="flex flex-wrap items-center gap-3 sm:justify-end">
        {account.balance !== undefined && (
          <MoneyValue cents={account.balance} className="text-lg font-semibold" />
        )}
        {confirming ? (
          <div className="flex items-center gap-2">
            <Button
              variant="destructive"
              size="sm"
              onClick={handleDelete}
              disabled={deleteAccount.isPending}
            >
              Confirmar exclusão
            </Button>
            <Button variant="ghost" size="sm" onClick={() => setConfirming(false)}>
              Cancelar
            </Button>
          </div>
        ) : (
          <div className="flex items-center gap-2">
            <Button variant="secondary" size="sm" onClick={onEdit}>
              Editar
            </Button>
            <Button variant="ghost" size="sm" onClick={() => setConfirming(true)}>
              Excluir
            </Button>
          </div>
        )}
      </div>
    </li>
  );
}

function AccountForm({ state, onDone }: { state: FormState; onDone: () => void }) {
  const editing = state.mode === "edit" ? state.account : null;
  const createAccount = useCreateAccount();
  const updateAccount = useUpdateAccount();
  const toast = useToast();

  const [name, setName] = useState(editing?.name ?? "");
  const [kind, setKind] = useState<AccountKind>(editing?.kind ?? "checking");
  const [institution, setInstitution] = useState(editing?.institution ?? "");
  const { isDiscrete } = useDiscreteMode();
  const saldoDoServidor =
    editing?.openingBalance !== undefined ? formatBRL(editing.openingBalance) : "";
  const [saldoDigitado, setSaldoDigitado] = useState<string | null>(null);
  /* Regra FINAL (2FA + Minucia, 30/11): NAO se compara valor nenhum.
     `doPreenchido` marca se o rascunho nasceu do valor pre-preenchido pelo
     servidor: e' ligado no PRIMEIRO onChange, quando ainda nao havia digitacao
     e o campo veio preenchido com o modo desligado. Ao LIGAR o modo com a
     edicao aberta, um rascunho `doPreenchido` e' descartado (o texto derivou
     do saldo, mesmo que editado parcialmente); rascunho nascido com o modo
     ligado fica. Nada e' descartado durante a digitacao. */
  const [doPreenchido, setDoPreenchido] = useState(false);
  const [avisoDescarte, setAvisoDescarte] = useState(false);
  const [modoAnterior, setModoAnterior] = useState(isDiscrete);
  /* Feito durante o render (padrao React de ajustar estado quando a prop muda),
     nao em effect: setState sincrono num effect dispara outra renderizacao. */
  if (modoAnterior !== isDiscrete) {
    setModoAnterior(isDiscrete);
    if (isDiscrete && editing && doPreenchido) {
      setSaldoDigitado(null);
      setDoPreenchido(false);
      setAvisoDescarte(true);
    }
    if (!isDiscrete) setAvisoDescarte(false);
  }
  /* Task #29 item 2: liga o id do erro ao campo, somando a dica/aviso do saldo.
     O Field gera o id do erro a partir do htmlFor: "<id-do-campo>-error". */
  function describedBy(
    campo: string,
    idDoCampo = `account-${campo}`,
    temDica = false,
  ): string | undefined {
    const ids: string[] = [];
    if (errors[campo]) ids.push(`${idDoCampo}-error`);
    if (temDica && (avisoDescarte || (isDiscrete && editing))) {
      ids.push("account-opening-hint");
    }
    return ids.length ? ids.join(" ") : undefined;
  }
  /* Leva o foco ao primeiro campo invalido, na ordem visual do formulario. */
  function focarPrimeiroInvalido(erros: Record<string, string>) {
    const ordem = ["name", "kind", "institution", "openingBalance"];
    const campo = ordem.find((c) => erros[c]);
    if (!campo) return;
    const id = `account-${campo === "openingBalance" ? "opening" : campo}`;
    // o input do saldo troca de no' com o modo discreto: procurar pelo id atual
    requestAnimationFrame(() => {
      const el = document.getElementById(id);
      if (el) (el as HTMLElement).focus();
    });
  }

  function aoDigitar(event: React.ChangeEvent<HTMLInputElement>) {
    // primeiro onChange: a partir daqui sabemos de onde o rascunho nasceu
    if (saldoDigitado === null && !isDiscrete && saldoDoServidor !== '') {
      setDoPreenchido(true);
    }
    setAvisoDescarte(false); // voltar a digitar tira o aviso e volta a dica
    setSaldoDigitado(event.target.value);
  }
  /* O que aparece no campo: o texto digitado manda; sem digitacao, o modo
     discreto nao deixa o valor do servidor ir ao DOM. */
  const openingBalance =
    isDiscrete && editing ? (saldoDigitado ?? "") : (saldoDigitado ?? saldoDoServidor);

  const [archived, setArchived] = useState(editing?.archived ?? false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const pending = createAccount.isPending || updateAccount.isPending;

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;

    const nextErrors: Record<string, string> = {};
    if (name.trim() === "") nextErrors.name = "Informe o nome da conta.";
    let openingCents: number | undefined;
    if (openingBalance.trim() !== "") {
      const parsed = parseBRL(openingBalance);
      if (parsed === null) nextErrors.openingBalance = "Use um valor como 1.234,56.";
      else openingCents = parsed;
    }
    setErrors(nextErrors);
    setFormError(null);
    if (Object.keys(nextErrors).length > 0) {
      focarPrimeiroInvalido(nextErrors);
      return;
    }

    try {
      if (editing) {
        const body: AccountUpdate = {
          name: name.trim(),
          kind,
          institution: institution.trim(),
          archived,
          ...(openingCents !== undefined ? { openingBalance: openingCents } : {}),
        };
        await updateAccount.mutateAsync({ id: editing.id, body });
        toast.notify("Conta atualizada.", "success");
      } else {
        const body: AccountCreate = {
          name: name.trim(),
          kind,
          ...(institution.trim() !== "" ? { institution: institution.trim() } : {}),
          ...(openingCents !== undefined ? { openingBalance: openingCents } : {}),
        };
        await createAccount.mutateAsync(body);
        toast.notify("Conta criada.", "success");
      }
      onDone();
    } catch (error) {
      if (error instanceof ApiError && error.fields.length > 0) {
        const daApi = Object.fromEntries(error.fields.map((f) => [f.field, f.message]));
        setErrors(daApi);
        focarPrimeiroInvalido(daApi);
      } else {
        setFormError(
          isNotFound(error) ? "Esta conta já não está disponível." : friendlyError(error),
        );
      }
    }
  }

  return (
    <form
      onSubmit={handleSubmit}
      noValidate
      aria-labelledby="account-form-title"
      className="grid gap-4 rounded-lg border border-border bg-surface-elevated p-4 sm:grid-cols-2"
    >
      <h3 id="account-form-title" className="text-base font-semibold sm:col-span-2">
        {editing ? "Editar conta" : "Nova conta"}
      </h3>

      <Field label="Nome" error={errors.name} htmlFor="account-name">
        <input
          id="account-name"
          value={name}
          maxLength={120}
          onChange={(e) => setName(e.target.value)}
          aria-invalid={errors.name ? true : undefined}
          aria-describedby={describedBy("name", "account-name")}
          className={FIELD_INPUT}
        />
      </Field>

      <Field label="Tipo" error={errors.kind} htmlFor="account-kind">
        <select
          id="account-kind"
          value={kind}
          onChange={(e) => setKind(e.target.value as AccountKind)}
          aria-invalid={errors.kind ? true : undefined}
          aria-describedby={describedBy("kind", "account-kind")}
          className={FIELD_INPUT}
        >
          {ACCOUNT_KINDS.map((k) => (
            <option key={k} value={k}>
              {ACCOUNT_KIND_LABELS[k]}
            </option>
          ))}
        </select>
      </Field>

      <Field label="Instituição" error={errors.institution} htmlFor="account-institution">
        <input
          id="account-institution"
          value={institution}
          maxLength={120}
          onChange={(e) => setInstitution(e.target.value)}
          aria-invalid={errors.institution ? true : undefined}
          aria-describedby={describedBy("institution", "account-institution")}
          className={FIELD_INPUT}
        />
      </Field>

      <Field
        label="Saldo inicial (opcional)"
        error={errors.openingBalance}
        htmlFor="account-opening"
      >
        <input
          key={isDiscrete ? "oculto" : "visivel"}
          id="account-opening"
          inputMode="decimal"
          /* Em edicao com o modo ligado o campo nasce vazio: o placeholder
             diz por que, sem usar "••••" (que sugere valor mascarado). */
          placeholder={isDiscrete && editing ? "Valor oculto" : "R$ 0,00"}
          value={openingBalance}
          onChange={aoDigitar}
          aria-invalid={errors.openingBalance ? true : undefined}
          aria-describedby={describedBy("openingBalance", "account-opening", true)}
          className={cn(FIELD_INPUT, "tabular-nums")}
        />
        {/* Regiao viva sempre montada (so' o texto entra): criada ja com texto
            pode nao ser anunciada. Fica FORA do input com key, para sobreviver
            ao remount da virada de modo. */}
        <p
          id="account-opening-hint"
          role="status"
          className="mt-1 flex items-start gap-1 text-xs text-fg"
        >
          {avisoDescarte ? (
            <>
              <Info className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
              <span>
                O novo saldo que você digitava foi apagado ao ocultar os valores.
                O saldo salvo não mudou. Digite de novo para alterar.
              </span>
            </>
          ) : (
            isDiscrete && editing ? 'Valor oculto; digite para alterar.' : null
          )}
        </p>
      </Field>

      {editing && (
        <label className="flex items-center gap-2 text-sm sm:col-span-2">
          <input
            type="checkbox"
            checked={archived}
            onChange={(e) => setArchived(e.target.checked)}
            className="h-4 w-4"
          />
          Arquivada (some das listas padrão, sem apagar o histórico)
        </label>
      )}

      {formError && (
        <p role="alert" className="text-sm text-destructive sm:col-span-2">
          {formError}
        </p>
      )}

      <div className="flex justify-end gap-2 sm:col-span-2">
        <Button variant="ghost" size="sm" onClick={onDone} disabled={pending}>
          Cancelar
        </Button>
        <Button type="submit" size="sm" disabled={pending}>
          {pending ? "Salvando…" : "Salvar"}
        </Button>
      </div>
    </form>
  );
}


