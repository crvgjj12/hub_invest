import { CreditCard } from "lucide-react";
import { EmptyState } from "@/components/ui/StateViews";

export default function CardsPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Cartões e faturas</h1>
        <p className="text-sm text-muted">Faturas por mês, fechamento, vencimento e limite.</p>
      </div>
      <EmptyState
        icon={<CreditCard className="h-5 w-5" aria-hidden="true" />}
        title="Nenhum cartão cadastrado"
        description="O gerenciamento de cartões, faturas e parcelamentos entra nas etapas F06 e F07."
      />
    </div>
  );
}
