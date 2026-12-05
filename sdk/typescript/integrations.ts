export type Capability = { id: string; version: number };

export interface PluginIntegrations {
    available(capability: Capability, operation: string, signal?: AbortSignal): Promise<boolean>;
    call<T>(capability: Capability, operation: string, input: Record<string, unknown>, signal?: AbortSignal): Promise<T>;
    open(capability: Capability, operation: string, input: Record<string, unknown>, signal?: AbortSignal): Promise<boolean>;
}

export function pluginIntegrations(
    request: <T>(method: string, params: object, signal?: AbortSignal) => Promise<T>
): PluginIntegrations {
    return {
        available: ({ id, version }, operation, signal) =>
            request("integration.available", { id, version, operation }, signal),
        async call<T>({ id, version }: Capability, operation: string, input: Record<string, unknown>, signal?: AbortSignal) {
            return (await request<{ value: T }>("integration.call", { id, version, operation, input }, signal)).value;
        },
        async open({ id, version }, operation, input, signal) {
            return (await request<{ opened?: boolean }>("integration.call", { id, version, operation, input }, signal)).opened === true;
        },
    };
}
