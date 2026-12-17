export type LiteralUnion<T extends U, U> = T | (U & Record<never, never>);
export type UniqueId = string | number;
export type HTMLElementProps = Pick<
    import('svelte/elements').HTMLAttributes<HTMLElement>,
    'title' | 'style' | 'class' | 'role'
>;
export const __DEVELOPMENT__ = import.meta.env.DEV;
