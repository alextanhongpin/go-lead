import { afterEach, describe, expect, it, vi } from "vitest";
import { ownerTools, visitorTools } from "./agent-tools";
import type { PublicForm } from "./api/client";
import { registerTools, type Tool } from "./webmcp";

const tool = (run: Tool["run"] = async () => 1): Tool => ({ name: "t", title: "T", description: "d", effect: "consequential", input: {}, output: {}, run });

type Definition = { signal: AbortSignal; execute: (input: unknown) => Promise<unknown>; [key: string]: unknown };

function register(t: Tool) {
  const definitions: Definition[] = [];
  const stop = registerTools([t], { registerTool: async (d) => void definitions.push(d as Definition) });
  return { definition: definitions[0]!, stop };
}

afterEach(() => vi.unstubAllGlobals());

describe("registerTools", () => {
  it("does nothing in a browser without WebMCP", () => {
    expect(() => registerTools([tool()])()).not.toThrow();
  });

  it("describes the tool for the spec and for Chromium", () => {
    const { definition } = register(tool());
    expect(definition).toMatchObject({
      description: "d",
      annotations: { readOnlyHint: false, consequentialHint: true, untrustedContentHint: true },
      naturalLanguageProperties: { description: "d", annotations: { effectHint: "consequential", outputTrustHint: "untrusted" } },
    });
  });

  it("accepts input as an object or as JSON, and refuses to run once stopped", async () => {
    const run = vi.fn(async (input: Record<string, unknown>) => input);
    const { definition, stop } = register(tool(run));
    expect(await definition.execute({ a: 1 })).toEqual({ a: 1 });
    expect(await definition.execute('{"a":1}')).toEqual({ a: 1 });
    stop();
    expect(definition.signal.aborted).toBe(true);
    await expect(definition.execute({})).rejects.toThrow();
    expect(run).toHaveBeenCalledTimes(2);
  });

  it("returns the message of a failure, which Chromium would hide", async () => {
    const { definition } = register(tool(() => Promise.reject(new Error("Lead not found"))));
    expect(await definition.execute({})).toEqual({ error: "Lead not found" });
    expect(await definition.execute("{")).toHaveProperty("error");
  });

  it("survives a browser that refuses the tool", async () => {
    const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
    registerTools([tool()], { registerTool: () => Promise.reject(new Error("no")) });
    registerTools([tool()], {
      registerTool: () => {
        throw new Error("no");
      },
    });
    await Promise.resolve();
    expect(warn).toHaveBeenCalledTimes(2);
    warn.mockRestore();
  });
});

describe("ownerTools", () => {
  function setup(...answers: { status?: number; body: unknown }[]) {
    const fetch = vi.fn(async (_url: string, _init?: RequestInit) => {
      const { status = 200, body } = answers.shift()!;
      return new Response(JSON.stringify(body), { status });
    });
    vi.stubGlobal("fetch", fetch);
    vi.stubGlobal("localStorage", { getItem: () => "token" });
    const changed = vi.fn();
    const tools = ownerTools({ changed, show: vi.fn() });
    const call = (name: string, input: Record<string, unknown>) => tools.find((t) => t.name === name)!.run(input);
    return { fetch, changed, call, tools };
  }

  it("never offers to delete, export or publish", () => {
    expect(setup().tools.map((t) => t.name)).toEqual([
      "find_leads", "get_lead", "get_pipeline_summary", "list_forms", "show_lead", "add_lead", "update_lead", "log_activity",
    ]);
  });

  it("rejects an id that is not a lead's", async () => {
    const { call, fetch } = setup();
    for (const lead_id of [undefined, "1/../../me", 0, 1.5]) await expect(call("update_lead", { lead_id })).rejects.toThrow("lead_id");
    expect(fetch).not.toHaveBeenCalled();
  });

  it("sends only known fields and tells the user", async () => {
    const { call, fetch, changed } = setup({ body: { data: { id: 1, name: "Ada" } } });
    await call("update_lead", { lead_id: 1, status: "won", owner_id: 9 });
    expect(fetch.mock.calls[0]![1]!.body).toBe('{"status":"won"}');
    expect(changed).toHaveBeenCalledWith("Agent changed Ada");
  });

  it("says that the entry exists when only the follow-up fails", async () => {
    const { call, changed } = setup({ body: { data: {} } }, { status: 400, body: { error: { code: "x", message: "Bad date" } } });
    await expect(call("log_activity", { lead_id: 1, kind: "call", follow_up_on: "soon" })).rejects.toThrow(/do not log it again.*Bad date/);
    expect(changed).toHaveBeenCalledOnce();
  });
});

describe("visitorTools", () => {
  const form = { services: ["AI chatbot"], thanks: "Ta", ask_company: false, ask_title: false, ask_phone: false, ask_message: true } as PublicForm;

  it("asks for what the form asks for and drops the rest", async () => {
    const submit = vi.fn(async () => {});
    const [t] = visitorTools(form, submit);
    expect(t!.name).toBe("request_service");
    await expect(t!.run({ email: "ada@x.example" })).rejects.toThrow("Required: service, name");
    const wanted = { service: "AI chatbot", name: "Ada", email: "ada@x.example" };
    expect(await t!.run({ ...wanted, phone: "1", fax: "x" })).toEqual({ message: "Ta" });
    expect(submit).toHaveBeenCalledExactlyOnceWith(wanted);
  });

  it("has another name without services", () => {
    expect(visitorTools({ ...form, services: [] }, async () => {})[0]!.name).toBe("send_form");
  });
});
