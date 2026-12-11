function pad(n: number): string {
  return String(n).padStart(2, "0");
}

/** Data local de hoje no formato YYYY-MM-DD. */
export function todayISO(now: Date = new Date()): string {
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

/** Competência (YYYY-MM) do mês local de hoje. */
export function currentCompetencia(now: Date = new Date()): string {
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}`;
}
