import { defineCollection } from "astro:content";
import { glob } from "astro/loaders";
import { z } from "astro/zod";

// Ids are file paths like "kv/stages/01-open-the-door", so pages can tell
// which challenge an entry belongs to.
const byPath = ({ entry }: { entry: string }) => entry.replace(/\.mdx$/, "");

// Challenge content lives at the repo root, next to each challenge's tester.
const challenges = defineCollection({
  loader: glob({ pattern: "*/challenge.mdx", base: "../challenges", generateId: byPath }),
  schema: z.object({
    title: z.string(),
    summary: z.string(),
    difficulty: z.enum(["easy", "medium", "hard"]),
    languages: z.array(z.string()),
    // Shown on the home page as "Build <system>" with <kind> under it.
    system: z.string().optional(),
    kind: z.string().optional(),
    // A key of src/data/icons.ts.
    icon: z.string().optional(),
    // Groups of stages, in order. Each stage names its module.
    modules: z.array(z.object({ name: z.string(), summary: z.string() })).default([]),
  }),
});

const stages = defineCollection({
  loader: glob({ pattern: "*/stages/*.mdx", base: "../challenges", generateId: byPath }),
  schema: z.object({
    title: z.string(),
    order: z.number(),
    slug: z.string(),
    module: z.string().optional(),
    difficulty: z.enum(["easy", "medium", "hard"]).default("medium"),
  }),
});

export const collections = { challenges, stages };
