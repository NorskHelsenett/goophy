/**
 * Goophy provider for pi. Written by `goophy configure pi`; rerun it to update.
 *
 * Lists the chat models the local goophy serves (it forwards to the NHN LLM
 * gateway), skipping embedding and reranker models. The gateway's models.dev
 * list gives limits, image input and the reasoning efforts each model takes;
 * other upstreams fall back to /v1/models. When goophy is not running at
 * startup, a short static list is used so pi still starts.
 */
import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";

const BASE_URL = "{{BASE_URL}}";
const MODELS_URL = `${BASE_URL}/models`;
const MODELS_DEV_URL = `${BASE_URL.replace(/\/v1$/, "")}/api/models-dev/api.json`;

// Listed first so it is pi's default even when goophy's list omits it.
const DEFAULT_MODEL = "{{DEFAULT_MODEL}}";

// Output caps that win over the gateway's. Others get the gateway's or outputCap().
const MAX_TOKENS: Record<string, number> = { "nhn-coder": 131072 };

// Used only when goophy cannot be reached at startup.
const FALLBACK: GatewayModel[] = [{ id: "nhn-coder", max_model_len: 262144 }, { id: "nhn-medium" }, { id: "nhn-large" }];

interface GatewayModel {
  id: string;
  name?: string;
  max_model_len?: number;
  max_tokens?: number;
  images?: boolean;
  // pi levels the model takes as reasoning efforts; absent when none.
  efforts?: string[];
}

// One model in models.dev's api.json.
interface ModelsDevModel {
  id?: string;
  name?: string;
  attachment?: boolean;
  reasoning?: boolean;
  reasoning_options?: { type?: string; values?: unknown }[];
  limit?: { context?: number; output?: number };
}

// pi's thinking levels other than "off". Sent as reasoning_effort.
const LEVELS = ["minimal", "low", "medium", "high", "xhigh"] as const;

// Maps each pi level the model does not take to null, so pi offers only the
// efforts the gateway lists for it. "off" stays unmapped: pi then sends no
// reasoning_effort and the model thinks as it does by default, since not
// every model takes reasoning_effort "none".
function levelMap(efforts: string[]) {
  return Object.fromEntries(LEVELS.map((l) => [l, efforts.includes(l) ? l : null]));
}

// The pi levels among a models.dev effort list, or undefined when it names
// none, so a list of only other names (or not a list) leaves thinking off.
function piEfforts(m: ModelsDevModel): string[] | undefined {
  if (!m.reasoning || !Array.isArray(m.reasoning_options)) return undefined;
  const values = m.reasoning_options.find((o) => o?.type === "effort")?.values;
  if (!Array.isArray(values)) return undefined;
  const efforts = LEVELS.filter((l) => values.includes(l));
  return efforts.length ? efforts : undefined;
}

// A quarter of the context, at most 32k, so long prompts still fit.
function outputCap(contextWindow: number) {
  return Math.min(Math.floor(contextWindow / 4), 32768);
}

function toModel(m: GatewayModel) {
  const contextWindow = m.max_model_len ?? 131072;
  return {
    id: m.id,
    name: m.name || m.id,
    // Without a list of efforts pi would offer levels the model may refuse.
    reasoning: !!m.efforts?.length,
    ...(m.efforts?.length ? { thinkingLevelMap: levelMap(m.efforts) } : {}),
    input: (m.images ? ["text", "image"] : ["text"]) as ("text" | "image")[],
    cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 },
    contextWindow,
    maxTokens: MAX_TOKENS[m.id] ?? m.max_tokens ?? outputCap(contextWindow),
  };
}

function isChatModel(id: string) {
  return !/(embedding|reranker|embed-)/i.test(id);
}

async function fetchModels(signal: AbortSignal): Promise<GatewayModel[]> {
  try {
    return await fetchModelsDev(signal);
  } catch {
    signal.throwIfAborted();
    return await fetchV1Models(signal);
  }
}

async function fetchModelsDev(signal: AbortSignal): Promise<GatewayModel[]> {
  const res = await fetch(MODELS_DEV_URL, {
    signal: AbortSignal.any([signal, AbortSignal.timeout(5000)]),
  });
  if (!res.ok) throw new Error(`GET /api/models-dev/api.json -> ${res.status}`);
  const json = (await res.json()) as Record<string, { models?: Record<string, ModelsDevModel> }>;
  const models: GatewayModel[] = [];
  for (const provider of Object.values(json)) {
    for (const [key, m] of Object.entries(provider.models ?? {})) {
      const id = m.id || key;
      if (!isChatModel(id)) continue;
      models.push({
        id,
        name: m.name,
        max_model_len: m.limit?.context || undefined,
        max_tokens: m.limit?.output || undefined,
        images: m.attachment === true,
        efforts: piEfforts(m),
      });
    }
  }
  if (models.length === 0) throw new Error("the models.dev list has no chat models");
  return models.sort((a, b) => a.id.localeCompare(b.id));
}

async function fetchV1Models(signal: AbortSignal): Promise<GatewayModel[]> {
  const res = await fetch(MODELS_URL, {
    signal: AbortSignal.any([signal, AbortSignal.timeout(5000)]),
  });
  if (!res.ok) throw new Error(`GET /v1/models -> ${res.status}`);
  const json = (await res.json()) as { data: GatewayModel[] };
  const models = json.data.filter((m) => isChatModel(m.id));
  if (models.length === 0) throw new Error("goophy listed no chat models");
  return models;
}

// Returns a new list with the default model first, adding it if missing.
function pinDefault(models: GatewayModel[]): GatewayModel[] {
  const def = models.find((m) => m.id === DEFAULT_MODEL) ?? { id: DEFAULT_MODEL };
  return [def, ...models.filter((m) => m.id !== DEFAULT_MODEL)];
}

export default async function (pi: ExtensionAPI) {
  // pi calls refreshModels only on a catalog refresh, not at startup, so the
  // factory supplies the startup list itself.
  let startup: GatewayModel[];
  try {
    startup = await fetchModels(new AbortController().signal);
  } catch (err) {
    console.warn(`goophy: could not list models (${(err as Error).message}); using a default list`);
    startup = FALLBACK;
  }

  pi.registerProvider("goophy", {
    name: "Goophy (NHN gateway)",
    baseUrl: BASE_URL,
    apiKey: "goophy",
    api: "openai-completions",
    models: pinDefault(startup).map(toModel),
    // pi replaces the list with what this returns, so a failed or cancelled
    // refresh throws instead of swapping the live list for the fallback.
    async refreshModels({ signal }) {
      const models = await fetchModels(signal);
      signal.throwIfAborted();
      return pinDefault(models).map(toModel);
    },
  });
}
