import { useMemo, useRef, useState, type FormEvent } from "react";
import { ApiError, friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { useToast } from "@/contexts/toast";
import { parseBRL } from "@/lib/money";
import { Field } from "../accounts/Field";
import { useAccountsQuery, useCategoriesQuery } from "../accounts/api";
import { useCards } from "../cards/api";
import {
  useCostCenters,
  useCreateCostCenter,
  useCreateTransaction,
  type Necessity,
  type TransactionCreate,
} from "./api";
import { DuplicateWarningDialog } from "./DuplicateWarningDialog";
import { SplitEditor, type SplitRow } from "./SplitEditor";
import { splitStatus } from "./splits";
import { TagsInput } from "./TagsInput";
import { useDuplicateCheck } from "./useDuplicateCheck";
import type { DuplicateCandidate } from "./api";

export const MAX_NOTES = 2000;
const NEW_CENTER = "__new__";

const FIELD_IDS: Record<string, string> = {
  amount: "tx-amount",
  date: "tx-date",
  description: "tx-description",
  notes: "tx-notes",
  categoryId: "tx-category",
  costCenterId: "tx-center",
  tags: "tx-tags",
  splits: "tx-split-error",
};

function todayISO(): string {
  const d = new Date();
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

export function TransactionForm({ onDone }: { onDone: () => void }) {
  const toast = useToast();
  const create = useCreateTransaction();
  const { verificar, verificando } = useDuplicateCheck();
  const accountsQuery = useAccountsQuery(false);
  const categoriesQuery = useCategoriesQuery();
  const cardsQuery = useCards();
  const centersQuery = useCostCenters();
  const createCenter = useCreateCostCenter();

  const accounts = useMemo(() => accountsQuery.data?.pages.flatMap((p) => p.items) ?? [], [accountsQuery.data]);
  const cards = useMemo(() => cardsQuery.data?.pages.flatMap((p) => p.items) ?? [], [cardsQuery.data]);
  const categories = useMemo(() => categoriesQuery.data?.pages.flatMap((p) => p.items) ?? [], [categoriesQuery.data]);
  const [kind, setKind] = useState<"expense" | "income">("expense");
  const filteredCategories = useMemo(() => categories.filter((c) => c.kind === kind), [categories, kind]);
  const centers = centersQuery.data?.items ?? [];

  const [amount, setAmount] = useState("");
  const [date, setDate] = useState(todayISO());
  const [description, setDescription] = useState("");
  const [source, setSource] = useState("");
  const [categoryId, setCategoryId] = useState("");
  const [notes, setNotes] = useState("");
  const [tags, setTags] = useState<string[]>([]);
  const [necessity, setNecessity] = useState<Necessity | "">("");
  const [center, setCenter] = useState("");
  const [newCenterName, setNewCenterName] = useState("");
  const [splitting, setSplitting] = useState(false);
  const [rows, setRows] = useState<SplitRow[]>([]);
  const keyRef = useRef(0);
  const nextKey = () => ++keyRef.current;

  const [errors, setErrors] = useState<Record<string, string>>({});
  const [networkError, setNetworkError] = useState(false);
  const [candidatos, setCandidatos] = useState<DuplicateCandidate[]>([]);
  const [dialogOpen, setDialogOpen] = useState(false);
  const formRef = useRef<HTMLFormElement>(null);
  const pendingBody = useRef<TransactionCreate | null>(null);

  const totalCents = parseBRL(amount) ?? 0;
  const splitOk = !splitting || splitStatus(totalCents, rows.map((r) => parseBRL(r.amount) ?? 0)).matches;
  const busy = create.isPending || verificando;

  function startSplit() {
    setRows([
      { key: nextKey(), categoryId, amount: "" },
      { key: nextKey(), categoryId: "", amount: "" },
    ]);
    setSplitting(true);
  }

  async function addCenter() {
    const name = newCenterName.trim();
    if (name === "") return;
    try {
      const created = await createCenter.mutateAsync(name);
      setCenter(created.id);
      setNewCenterName("");
      toast.notify("Centro de custo criado.");
    } catch (err) {
      setErrors((prev) => ({
        ...prev,
        costCenterId:
          err instanceof ApiError && err.status === 409
            ? "Já existe um centro com esse nome."
            : friendlyError(err),
      }));
    }
  }

  function build(): TransactionCreate | null {
    const next: Record<string, string> = {};
    const cents = parseBRL(amount);
    if (cents === null || cents <= 0) next.amount = "Use um valor maior que zero, como 45,90.";
    if (date === "") next.date = "Informe a data.";
    if (source === "") next.source = "Escolha a conta ou o cartão.";
    if (notes.length > MAX_NOTES) next.notes = `Use até ${MAX_NOTES} caracteres.`;
    if (center === NEW_CENTER) next.costCenterId = "Crie o centro de custo ou escolha outro.";
    setErrors(next);
    if (Object.keys(next).length > 0 || cents === null) {
      const first = ["amount", "date", "source", "notes", "costCenterId"].find((f) => next[f]);
      const id = first === "source" ? "tx-source" : first ? FIELD_IDS[first] : undefined;
      if (id) requestAnimationFrame(() => document.getElementById(id)?.focus());
      return null;
    }
    const [sourceKind, sourceId = ""] = source.split(":");
    return {
      kind,
      amount: cents,
      date,
      ...(description.trim() ? { description: description.trim() } : {}),
      ...(notes.trim() ? { notes: notes.trim() } : {}),
      ...(sourceKind === "account" ? { accountId: sourceId } : { cardId: sourceId }),
      ...(splitting
        ? {
            splits: rows.map((r) => ({ categoryId: r.categoryId, amount: parseBRL(r.amount) ?? 0 })),
          }
        : categoryId
          ? { categoryId }
          : {}),
      ...(tags.length > 0 ? { tags } : {}),
      necessity: necessity === "" ? null : necessity,
      ...(center && center !== NEW_CENTER ? { costCenterId: center } : {}),
    };
  }

  async function save(body: TransactionCreate) {
    setNetworkError(false);
    try {
      await create.mutateAsync(body);
      toast.notify("Lançamento salvo.");
      onDone();
    } catch (err) {
      if (err instanceof ApiError && err.fields.length > 0) {
        const mapped: Record<string, string> = {};
        for (const f of err.fields) {
          const key = f.field.replace(/^splits.*/, "splits");
          if (FIELD_IDS[key]) mapped[key] = f.message;
        }
        if (Object.keys(mapped).length > 0) {
          setErrors(mapped);
          const first = Object.keys(mapped)[0];
          if (first) requestAnimationFrame(() => document.getElementById(FIELD_IDS[first] ?? "")?.focus());
          return;
        }
      }
      if (err instanceof ApiError && err.status >= 400 && err.status < 500) {
        toast.notify(friendlyError(err), "error");
        return;
      }
      setNetworkError(true);
    }
  }

  /** O POST nunca é chamado direto: o fluxo passa SEMPRE pela checagem de duplicado. */
  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    const body = build();
    if (!body) return;
    pendingBody.current = body;
    const { candidatos: found } = await verificar({
      kind: body.kind,
      amount: body.amount,
      date: body.date,
      ...(body.description ? { description: body.description } : {}),
      ...(body.accountId ? { accountId: body.accountId } : {}),
      ...(body.cardId ? { cardId: body.cardId } : {}),
    });
    if (found.length > 0) {
      setCandidatos(found);
      setDialogOpen(true);
      return;
    }
    await save(body);
  }

  async function confirmDuplicate() {
    setDialogOpen(false);
    if (pendingBody.current) await save(pendingBody.current);
  }

  function describedBy(field: string, id: string, extra?: string) {
    return [errors[field] ? `${id}-error` : "", extra ?? ""].filter(Boolean).join(" ") || undefined;
  }

  return (
    <>
      <form
        ref={formRef}
        aria-label="Novo lançamento"
        onSubmit={(e) => void handleSubmit(e)}
        noValidate
        className="grid gap-4 rounded-lg border border-border bg-surface p-5 sm:grid-cols-2"
      >
        <Field label="Tipo" htmlFor="tx-kind">
          <select
            id="tx-kind"
            value={kind}
            onChange={(e) => {
              setKind(e.target.value as "expense" | "income");
              setCategoryId("");
            }}
            className={FIELD_INPUT}
          >
            <option value="expense">Despesa</option>
            <option value="income">Receita</option>
          </select>
        </Field>
        <Field label="Valor" htmlFor="tx-amount" error={errors.amount}>
          <input id="tx-amount" inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)}
            aria-invalid={errors.amount ? true : undefined} aria-describedby={describedBy("amount", "tx-amount")} className={FIELD_INPUT} />
        </Field>
        <Field label="Data" htmlFor="tx-date" error={errors.date}>
          <input id="tx-date" type="date" value={date} onChange={(e) => setDate(e.target.value)}
            aria-invalid={errors.date ? true : undefined} aria-describedby={describedBy("date", "tx-date")} className={FIELD_INPUT} />
        </Field>
        <Field label="Conta ou cartão" htmlFor="tx-source" error={errors.source}>
          <select id="tx-source" value={source} onChange={(e) => setSource(e.target.value)}
            aria-invalid={errors.source ? true : undefined} aria-describedby={describedBy("source", "tx-source")} className={FIELD_INPUT}>
            <option value="">Escolha…</option>
            {accounts.map((a) => (
              <option key={a.id} value={`account:${a.id}`}>Conta: {a.name}</option>
            ))}
            {cards.map((c) => (
              <option key={c.id} value={`card:${c.id}`}>Cartão: {c.name}</option>
            ))}
          </select>
        </Field>
        <div className="sm:col-span-2">
          <Field label="Descrição" htmlFor="tx-description" error={errors.description}>
            <input id="tx-description" maxLength={500} value={description} onChange={(e) => setDescription(e.target.value)} className={FIELD_INPUT} />
          </Field>
        </div>

        {!splitting && (
          <Field label="Categoria" htmlFor="tx-category" error={errors.categoryId}>
            <select id="tx-category" value={categoryId} onChange={(e) => setCategoryId(e.target.value)} className={FIELD_INPUT}>
              <option value="">Sem categoria</option>
              {filteredCategories.map((c) => (
                <option key={c.id} value={c.id}>{c.name}</option>
              ))}
            </select>
          </Field>
        )}
        <div className={splitting ? "sm:col-span-2" : "flex items-end"}>
          {splitting ? (
            <div className="space-y-2">
              <SplitEditor total={totalCents} rows={rows} categories={filteredCategories} onChange={setRows} nextKey={nextKey} />
              {errors.splits && (
                <p id="tx-split-error" tabIndex={-1} className="text-sm text-destructive">{errors.splits}</p>
              )}
              <Button variant="ghost" size="sm" onClick={() => setSplitting(false)}>Cancelar divisão</Button>
            </div>
          ) : (
            <Button variant="secondary" onClick={startSplit}>Dividir em categorias</Button>
          )}
        </div>

        <div className="sm:col-span-2">
          <Field label="Observação" htmlFor="tx-notes" error={errors.notes}>
            <textarea id="tx-notes" rows={3} value={notes} onChange={(e) => setNotes(e.target.value)}
              aria-invalid={errors.notes ? true : undefined} aria-describedby={describedBy("notes", "tx-notes", "tx-notes-count")} className={FIELD_INPUT} />
          </Field>
          <p id="tx-notes-count" className="text-xs text-muted">{notes.length}/{MAX_NOTES}</p>
        </div>

        <div className="sm:col-span-2">
          <TagsInput tags={tags} onChange={setTags} error={errors.tags} />
        </div>

        <fieldset className="flex flex-col gap-1">
          <legend className="text-sm font-medium">Necessidade</legend>
          {([["essencial", "Essencial"], ["superfluo", "Supérfluo"], ["", "Não marcar"]] as const).map(([value, label]) => (
            <label key={label} className="flex min-h-11 items-center gap-2 text-sm sm:min-h-8">
              <input type="radio" name="tx-necessity" checked={necessity === value} onChange={() => setNecessity(value)} />
              {label}
            </label>
          ))}
        </fieldset>

        <div>
          <Field label="Centro de custo" htmlFor="tx-center" error={errors.costCenterId}>
            <select id="tx-center" value={center} onChange={(e) => setCenter(e.target.value)}
              aria-invalid={errors.costCenterId ? true : undefined} aria-describedby={describedBy("costCenterId", "tx-center")} className={FIELD_INPUT}>
              <option value="">Nenhum</option>
              {centers.map((c) => (
                <option key={c.id} value={c.id}>{c.name}</option>
              ))}
              <option value={NEW_CENTER}>Criar novo…</option>
            </select>
          </Field>
          {center === NEW_CENTER && (
            <div className="mt-2 flex gap-2">
              <input aria-label="Nome do novo centro" maxLength={60} value={newCenterName} onChange={(e) => setNewCenterName(e.target.value)} className={FIELD_INPUT} />
              <Button variant="secondary" disabled={createCenter.isPending} onClick={() => void addCenter()}>Criar centro</Button>
            </div>
          )}
        </div>

        {networkError && (
          <div role="alert" className="flex flex-wrap items-center gap-3 rounded-md border border-destructive/50 p-3 text-sm sm:col-span-2">
            <span>Sem conexão com o servidor. O lançamento não foi salvo.</span>
            <Button variant="secondary" size="sm" onClick={() => pendingBody.current && void save(pendingBody.current)}>
              Tentar de novo
            </Button>
          </div>
        )}

        <div className="flex justify-end gap-2 sm:col-span-2">
          <Button variant="secondary" onClick={onDone} disabled={busy}>Cancelar</Button>
          <Button type="submit" disabled={busy || !splitOk}>{busy ? "Salvando…" : "Salvar"}</Button>
        </div>
      </form>
      <DuplicateWarningDialog
        open={dialogOpen}
        candidatos={candidatos}
        onConfirm={() => void confirmDuplicate()}
        onCancel={() => {
          setDialogOpen(false);
          // O "Salvar" fica desabilitado durante a checagem e o navegador tira o foco dele.
          // Se o Dialog tiver um elemento melhor para devolver o foco, ele prevalece.
          formRef.current?.querySelector<HTMLButtonElement>('button[type="submit"]')?.focus();
        }}
      />
    </>
  );
}
