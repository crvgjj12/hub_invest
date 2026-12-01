import { cn } from "@/lib/cn";

/** Estilo único para campos de texto, select e número. Alvo de toque de 44px no mobile. */
export const FIELD_INPUT = cn(
  "min-h-11 sm:min-h-9 w-full rounded-md border border-border-control bg-surface px-3 py-2 text-sm text-fg",
  "placeholder:text-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent",
);
