export type ModalSize = "sm" | "md" | "lg";

// Keep the same width cap above and below the Dialog primitive's sm breakpoint.
export const modalWidths: Record<ModalSize, string> = {
    sm: "max-w-[min(28rem,calc(100vw-2rem))] sm:max-w-[min(28rem,calc(100vw-2rem))]",
    md: "max-w-[min(42rem,calc(100vw-2rem))] sm:max-w-[min(42rem,calc(100vw-2rem))]",
    lg: "max-w-[min(60rem,calc(100vw-2rem))] sm:max-w-[min(60rem,calc(100vw-2rem))]",
};
