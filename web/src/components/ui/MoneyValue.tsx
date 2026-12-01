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
    /* aria-label em <span> sem papel nao e' permitido e o leitor pode ignorar.
       O simbolo e' decorativo (aria-hidden) e o texto vai em sr-only. */
    return (
      <span className={cn("tabular-nums select-none tracking-wider", className)}>
        <span aria-hidden="true">R$&nbsp;•••••</span>
        <span className="sr-only">Valor oculto pelo modo discreto</span>
      </span>
    );
  }

  return <span className={cn("tabular-nums", className)}>{formatBRL(cents)}</span>;
}

