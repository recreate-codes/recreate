export type Attempt = { project_id: string; challenge: string; current_stage: number; updated_at: number; finished_at: number | null };
type Completion = { slug: string; at: number };

// An attempt as the site shows it. A challenge can lose stages, so this leaves
// out what isn't there anymore. Someone who was past the last stage that's left
// has passed them all.
export function withStages(a: Attempt, completed: Completion[], stages?: { slug: string }[]) {
  if (!stages) return { ...a, completed };
  const past = a.current_stage > stages.length;
  return {
    ...a,
    current_stage: past ? stages.length : a.current_stage,
    finished_at: a.finished_at ?? (past ? a.updated_at : null),
    completed: completed.filter((c) => stages.some((s) => s.slug === c.slug)),
  };
}
