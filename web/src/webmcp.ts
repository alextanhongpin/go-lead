import { useEffect, useRef } from "react";

// WebMCP lets a page offer tools to an AI agent in the browser. The API is a
// draft (https://github.com/webmachinelearning/webmcp): the spec has
// window.toolManager, and Chromium 159 has document.modelContext behind a flag,
// with other names for the hints. This file is the only one that knows about
// the difference. Without either, nothing is registered.

export type Schema = Record<string, unknown>;

export type Tool = {
  /** 1 to 128 of A-Z a-z 0-9 _ - and . */
  name: string;
  title: string;
  description: string;
  /** What calling it does. An agent should ask the user before "consequential". */
  effect: "none" | "modifies" | "consequential";
  input: Schema;
  /** An object schema. `error` is added to its properties. */
  output: Schema;
  /**
   * The input comes from an agent and is not validated: treat it as untrusted.
   * If it throws, the agent gets the message as `{ error }`.
   */
  run: (input: Record<string, unknown>) => Promise<unknown>;
};

type Manager = { registerTool: (tool: object, options?: { signal: AbortSignal }) => Promise<undefined> | undefined };

export function toolManager(): Manager | undefined {
  const w = globalThis as { toolManager?: Manager; document?: { modelContext?: Manager } };
  return w.toolManager ?? w.document?.modelContext;
}

const withError = (output: Schema): Schema => ({
  ...output,
  properties: { ...(output.properties as object), error: { type: "string", description: "Why the call failed. Absent if it worked." } },
});

/** Offers the tools to agents until the returned function is called. */
export function registerTools(tools: Tool[], manager = toolManager()): () => void {
  const registration = new AbortController();
  const { signal } = registration;
  for (const tool of manager ? tools : []) {
    const texts = { title: tool.title, description: tool.description, inputSchema: tool.input, outputSchema: withError(tool.output) };
    const definition = {
      name: tool.name,
      signal,
      async execute(input: unknown, options?: { signal?: AbortSignal }) {
        signal.throwIfAborted();
        options?.signal?.throwIfAborted();
        try {
          const args = typeof input === "string" ? JSON.parse(input) : input;
          return await tool.run(args && typeof args === "object" ? (args as Record<string, unknown>) : {});
        } catch (e) {
          // Chromium replaces the message of an exception with "Tool execution
          // failed", and the agent needs it to correct itself.
          return { error: e instanceof Error ? e.message : String(e) };
        }
      },
      // The spec. Every tool can return text that other people wrote.
      naturalLanguageProperties: { ...texts, annotations: { effectHint: tool.effect, outputTrustHint: "untrusted", audienceHint: "user" } },
      // Chromium.
      ...texts,
      annotations: { readOnlyHint: tool.effect === "none", consequentialHint: tool.effect === "consequential", untrustedContentHint: true },
    };
    // The app works without its tools, so a failure is not worth more than this.
    const failed = (e: unknown) => signal.aborted || console.warn(`WebMCP: ${tool.name} was not registered:`, e);
    try {
      manager?.registerTool(definition, { signal })?.catch(failed);
    } catch (e) {
      failed(e);
    }
  }
  return () => registration.abort(new DOMException("The page no longer offers this tool", "AbortError"));
}

/**
 * Offers tools while the component is mounted. They are registered again only
 * when `key` changes; `run` always sees the latest render.
 */
export function useTools(key: string, tools: Tool[]) {
  const latest = useRef(tools);
  useEffect(() => {
    latest.current = tools;
  });
  useEffect(
    () => registerTools(latest.current.map((t, i) => ({ ...t, run: (input) => (latest.current[i] ?? t).run(input) }))),
    [key],
  );
}

/** The listed fields that the input has. */
export function pick(input: Record<string, unknown>, fields: string[]): Record<string, unknown> {
  return Object.fromEntries(fields.filter((f) => input[f] !== undefined && input[f] !== null).map((f) => [f, input[f]]));
}
