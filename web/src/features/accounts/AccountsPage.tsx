import { AccountsSection } from "./AccountsSection";
import { CategoriesSection } from "./CategoriesSection";

export default function AccountsPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Contas e categorias</h1>
        <p className="text-sm text-muted">Contas bancárias e organização de categorias.</p>
      </div>
      <AccountsSection />
      <CategoriesSection />
    </div>
  );
}
