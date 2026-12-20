import type { APIRoute } from "astro";
import { getProjects } from "../lib/projects";

// Every challenge's stages in order. The Worker reads this to turn "passed
// stage 8" into the stages it completes, so it always matches the deployed pages.
export const GET: APIRoute = async () => {
  const out: Record<string, { title: string; stages: { slug: string; title: string; order: number }[] }> = {};
  for (const p of await getProjects()) {
    out[p.id] = {
      title: p.entry.data.system ? `Build ${p.entry.data.system}` : p.entry.data.title,
      stages: p.stages.map((s) => ({ slug: s.data.slug, title: s.data.title, order: s.data.order })),
    };
  }
  return new Response(JSON.stringify(out), { headers: { "content-type": "application/json" } });
};
