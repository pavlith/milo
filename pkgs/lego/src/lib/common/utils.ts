import type { UniqueId } from './types';
import { normalizeFlatObject } from './objects';
export { flatObject, normalizeFlatObject } from './objects';
export function normalizeFlattedObject(target: object) {
    return normalizeFlatObject<Record<string, unknown>>(JSON.stringify(target));
}
export const searchById = (id: UniqueId) => (item: { id: UniqueId }) => item.id === id;
export function cloneInstance<T extends object>(origin: T): T {
    return Object.create(Object.getPrototypeOf(origin), Object.getOwnPropertyDescriptors(origin));
}
export function mergeFunctions<A extends unknown[]>(
    ...funcs: (((...args: A) => unknown) | undefined | null)[]
) {
    return (...args: A) => {
        for (const fn of funcs) fn?.(...args);
    };
}
export function randomId() {
    return Date.now() + Math.round(Math.random() * 1000);
}
export function mergeObjects<T = Record<string, unknown>>(source: object, target: object): T {
    const result = source as Record<string, unknown>;
    for (const [key, value] of Object.entries(target)) {
        if (['__proto__', 'constructor', 'prototype'].includes(key)) continue;
        const old = result[key];
        if (
            old &&
            typeof old === 'object' &&
            !Array.isArray(old) &&
            value &&
            typeof value === 'object' &&
            !Array.isArray(value)
        )
            mergeObjects(old, value);
        else result[key] = value;
    }
    return source as T;
}
export function colorLightOrDark(color: string) {
    // Variables for red, green, blue values
    let r: number;
    let g: number;
    let b: number;

    // Check the format of the color, HEX or RGB?
    if (color.match(/^rgb/)) {
        // If RGB --> store the red, green, blue values in separate variables
        const matchArray =
            color.match(/^rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*(\d+(?:\.\d+)?))?\)$/) || [];
        r = +matchArray[1];
        g = +matchArray[2];
        b = +matchArray[3];
    } else {
        // If hex --> Convert it to RGB
        let rgbNum = +('0x' + color.slice(1, 7));
        if (color.length < 5) {
            rgbNum = +('0x' + color.slice(1).replace(/./g, '$&$&').slice(0, 6));
        }
        r = rgbNum >> 16;
        g = (rgbNum >> 8) & 255;
        b = rgbNum & 255;
    }

    // HSP (Highly Sensitive Poo) equation from http://alienryderflex.com/hsp.html
    const hsp = Math.sqrt(0.299 * (r * r) + 0.587 * (g * g) + 0.114 * (b * b));

    // Using the HSP value, determine whether the color is light or dark
    if (hsp > 127.5) {
        return 'light';
    }
    return 'dark';
}
