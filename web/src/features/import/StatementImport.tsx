import { useEffect, useState, type FormEvent } from "react";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useAccountsQuery, useCategoriesQuery } from "@/features/accounts/api";
import { useCards } from "@/features/cards/api";
import {
  MAX_BYTES,
  importError,
  useConfirmImport,
  usePreview,
  useProfiles,
  type ImportConfirmInput,
  type ImportTargetKind,
} from "./api";
import { BatchList } from "./BatchList";
import { PreviewTable } from "./PreviewTable";
import { ProfileForm } from "./ProfileForm";
import { declareUtf8, decodeStatement, readFile } from "./readStatement";

/** Seletores precisam da lista inteira: puxa as páginas restantes. */
function useAllPages(query: {
  hasNextPage: boolean;
  isFetching: boolean;
  isError: boolean;
  fetchNextPage: () => unknown;
}) {
  const { hasNextPage, isFetching, isError, fetchNextPage } = query;
  useEffect(() => {
    if (hasNextPage && !isFetching && !isError) void fetchNextPage();
  }, [hasNextPage, isFetching, isError, fetchNextPage]);
}

/** Nomes da primeira linha, só como sugestão no formulário de perfil. */
function headerColumns(text: string): string[] {
  const first = text.split(/\r?\n/, 1)[0] ?? "";
  const names = first.split(/[;,\t]/).map((n) => n.replace(/^"|"$/g, "").trim());
  return [...new Set(names.filter(Boolean))];
}

export function StatementImport() {
  const accounts = useAccountsQuery(false);
  const cards = useCards();
  const categories = useCategoriesQuery();
  const profiles = useProfiles();
  useAllPages(accounts);
  useAllPages(cards);
  useAllPages(categories);

  const preview = usePreview();
  const confirm = useConfirmImport();

  const [kind, setKind] = useState<ImportTargetKind>("account");
  const [targetId, setTargetId] = useState("");
  const [targetError, setTargetError] = useState<string | null>(null);
  const [file, setFile] = useState<{ name: string; text: string } | null>(null);
  const [reading, setReading] = useState(false);
  const [fileError, setFileError] = useState<string | null>(null);
  const [chosenProfile, setChosenProfile] = useState("");
  const [newProfile, setNewProfile] = useState(false);
  const [done, setDone] = useState<string | null>(null);

  const targets = (kind === "account" ? accounts : cards).data?.pages.flatMap(
    (p): { id: string; name: string }[] => p.items,
  );
  const profileList = profiles.data?.itens ?? [];
  const profile = profileList.find((p) => p.id === chosenProfile) ?? profileList[0];
  const format: "ofx" | "csv" = file && /\.csv$/i.test(file.name) ? "csv" : "ofx";
  const needsProfile = format === "csv" && !profile;

  // Qualquer troca de entrada invalida a prévia na tela.
  function reset() {
    preview.reset();
    confirm.reset();
    setDone(null);
  }

  async function pickFile(chosen: File | undefined) {
    reset();
    setFile(null);
    setFileError(null);
    if (!chosen) return;
    if (!/\.(ofx|csv)$/i.test(chosen.name)) return setFileError("Use um arquivo .ofx ou .csv.");
    if (chosen.size > MAX_BYTES) return setFileError("O arquivo passa do limite de 5 MB.");
    setReading(true);
    try {
      const text = decodeStatement(await readFile(chosen));
      const isOfx = /\.ofx$/i.test(chosen.name);
      // O banco guarda no máximo 160 caracteres; corta o começo e mantém a extensão.
      setFile({ name: chosen.name.slice(-160), text: isOfx ? declareUtf8(text) : text });
    } catch {
      setFileError("Não foi possível ler o arquivo.");
    } finally {
      setReading(false);
    }
  }

  const target = () => ({
    targetKind: kind,
    targetId,
    format,
    fileName: file?.name ?? "",
    ...(format === "csv" && profile ? { profileId: profile.id } : {}),
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    let invalid = false;
    if (!targetId) {
      setTargetError(
        kind === "account" ? "Selecione a conta que recebe o extrato." : "Selecione o cartão que recebe o extrato.",
      );
      invalid = true;
    } else {
      setTargetError(null);
    }
    if (!file) {
      setFileError("Escolha um arquivo .ofx ou .csv para ver a prévia.");
      invalid = true;
    }
    if (invalid || !file || needsProfile) return;
    reset();
    preview.mutate({ ...target(), contentText: file.text });
  }

  function confirmItems(itens: ImportConfirmInput["itens"]) {
    confirm.mutate(
      { ...target(), itens },
      {
        onSuccess: (batch) => {
          preview.reset();
          setDone(`Importação concluída: ${batch.itemCount} lançamento(s).`);
        },
      },
    );
  }

  const loading = accounts.isPending || cards.isPending || profiles.isPending;
  const loadError = accounts.error ?? cards.error ?? profiles.error;

  return (
    <div className="space-y-6">
      <p className="text-sm text-muted">
        O arquivo original não é armazenado após a importação. Limite de 5 MB.
      </p>
      {loading ? (
        <LoadingSkeleton label="Carregando contas, cartões e perfis…" />
      ) : loadError ? (
        <ErrorState
          message={importError(loadError)}
          onRetry={() => {
            void accounts.refetch();
            void cards.refetch();
            void profiles.refetch();
          }}
        />
      ) : (
        <>
          <form onSubmit={submit} noValidate aria-label="Enviar extrato" className="grid gap-3 sm:grid-cols-2">
            <label className="space-y-1 text-sm font-medium">
              <span>Destino</span>
              <select
                className={FIELD_INPUT}
                value={kind}
                onChange={(e) => {
                  reset();
                  setKind(e.target.value as ImportTargetKind);
                  setTargetId("");
                }}
              >
                <option value="account">Conta</option>
                <option value="card">Cartão</option>
              </select>
            </label>
            <label className="space-y-1 text-sm font-medium" htmlFor="import-target">
              <span>{kind === "account" ? "Conta" : "Cartão"} que recebe o extrato</span>
              <select
                id="import-target"
                required
                className={FIELD_INPUT}
                value={targetId}
                aria-invalid={targetError ? true : undefined}
                aria-describedby={targetError ? "import-target-error" : undefined}
                onChange={(e) => {
                  reset();
                  setTargetError(null);
                  setTargetId(e.target.value);
                }}
              >
                <option value="">Selecione…</option>
                {targets?.map((t) => (
                  <option key={t.id} value={t.id}>
                    {t.name}
                  </option>
                ))}
              </select>
              {targetError && (
                <p id="import-target-error" role="alert" className="text-sm text-destructive">
                  {targetError}
                </p>
              )}
            </label>
            <label className="space-y-1 text-sm font-medium sm:col-span-2" htmlFor="import-file">
              <span>Arquivo do extrato (.ofx ou .csv)</span>
              <input
                id="import-file"
                type="file"
                required
                accept=".ofx,.csv"
                className={FIELD_INPUT}
                aria-invalid={fileError ? true : undefined}
                aria-describedby={fileError ? "import-file-error" : undefined}
                onChange={(e) => void pickFile(e.target.files?.[0])}
              />
            </label>
            {format === "csv" && profile && (
              <label className="space-y-1 text-sm font-medium">
                <span>Perfil CSV salvo</span>
                <select
                  className={FIELD_INPUT}
                  value={profile.id}
                  onChange={(e) => {
                    reset();
                    setChosenProfile(e.target.value);
                  }}
                >
                  {profileList.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.name}
                    </option>
                  ))}
                </select>
              </label>
            )}
            {format === "csv" && profile?.encoding === "iso-8859-1" && (
              <p role="alert" className="text-sm sm:col-span-2">
                Este perfil usa ISO-8859-1 e os acentos podem sair trocados. Crie um novo perfil.
              </p>
            )}
            {fileError && (
              <p id="import-file-error" role="alert" className="text-sm text-destructive sm:col-span-2">
                {fileError}
              </p>
            )}
            <div className="flex flex-wrap gap-2 sm:col-span-2">
              <Button type="submit" disabled={needsProfile || reading || preview.isPending}>
                {preview.isPending ? "Analisando…" : "Ver prévia"}
              </Button>
              {format === "csv" && !needsProfile && (
                <Button
                  variant="ghost"
                  aria-expanded={newProfile}
                  onClick={() => setNewProfile((v) => !v)}
                >
                  Novo perfil CSV
                </Button>
              )}
            </div>
          </form>
          {format === "csv" && (needsProfile || newProfile) && (
            <ProfileForm
              headerColumns={headerColumns(file?.text ?? "")}
              onCreated={(created) => {
                reset();
                setChosenProfile(created.id);
                setNewProfile(false);
              }}
            />
          )}
        </>
      )}
      {preview.isPending && <LoadingSkeleton label="Analisando o extrato…" />}
      {preview.isError && (
        <ErrorState
          title="Não foi possível gerar a prévia"
          message={importError(preview.error)}
          onRetry={() => preview.variables && preview.mutate(preview.variables)}
        />
      )}
      {confirm.isError && (
        <p role="alert" className="text-sm text-destructive">
          {importError(confirm.error)}
        </p>
      )}
      {done && (
        <p role="status" className="text-sm font-medium">
          {done}
        </p>
      )}
      {preview.data && (
        <PreviewTable
          key={preview.data.fileHash}
          preview={preview.data}
          categories={categories.data?.pages.flatMap((p) => p.items) ?? []}
          busy={confirm.isPending}
          onConfirm={confirmItems}
          onCancel={reset}
        />
      )}
      <BatchList />
    </div>
  );
}
