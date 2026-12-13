import { Download, FileText } from "lucide-react";
import { useState } from "react";
import { useSearchParams } from "react-router";
import { friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useToast } from "@/contexts/toast";
import { downloadAttachment } from "@/features/transactions/api";
import { formatBytes } from "@/features/transactions/attachments";
import { TRANSACTION_KIND_LABELS } from "@/features/transactions/labels";
import {
  downloadTaxCsv,
  GROUP_LABELS,
  isNotImplemented,
  isTaxYear,
  useCategoryMarks,
  useTaxReport,
  type TaxAttachment,
  type TaxItem,
  type TaxReport,
} from "./api";
import { CategoryMarks } from "./CategoryMarks";

const EXTENSIONS = {
  "application/pdf": "pdf",
  "image/jpeg": "jpg",
  "image/png": "png",
} as const;

/** "2025-03-09" vira "09/03/2025" pelo texto, sem passar pelo fuso do navegador. */
function formatDay(day: string): string {
  return day.split("-").reverse().join("/");
}

function Item({ item }: { item: TaxItem }) {
  const { notify } = useToast();
  const label = item.description.trim() || TRANSACTION_KIND_LABELS[item.kind];

  async function download(attachment: TaxAttachment, position: number) {
    try {
      await downloadAttachment(item.transactionId, {
        id: attachment.id,
        filename: `comprovante-${item.occurredOn}-${position}.${EXTENSIONS[attachment.mime]}`,
        contentType: attachment.mime,
        size: attachment.sizeBytes,
        createdAt: item.occurredOn,
      });
    } catch (error) {
      notify(friendlyError(error), "error");
    }
  }

  return (
    <li className="space-y-2 py-3">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="break-words text-sm font-medium text-fg">{label}</p>
          <p className="text-xs text-muted">
            {formatDay(item.occurredOn)}
            {item.kind === "refund" && " · Estorno"}
          </p>
        </div>
        <MoneyValue cents={item.amount} className="shrink-0 text-sm text-fg" />
      </div>
      {item.attachments.length === 0 ? (
        <p className="text-xs text-muted">Sem comprovante</p>
      ) : (
        <ul className="flex flex-wrap gap-2">
          {item.attachments.map((attachment, index) => (
            <li key={attachment.id}>
              <Button
                variant="secondary"
                size="sm"
                className="min-h-11 sm:min-h-11"
                onClick={() => void download(attachment, index + 1)}
              >
                <Download className="h-4 w-4" aria-hidden="true" />
                Comprovante {index + 1} ({formatBytes(attachment.sizeBytes)})
                <span className="sr-only">
                  {" "}
                  de {label}, {formatDay(item.occurredOn)}
                </span>
              </Button>
            </li>
          ))}
        </ul>
      )}
    </li>
  );
}

function Report({ report }: { report: TaxReport }) {
  return (
    <>
      <Card className="space-y-1 p-4">
        <p className="text-sm text-muted">Total de {report.year}</p>
        <p className="text-2xl font-semibold text-fg">
          <MoneyValue cents={report.total} />
        </p>
        <p className="text-sm text-muted">
          {report.withoutReceipt === 1
            ? "1 gasto sem comprovante"
            : `${report.withoutReceipt} gastos sem comprovante`}
        </p>
      </Card>

      {report.groups.map((group) => (
        <Card key={group.group} className="space-y-4 p-4">
          <div className="flex items-center justify-between gap-3">
            <h2 className="text-base font-semibold text-fg">{GROUP_LABELS[group.group]}</h2>
            <MoneyValue cents={group.total} className="font-semibold text-fg" />
          </div>
          {group.categories.map((category) => (
            <section key={category.categoryId}>
              <div className="flex items-center justify-between gap-3 border-b border-border pb-1">
                <h3 className="min-w-0 break-words text-sm font-medium text-muted">
                  {category.name}
                </h3>
                <MoneyValue cents={category.total} className="shrink-0 text-sm text-muted" />
              </div>
              <ul className="divide-y divide-border">
                {category.items.map((item) => (
                  <Item key={item.transactionId} item={item} />
                ))}
              </ul>
            </section>
          ))}
        </Card>
      ))}

      {report.documents.length > 0 && (
        <Card className="space-y-2 p-4">
          <h2 className="text-base font-semibold text-fg">Documentos do ano</h2>
          <p className="text-sm text-muted">Não entram na soma.</p>
          <ul className="divide-y divide-border">
            {report.documents.map((item) => (
              <Item key={item.transactionId} item={item} />
            ))}
          </ul>
        </Card>
      )}
    </>
  );
}

export default function TaxPage() {
  const [params, setParams] = useSearchParams();
  const [lastYear] = useState(() => new Date().getFullYear() - 1);
  const fromUrl = Number(params.get("ano") ?? Number.NaN);
  const year = isTaxYear(fromUrl) ? fromUrl : lastYear;
  const report = useTaxReport(year);
  const marks = useCategoryMarks();
  const [exporting, setExporting] = useState(false);
  const { notify } = useToast();

  const years = [...new Set([year, ...Array.from({ length: 7 }, (_, i) => lastYear + 1 - i)])]
    .filter(isTaxYear)
    .sort((a, b) => b - a);
  const isEmpty =
    report.data && report.data.groups.length === 0 && report.data.documents.length === 0;

  async function exportCsv() {
    setExporting(true);
    try {
      await downloadTaxCsv(year);
    } catch (error) {
      notify(friendlyError(error), "error");
    } finally {
      setExporting(false);
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <h1 className="text-2xl font-semibold tracking-tight text-fg">Imposto de Renda</h1>
        <div className="flex flex-wrap items-end gap-2">
          <label className="flex flex-col gap-1 text-sm font-medium text-fg">
            Ano
            <select
              className={`${FIELD_INPUT} sm:min-h-11`}
              value={year}
              onChange={(event) => setParams({ ano: event.target.value })}
            >
              {years.map((option) => (
                <option key={option} value={option}>
                  {option}
                </option>
              ))}
            </select>
          </label>
          <Button
            variant="secondary"
            className="min-h-11 sm:min-h-11"
            disabled={!report.data || exporting}
            onClick={() => void exportCsv()}
          >
            <Download className="h-4 w-4" aria-hidden="true" />
            Baixar planilha (CSV)
          </Button>
        </div>
      </div>

      <p className="rounded-md border border-border bg-surface p-3 text-sm text-muted">
        O app só organiza. Confira o que pode deduzir nas regras da Receita ou com seu contador.
      </p>

      {report.isPending ? (
        <LoadingSkeleton lines={4} label="Carregando Imposto de Renda" />
      ) : report.isError && isNotImplemented(report.error) ? (
        <EmptyState
          icon={<FileText className="h-5 w-5" aria-hidden="true" />}
          title="Recurso em implementação"
          description="O relatório de Imposto de Renda ainda não está disponível nesta versão. Em breve você poderá organizar gastos dedutíveis e comprovantes por aqui."
        />
      ) : report.isError ? (
        <ErrorState message={friendlyError(report.error)} onRetry={() => void report.refetch()} />
      ) : isEmpty ? (
        <EmptyState
          icon={<FileText className="h-5 w-5" aria-hidden="true" />}
          title={`Nada em ${year}`}
          description={
            marks.data && marks.data.items.length === 0
              ? "Escolha as categorias que entram. Nada vem marcado."
              : "Nenhum gasto ou documento marcado neste ano."
          }
        />
      ) : (
        <Report report={report.data} />
      )}

      {!(report.isError && isNotImplemented(report.error)) && <CategoryMarks />}
    </div>
  );
}
