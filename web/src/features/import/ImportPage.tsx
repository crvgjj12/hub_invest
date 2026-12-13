import { useState, type KeyboardEvent } from "react";
import { Upload } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { EmptyState } from "@/components/ui/StateViews";
import { StatementImport } from "./StatementImport";

const TABS = [
  { id: "statement", label: "Importar extrato (OFX/CSV)" },
  { id: "legacy", label: "Assistente de planejamento" },
] as const;

export default function ImportPage() {
  const [tab, setTab] = useState<(typeof TABS)[number]["id"]>("statement");

  // Padrão WAI-ARIA de abas: setas trocam e levam o foco junto.
  function onKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
    event.preventDefault();
    const next = tab === "statement" ? "legacy" : "statement";
    setTab(next);
    document.getElementById(`tab-${next}`)?.focus();
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Importar</h1>
        <p className="text-sm text-muted">Traga extratos do banco sem duplicar lançamentos.</p>
      </div>
      <div
        role="tablist"
        aria-label="Tipo de importação"
        onKeyDown={onKeyDown}
        className="flex flex-wrap gap-2"
      >
        {TABS.map((item) => (
          <Button
            key={item.id}
            id={`tab-${item.id}`}
            role="tab"
            aria-selected={tab === item.id}
            aria-controls={`panel-${item.id}`}
            tabIndex={tab === item.id ? 0 : -1}
            variant={tab === item.id ? "primary" : "secondary"}
            onClick={() => setTab(item.id)}
          >
            {item.label}
          </Button>
        ))}
      </div>
      {/* Os dois painéis ficam montados: trocar de aba não perde a prévia. */}
      <div
        role="tabpanel"
        id="panel-statement"
        aria-labelledby="tab-statement"
        hidden={tab !== "statement"}
      >
        <StatementImport />
      </div>
      <div role="tabpanel" id="panel-legacy" aria-labelledby="tab-legacy" hidden={tab !== "legacy"}>
        <EmptyState
          icon={<Upload className="h-5 w-5" aria-hidden="true" />}
          title="Assistente de planejamento"
          description="A importação de arquivos de planejamento anterior ainda está em preparação. Por enquanto, use a aba Importar extrato (OFX/CSV) ao lado."
        />
      </div>
    </div>
  );
}
