import { getCollection, type CollectionEntry } from "astro:content";

export type Stage = CollectionEntry<"stages">;
export type Module = { name: string; summary: string; stages: Stage[] };
export type Project = {
  id: string;
  entry: CollectionEntry<"challenges">;
  stages: Stage[];
  modules: Module[];
};

export const cap = (s: string) => s[0].toUpperCase() + s.slice(1);

// Every challenge with its stages in order, grouped into modules. Stages that
// name no module (or one the challenge doesn't list) go in a trailing "Stages" group.
export async function getProjects(): Promise<Project[]> {
  const [challenges, allStages] = await Promise.all([getCollection("challenges"), getCollection("stages")]);
  return challenges.map((entry) => {
    const id = entry.id.split("/")[0];
    const stages = allStages.filter((s) => s.id.startsWith(`${id}/`)).sort((a, b) => a.data.order - b.data.order);
    const modules: Module[] = entry.data.modules.map((m) => ({ ...m, stages: stages.filter((s) => s.data.module === m.name) }));
    const rest = stages.filter((s) => !modules.some((m) => m.stages.includes(s)));
    if (rest.length) modules.push({ name: "Stages", summary: "", stages: rest });
    return { id, entry, stages, modules: modules.filter((m) => m.stages.length) };
  });
}
