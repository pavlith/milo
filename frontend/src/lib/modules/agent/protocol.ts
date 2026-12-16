export type ToolName = "search_workspace" | "open_result" | "run_action";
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
export type Completion = { messages: readonly Message[]; agent: boolean; actions?: readonly ActionInfo[] };

export const agentOwner = "milo.agent";
export const maxMessages = 64;
export const maxRequestBytes = 128 * 1024;
export const maxToolSteps = 6;
export const maxSearchResults = 12;

export function decodeReply(raw: string): Message {
    const value = JSON.parse(raw) as Message;
    if (!value || value.role !== "assistant" || value.tool_call_id !== undefined || typeof value.content !== "string" ||
        value.content.length > 16000 || (value.tool_calls !== undefined &&
            (!Array.isArray(value.tool_calls) || value.tool_calls.length !== 1)) ||
        (value.tool_calls && !validCall(value.tool_calls[0])) ||
        (!value.tool_calls && !value.content.trim())) throw new Error("Invalid assistant reply");
    return value;
}

function validCall(value: unknown): value is ToolCall {
    if (!value || typeof value !== "object") return false;
    const call = value as ToolCall;
    return typeof call.id === "string" && !!call.id && call.id.length <= 200 && call.type === "function" &&
        !!call.function && ["search_workspace", "open_result", "run_action"].includes(call.function.name) &&
        typeof call.function.arguments === "string" && call.function.arguments.length <= 8192;
}

export function toolResult(call: ToolCall, content: unknown): Message {
    return { role: "tool", tool_call_id: call.id, content: JSON.stringify(content) };
}
