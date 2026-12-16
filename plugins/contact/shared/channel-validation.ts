import type { Channel } from "./client";

const email = /^[^\s@]+@[^\s@]+$/;
const encoder = new TextEncoder();

export function channelKey({ kind, value }: Channel): string {
    const trimmed = value.trim();
    const normalized = kind === "phone" ? trimmed.replace(/\D/g, "") : trimmed.toLowerCase();
    return kind + ":" + normalized;
}

export function channelError(channel: Channel, channels: readonly Channel[]): "empty" | "invalid" | "duplicate" | undefined {
    const value = channel.value.trim();
    if (!value) return "empty";
    if (encoder.encode(value).length > 192 || /[\x00-\x08\x0b-\x1f\x7f-\x9f]/.test(value) ||
        (channel.kind === "email" && !email.test(value)) ||
        (channel.kind === "phone" && !value.replace(/\D/g, ""))) return "invalid";
    const key = channelKey(channel);
    if (channels.some((other) => other !== channel && other.value.trim() && channelKey(other) === key)) return "duplicate";
    return undefined;
}

export function validChannels(channels: readonly Channel[]): boolean {
    return channels.every((channel) => !channel.value.trim() || !channelError(channel, channels));
}
