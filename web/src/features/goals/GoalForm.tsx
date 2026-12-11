import { useState, type FormEvent } from "react";
import { friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { useToast } from "@/contexts/toast";
import { parseBRL } from "@/lib/money";
import { Field } from "../accounts/Field";
import { useCreateGoal, type GoalCreate } from "./api";

const STEPS = [
  { value: "0", label: "Sem arredondamento" },
  { value: "100", label: "Arredondar para R$ 1" },
  { value: "500", label: "Arredondar para R$ 5" },
  { value: "1000", label: "Arredondar para R$ 10" },
] as const;

export function GoalForm({ onDone }: { onDone: () => void }) {
  const toast = useToast();
  const create = useCreateGoal();
  const [kind, setKind] = useState<"goal" | "piggy_bank">("goal");
  const [name, setName] = useState("");
  const [target, setTarget] = useState("");
  const [deadline, setDeadline] = useState("");
  const [step, setStep] = useState("0");
  const [errors, setErrors] = useState<Record<string, string>>({});

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (create.isPending) return;
    const next: Record<string, string> = {};
    if (name.trim() === "") next.name = "Informe o nome.";
    const cents = parseBRL(target);
    if (cents === null || cents <= 0) next.target = "Use um valor maior que zero, como 1.234,56.";
    setErrors(next);
    if (Object.keys(next).length > 0 || cents === null) return;

    const body: GoalCreate = {
      kind,
      name: name.trim(),
      targetAmount: cents,
      roundingStepCents: Number(step) as 0 | 100 | 500 | 1000,
      ...(deadline ? { deadline } : {}),
    };
    try {
      await create.mutateAsync(body);
      toast.notify(kind === "goal" ? "Meta criada." : "Cofrinho criado.");
      onDone();
    } catch (err) {
      toast.notify(friendlyError(err), "error");
    }
  }

  return (
    <form
      aria-label="Nova meta ou cofrinho"
      onSubmit={(e) => void handleSubmit(e)}
      noValidate
      className="grid gap-3 rounded-lg border border-border bg-surface p-5 sm:grid-cols-2"
    >
      <Field label="Tipo" htmlFor="goal-kind">
        <select
          id="goal-kind"
          value={kind}
          onChange={(e) => setKind(e.target.value as "goal" | "piggy_bank")}
          className={FIELD_INPUT}
        >
          <option value="goal">Meta</option>
          <option value="piggy_bank">Cofrinho</option>
        </select>
      </Field>
      <Field label="Nome" htmlFor="goal-name" error={errors.name}>
        <input
          id="goal-name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          aria-invalid={errors.name ? true : undefined}
          aria-describedby={errors.name ? "goal-name-error" : undefined}
          className={FIELD_INPUT}
        />
      </Field>
      <Field label="Valor alvo" htmlFor="goal-target" error={errors.target}>
        <input
          id="goal-target"
          inputMode="decimal"
          value={target}
          onChange={(e) => setTarget(e.target.value)}
          aria-invalid={errors.target ? true : undefined}
          aria-describedby={errors.target ? "goal-target-error" : undefined}
          className={FIELD_INPUT}
        />
      </Field>
      <Field label="Prazo (opcional)" htmlFor="goal-deadline">
        <input
          id="goal-deadline"
          type="date"
          value={deadline}
          onChange={(e) => setDeadline(e.target.value)}
          className={FIELD_INPUT}
        />
      </Field>
      <Field label="Arredondamento virtual" htmlFor="goal-step">
        <select id="goal-step" value={step} onChange={(e) => setStep(e.target.value)} className={FIELD_INPUT}>
          {STEPS.map((s) => (
            <option key={s.value} value={s.value}>
              {s.label}
            </option>
          ))}
        </select>
      </Field>
      <div className="flex items-end gap-2">
        <Button type="submit" disabled={create.isPending}>
          {create.isPending ? "Criando…" : "Criar"}
        </Button>
        <Button variant="secondary" onClick={onDone} disabled={create.isPending}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}
