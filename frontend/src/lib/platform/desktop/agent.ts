import { Configured, LocalAPI, Complete, PollStream, ChatGPTAccounts, ChatGPTSignIn, ChatGPTSignOut, ChatGPTModels } from "../../../../bindings/github.com/pavlith/milo/services/agent/workbench";
import { maxRequestBytes, type Completion } from "$lib/modules/agent/protocol";

import { decodeCompletion } from "$lib/modules/agent/context-receipt";
import { followStream } from "$lib/modules/agent/stream";

export const agentAPI = {
    configured: () => Configured(),
    localAPI: LocalAPI,
    accounts: async () => JSON.parse(await ChatGPTAccounts()) as { clientId: string; email: string; connected: boolean }[],
    signIn: (clientID: string, signal: AbortSignal) => ChatGPTSignIn(clientID).cancelOn(signal),
    signOut: (clientID: string) => ChatGPTSignOut(clientID),
    models: async (clientID: string) => JSON.parse(await ChatGPTModels(clientID)) as { slug: string; display_name: string }[],
    async complete(request: Completion, signal: AbortSignal, onText: (text: string) => void) {
        const streamId = Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) => byte.toString(16).padStart(2, "0")).join("");
        const payload = JSON.stringify({ ...request, streamId });
        if (new TextEncoder().encode(payload).length > maxRequestBytes) throw new Error("Agent history too large");
        signal.throwIfAborted();
        const result = await followStream(
            Complete(payload).cancelOn(signal),
            () => PollStream(streamId).cancelOn(signal),
            signal,
            onText
        );
        signal.throwIfAborted();
        return decodeCompletion(result, request);
    },
};
