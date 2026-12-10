import { CardsSection } from "./CardsSection";

export default function CardsPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Cartões e faturas</h1>
        <p className="text-sm text-muted">Faturas por mês, fechamento, vencimento e limite.</p>
      </div>
      <CardsSection />
    </div>
  );
}
