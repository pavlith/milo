export type Mode = "ask" | "plan" | "agent";
export type ToolName = "get_data_schema" | "get_data_record" | "search_workspace" | "get_resource_context" | "get_resource_content" | "open_result" | "run_action" | "publish_plan";
export type Plan = { title: string; summary: string; steps: string[] };

export function allowsTool(mode: Mode, name: ToolName): boolean {
    if (mode !== "ask" && mode !== "plan" && mode !== "agent") return false;
    return name === "get_data_schema" || name === "get_data_record" || name === "search_workspace" || name === "get_resource_context" || name === "get_resource_content" || (mode === "plan" && name === "publish_plan") ||
        (mode === "agent" && (name === "open_result" || name === "run_action"));
}

const encoder = new TextEncoder();
function boundedText(value: unknown, limit: number, allowEmpty = false): value is string {
    return typeof value === "string" && (allowEmpty || !!value.trim()) && encoder.encode(value).length <= limit;
}

export function parsePlan(raw: string): Plan | undefined {
    try {
        const value: unknown = JSON.parse(raw);
        if (!value || typeof value !== "object" || Array.isArray(value)) return;
        const plan = value as Plan;
        if (Object.keys(plan).length !== 3 || !Object.hasOwn(plan, "title") || !Object.hasOwn(plan, "summary") ||
            !Object.hasOwn(plan, "steps") || !boundedText(plan.title, 240) || !boundedText(plan.summary, 800, true) ||
            !Array.isArray(plan.steps) || plan.steps.length < 1 || plan.steps.length > 8 ||
            !plan.steps.every((step) => boundedText(step, 360))) return;
        return { title: plan.title, summary: plan.summary, steps: [...plan.steps] };
    } catch { return; }
}
export type ToolCall = {
    id: string;
    type: "function";
    function: { name: ToolName; arguments: string };
};
export type Message = {
    role: "user" | "assistant" | "tool";
    content: string;
    tool_calls?: ToolCall[];
    tool_call_id?: string;
};
export type ActionInfo = { id: string; title: string; description?: string };
export type ProviderSelection = { provider: "api" | "chatgpt"; account?: string; model?: string };
export type ResourceContextSelection = {
    callId: string; handle: string; content?: true;
    scope: readonly { handle: string; address: string }[];
};
export type ResourceContextApproval = ResourceContextSelection & {
    relations: boolean; approvalId: string; approvedAt: number; recipient: ProviderSelection;
};
export type Completion = { messages: readonly Message[]; mode: Mode; actions?: readonly ActionInfo[];
    resourceContext?: ResourceContextApproval; requireLocal?: boolean } & ProviderSelection;

export const agentOwner = "milo.agent";
export const maxMessages = 64;
export const maxRequestBytes = 128 * 1024;
export const maxToolSteps = 6;
export const maxSearchResults = 12;

export function decodeReply(raw: string, mode: Mode): Message {
    const value = JSON.parse(raw) as Message;
    if (!value || value.role !== "assistant" || value.tool_call_id !== undefined || typeof value.content !== "string" ||
        value.content.length > 16000 || (value.tool_calls !== undefined &&
            (!Array.isArray(value.tool_calls) || value.tool_calls.length !== 1)) ||
        (value.tool_calls && (!validCall(value.tool_calls[0]) || !allowsTool(mode, value.tool_calls[0].function.name))) ||
        (!value.tool_calls && !value.content.trim())) throw new Error("Invalid assistant reply");
    return value;
}

function validCall(value: unknown): value is ToolCall {
    if (!value || typeof value !== "object") return false;
    const call = value as ToolCall;
    return typeof call.id === "string" && !!call.id && call.id.length <= 200 && call.type === "function" &&
        !!call.function && ["get_data_schema", "get_data_record", "search_workspace", "get_resource_context", "get_resource_content", "open_result", "run_action", "publish_plan"].includes(call.function.name) &&
        typeof call.function.arguments === "string" && call.function.arguments.length <= 8192 &&
        (call.function.name !== "publish_plan" || !!parsePlan(call.function.arguments));
}

export function toolResult(call: ToolCall, content: unknown): Message {
    return { role: "tool", tool_call_id: call.id, content: JSON.stringify(content) };
}
