import { __DEVELOPMENT__ } from '../typings';
export default {
    info(...args: unknown[]) {
        if (__DEVELOPMENT__) console.info(...args);
    },
    error(...args: unknown[]) {
        console.error(...args);
    },
    warn(...args: unknown[]) {
        console.warn(...args);
    },
};
