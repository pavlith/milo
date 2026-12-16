import { Configured, Complete } from "../../../../bindings/github.com/pavlith/milo/services/agent/workbench";
import { decodeReply, maxRequestBytes, type Completion } from "$lib/modules/agent/protocol";

export const agentAPI = {
    configured: () => Configured(),
    async complete(request: Completion, signal: AbortSignal) {
        const payload = JSON.stringify(request);
        if (new TextEncoder().encode(payload).length > maxRequestBytes) throw new Error("Agent history too large");
        signal.throwIfAborted();
        return decodeReply(await Complete(payload).cancelOn(signal), request.mode);
    },
};
