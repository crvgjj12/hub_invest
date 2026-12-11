import { friendlyError } from "@/api/errors";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useBudgetModel503020 } from "./api";

export function Model503020Panel({ competencia }: { competencia: string }) {
  const modeloQuery = useBudgetModel503020(competencia);

  if (modeloQuery.isPending) {
    return <LoadingSkeleton lines={3} label="Carregando modelo 50/30/20" />;
  }
  if (modeloQuery.isError) {
    return (
      <ErrorState
        message={friendlyError(modeloQuery.error)}
        onRetry={() => void modeloQuery.refetch()}
      />
    );
  }

  const modelo = modeloQuery.data;
  if (!modelo) return null;

  const linhas = [
    { nome: "Necessidades", sugerido: modelo.necessidades, orcado: modelo.orcadoFixo },
    { nome: "Desejos", sugerido: modelo.desejos, orcado: modelo.orcadoVariavel },
    { nome: "Guardar", sugerido: modelo.guardar, orcado: null },
  ];

  return (
    <section aria-labelledby="modelo-503020-titulo" className="space-y-2">
      <h2 id="modelo-503020-titulo" className="text-base font-semibold">
        Modelo 50/30/20
      </h2>
      <p className="text-sm text-muted">
        É só uma sugestão sobre a renda do mês: nada é gravado e você decide os valores.
      </p>
      <table className="w-full max-w-xl text-sm">
        <caption className="sr-only">Sugestão 50/30/20 comparada ao orçado do mês</caption>
        <thead>
          <tr>
            <th scope="col" className="p-2 text-left font-medium text-muted">
              Natureza
            </th>
            <th scope="col" className="p-2 text-right font-medium text-muted">
              Sugerido
            </th>
            <th scope="col" className="p-2 text-right font-medium text-muted">
              Orçado
            </th>
          </tr>
        </thead>
        <tbody>
          {linhas.map((linha) => (
            <tr key={linha.nome} className="border-t border-border">
              <th scope="row" className="p-2 text-left font-medium">
                {linha.nome}
              </th>
              <td className="p-2 text-right tabular-nums">
                <MoneyValue cents={linha.sugerido} />
              </td>
              <td className="p-2 text-right tabular-nums">
                {linha.orcado === null ? <span className="text-muted">—</span> : <MoneyValue cents={linha.orcado} />}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}
