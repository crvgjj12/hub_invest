import { Upload } from "lucide-react";
import { EmptyState } from "@/components/ui/StateViews";

export default function ImportPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Importar planejamento</h1>
        <p className="text-sm text-muted">
          Assistente para importar o JSON exportado do planejamento anterior sem duplicações.
        </p>
      </div>
      <EmptyState
        icon={<Upload className="h-5 w-5" aria-hidden="true" />}
        title="Assistente de importação"
        description="O fluxo completo de pré-visualização e confirmação sem duplicar registros entra na etapa F09."
      />
    </div>
  );
}
