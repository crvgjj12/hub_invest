import { useState } from "react";
import { PiggyBank, Plus, Target } from "lucide-react";
import { friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { cn } from "@/lib/cn";
import { ContributionForm } from "./ContributionForm";
import { EmergencyFundCard } from "./EmergencyFundCard";
import { GoalForm } from "./GoalForm";
import { SuggestionsCard } from "./SuggestionsCard";
import { useGoals, type GoalKind, type GoalSummary } from "./api";

const KIND_LABEL: Record<GoalKind, string> = {
  goal: "Meta",
  piggy_bank: "Cofrinho",
  emergency_fund: "Reserva de emergência",
};

/** Progresso em pontos-base (10000 = 100%) vira percentual inteiro, limitado a 0-100. */
function percentFromBp(bp: number): number {
  return Math.min(100, Math.max(0, Math.floor(bp / 100)));
}

function Milestones({ marcos, reached }: { marcos: number[]; reached: number[] }) {
  return (
    <ul aria-label="Marcos de progresso" className="flex flex-wrap gap-2">
      {marcos.map((marco) => {
        const done = reached.includes(marco);
        return (
          <li
            key={marco}
            data-reached={done}
            className={cn(
              "rounded-full border px-2.5 py-0.5 text-xs font-medium",
              done ? "border-primary bg-primary/10 text-fg" : "border-border text-muted",
            )}
          >
            {marco}% {done ? "atingido" : "pendente"}
          </li>
        );
      })}
    </ul>
  );
}

function GoalCard({ goal, marcos }: { goal: GoalSummary; marcos: number[] }) {
  const [contributing, setContributing] = useState(false);
  const percent = percentFromBp(goal.progressBp);
  const nameId = `goal-${goal.id}-name`;
  const Icon = goal.kind === "piggy_bank" ? PiggyBank : Target;
  return (
    <li className="rounded-lg border border-border bg-surface p-5 space-y-3">
      <div className="flex items-center gap-2">
        <Icon className="h-4 w-4 text-muted" aria-hidden="true" />
        <h2 id={nameId} className="text-base font-semibold">
          {goal.name}
        </h2>
        <span className="text-xs text-muted">{KIND_LABEL[goal.kind]}</span>
      </div>
      <div>
        <div
          role="progressbar"
          aria-labelledby={nameId}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent}
          aria-valuetext={`${percent}% concluído`}
          className="h-2 w-full overflow-hidden rounded bg-surface-elevated"
        >
          <div className="h-full bg-primary" style={{ width: `${percent}%` }} />
        </div>
        <p className="mt-1 text-sm text-muted">{percent}% concluído</p>
      </div>
      <p className="text-sm">
        <MoneyValue cents={goal.currentAmount} /> de <MoneyValue cents={goal.targetAmount} />
      </p>
      {goal.monthlyRequired > 0 && (
        <p className="text-sm text-muted">
          Poupar por mês: <MoneyValue cents={goal.monthlyRequired} />
        </p>
      )}
      <Milestones marcos={marcos} reached={goal.reachedMilestones} />
      {contributing ? (
        <ContributionForm goalId={goal.id} onDone={() => setContributing(false)} />
      ) : (
        <Button
          variant="secondary"
          size="sm"
          aria-label={`Aporte ou resgate em ${goal.name}`}
          onClick={() => setContributing(true)}
        >
          Aporte ou resgate
        </Button>
      )}
    </li>
  );
}

export default function GoalsPage() {
  const query = useGoals();
  const [creating, setCreating] = useState(false);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Metas e cofrinhos</h1>
          <p className="text-sm text-muted">Progresso, quanto poupar por mês e marcos de 25%, 50%, 75% e 100%.</p>
        </div>
        {!creating && (
          <Button onClick={() => setCreating(true)}>
            <Plus className="h-4 w-4" aria-hidden="true" />
            Nova meta
          </Button>
        )}
      </div>
      {creating && <GoalForm onDone={() => setCreating(false)} />}
      <div className="grid gap-4 md:grid-cols-2">
        <EmergencyFundCard />
        <SuggestionsCard />
      </div>
      {query.isPending ? (
        <LoadingSkeleton label="Carregando metas…" />
      ) : query.isError ? (
        <ErrorState
          message={friendlyError(query.error)}
          onRetry={() => void query.refetch()}
        />
      ) : query.data.itens.length === 0 ? (
        <EmptyState
          icon={<Target className="h-5 w-5" aria-hidden="true" />}
          title="Nenhuma meta ou cofrinho cadastrado"
          description="Quando você criar uma meta ou cofrinho, o progresso aparece aqui."
        />
      ) : (
        <ul className="grid gap-4 md:grid-cols-2">
          {query.data.itens.map((goal) => (
            <GoalCard key={goal.id} goal={goal} marcos={query.data.marcos} />
          ))}
        </ul>
      )}
    </div>
  );
}
