import { Link } from "react-router";
import { Button } from "@/components/ui/Button";
import { EmptyState } from "@/components/ui/StateViews";

export default function NotFoundPage() {
  return (
    <div className="space-y-6">
      <h1 className="sr-only">Página não encontrada</h1>
      <EmptyState
        title="Página não encontrada (404)"
        description="O endereço acessado não existe nesta aplicação."
        action={
          <Link to="/">
            <Button variant="primary">Voltar para o resumo</Button>
          </Link>
        }
      />
    </div>
  );
}
