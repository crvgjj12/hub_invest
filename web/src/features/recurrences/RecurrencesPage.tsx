import { Repeat } from "lucide-react";
import { EmptyState } from "@/components/ui/StateViews";

export default function RecurrencesPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Recorrências</h1>
        <p className="text-sm text-muted">Salário, contas fixas e assinaturas mensais.</p>
      </div>
      <EmptyState
        icon={<Repeat className="h-5 w-5" aria-hidden="true" />}
        title="Nenhuma recorrência cadastrada"
        description="As regras mensais previstas e confirmadas serão configuradas na etapa F05."
      />
    </div>
  );
}
