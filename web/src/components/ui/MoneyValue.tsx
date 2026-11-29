import { useDiscreteMode } from "@/contexts/discreteMode";
import { cn } from "@/lib/cn";
import { formatBRL } from "@/lib/money";

export interface MoneyValueProps {
  cents: number;
  className?: string;
}

export function MoneyValue({ cents, className }: MoneyValueProps) {
  const { isDiscrete } = useDiscreteMode();

  if (isDiscrete) {
    return (
      <span
        className={cn("tabular-nums select-none tracking-wider", className)}
        aria-label="Valor oculto pelo modo discreto"
      >
        R$&nbsp;•••••
      </span>
    );
  }

  return <span className={cn("tabular-nums", className)}>{formatBRL(cents)}</span>;
}

