import { useState } from "react";
import { friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { isTaxYear, MAX_YEAR, MIN_YEAR, useSetTaxDocument, useTaxDocument } from "./api";

/** Marca um lançamento como documento do Imposto de Renda de um ano. */
export function TaxDocumentControl({
  transactionId,
  occurredOn,
}: {
  transactionId: string;
  occurredOn: string;
}) {
  const document = useTaxDocument(transactionId);
  const save = useSetTaxDocument(transactionId);
  // Ano sugerido pelo texto da data, sem passar pelo fuso do navegador.
  const [year, setYear] = useState(occurredOn.slice(0, 4));

  const failure = save.isError && (
    <p role="alert" className="w-full text-sm text-destructive">
      {friendlyError(save.error)}
    </p>
  );

  if (document.isPending) return <LoadingSkeleton lines={1} label="Carregando Imposto de Renda" />;
  if (document.isError) {
    return (
      <ErrorState
        message={friendlyError(document.error)}
        onRetry={() => void document.refetch()}
      />
    );
  }

  const marked = document.data.year;
  if (marked !== undefined) {
    return (
      <div className="flex flex-wrap items-center gap-3">
        <p className="text-sm text-fg">Guardado para o Imposto de Renda de {marked}.</p>
        <Button
          variant="secondary"
          className="min-h-11 sm:min-h-11"
          disabled={save.isPending}
          onClick={() => save.mutate(null)}
        >
          Desmarcar
        </Button>
        {failure}
      </div>
    );
  }

  return (
    <div className="flex flex-wrap items-end gap-2">
      <label className="flex w-28 flex-col gap-1 text-sm font-medium text-fg">
        Ano do IR
        <input
          type="number"
          inputMode="numeric"
          min={MIN_YEAR}
          max={MAX_YEAR}
          className={`${FIELD_INPUT} sm:min-h-11`}
          value={year}
          onChange={(event) => setYear(event.target.value)}
        />
      </label>
      <Button
        variant="secondary"
        className="min-h-11 sm:min-h-11"
        disabled={save.isPending || !isTaxYear(Number(year))}
        onClick={() => save.mutate(Number(year))}
      >
        Guardar para o Imposto de Renda
      </Button>
      {failure}
    </div>
  );
}
