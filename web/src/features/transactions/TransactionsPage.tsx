import { ArrowLeftRight } from "lucide-react";
import { EmptyState } from "@/components/ui/StateViews";

export default function TransactionsPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Transações</h1>
        <p className="text-sm text-muted">Receitas, despesas, estornos e transferências.</p>
      </div>
      <EmptyState
        icon={<ArrowLeftRight className="h-5 w-5" aria-hidden="true" />}
        title="Nenhuma transação registrada"
        description="Esta tela receberá filtros por competência, conta, cartão e categoria na etapa F04."
      />
    </div>
  );
}
