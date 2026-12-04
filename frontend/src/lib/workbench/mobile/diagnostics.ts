import { writable } from "svelte/store";
import { workbenchOwner } from "@milo-platform/workbench/actions/ids";
import type { MobileDiagnostics, RuntimeInfo } from "../../platform/types.ts";
import type { WorkbenchRuntime } from "@milo-platform/workbench/shared/runtime";

export const diagnosticsOwner = "milo.mobile.diagnostics";
export const diagnosticsId = diagnosticsOwner + ".runtime";
export const probeAction = diagnosticsOwner + ".probe";
export const eventAction = diagnosticsOwner + ".event";

type Status = "idle" | "testing" | "passed" | "failed";
type Check = { status: Status; error?: string };
type DiagnosticState = { connection: Check; event: Check; info?: RuntimeInfo };

export function registerMobileDiagnostics(
    { actions, contributions, lifetime }: WorkbenchRuntime,
    host: MobileDiagnostics
) {
    let state: DiagnosticState = { connection: { status: "idle" }, event: { status: "idle" } };
    const { subscribe, set } = writable(state);
    function update(patch: Partial<DiagnosticState>) {
        state = { ...state, ...patch };
        set(state);
    }

    async function run(check: "connection" | "event", signal: AbortSignal) {
        const previous = state[check];
        update({ [check]: { status: "testing" } });
        try {
            if (check === "connection") {
                const info = await host.probe(signal);
                if (!signal.aborted) update({ connection: { status: "passed" }, info });
            } else {
                await host.testEvent(signal);
                if (!signal.aborted) update({ event: { status: "passed" } });
            }
        } catch (error) {
            if (!signal.aborted) update({ [check]: { status: "failed", error: String(error) } });
        } finally {
            if (signal.aborted && !lifetime.signal.aborted) update({ [check]: previous });
        }
    }

    contributions.activate(diagnosticsOwner, (add) => {
        add(
            "action",
            { id: probeAction, title: "mobile.diagnostics.probe", delegates: [workbenchOwner] },
            {
                enabled: () => state.connection.status !== "testing",
                run: (_args, signal) => run("connection", signal),
            }
        );
        add(
            "action",
            { id: eventAction, title: "mobile.diagnostics.testEvent", delegates: [workbenchOwner] },
            {
                enabled: () => state.event.status !== "testing",
                run: (_args, signal) => run("event", signal),
            }
        );
    });

    return {
        subscribe,
        invoke: (id: typeof probeAction | typeof eventAction) =>
            actions.invoke({ id }, diagnosticsOwner, {
                signal: lifetime.signal,
            }),
    };
}
