import { Wallet } from "lucide-react";
import { EmptyState } from "@/components/ui/StateViews";

export default function AccountsPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Contas e categorias</h1>
        <p className="text-sm text-muted">Contas bancárias e organização de categorias.</p>
      </div>
      <EmptyState
        icon={<Wallet className="h-5 w-5" aria-hidden="true" />}
        title="Nenhuma conta cadastrada"
        description="O cadastro de contas e categorias será implementado na etapa F03."
      />
    </div>
  );
}
