import { useState, type KeyboardEvent } from "react";
import { X } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { normalizeTag } from "./splits";

export const MAX_TAGS = 10;
export const MAX_TAG_LENGTH = 30;

export function TagsInput({
  tags,
  onChange,
  error,
}: {
  tags: string[];
  onChange: (tags: string[]) => void;
  error?: string | undefined;
}) {
  const [draft, setDraft] = useState("");
  const [localError, setLocalError] = useState<string | null>(null);

  function add() {
    const name = normalizeTag(draft);
    if (name === "") return;
    if (name.length > MAX_TAG_LENGTH) {
      setLocalError(`Use até ${MAX_TAG_LENGTH} caracteres por tag.`);
      return;
    }
    if (tags.includes(name)) {
      setLocalError("Essa tag já foi adicionada.");
      return;
    }
    if (tags.length >= MAX_TAGS) {
      setLocalError(`Use no máximo ${MAX_TAGS} tags.`);
      return;
    }
    setLocalError(null);
    onChange([...tags, name]);
    setDraft("");
  }

  function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === "Enter") {
      event.preventDefault();
      add();
    }
  }

  const shown = localError ?? error;
  return (
    <div className="flex flex-col gap-1">
      <label htmlFor="tx-tags" className="text-sm font-medium">
        Tags
      </label>
      <div className="flex gap-2">
        <input
          id="tx-tags"
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={onKeyDown}
          aria-invalid={shown ? true : undefined}
          aria-describedby={`tx-tags-hint${shown ? " tx-tags-error" : ""}`}
          className={FIELD_INPUT}
        />
        <Button variant="secondary" onClick={add}>
          Adicionar tag
        </Button>
      </div>
      <p id="tx-tags-hint" className="text-xs text-muted">
        Enter adiciona. Até {MAX_TAGS} tags de {MAX_TAG_LENGTH} caracteres.
      </p>
      {shown && (
        <p id="tx-tags-error" className="text-sm text-destructive">
          {shown}
        </p>
      )}
      <ul aria-label="Tags do lançamento" className="flex flex-wrap gap-2">
        {tags.map((tag) => (
          <li
            key={tag}
            className="flex items-center gap-1 rounded-full border border-border bg-surface-elevated pl-3 text-sm"
          >
            <span>{tag}</span>
            <button
              type="button"
              aria-label={`Remover tag ${tag}`}
              onClick={() => onChange(tags.filter((t) => t !== tag))}
              className="flex min-h-11 min-w-11 items-center justify-center rounded-full sm:min-h-8 sm:min-w-8 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
            >
              <X className="h-3.5 w-3.5" aria-hidden="true" />
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
