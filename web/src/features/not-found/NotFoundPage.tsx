import { Link } from "react-router";
import { EmptyState } from "@/components/ui/StateViews";

export default function NotFoundPage() {
  return (
    <div className="space-y-6">
      <h1 className="sr-only">Página não encontrada</h1>
      <EmptyState
        title="Página não encontrada (404)"
        description="O endereço acessado não existe nesta aplicação."
        action={
          <Link
            to="/"
            className="inline-flex items-center justify-center gap-2 rounded-md font-medium transition-colors cursor-pointer bg-accent text-accent-fg hover:opacity-95 border border-transparent min-h-11 sm:min-h-9 px-4 text-sm"
          >
            Voltar para o resumo
          </Link>
        }
      />
    </div>
  );
}
