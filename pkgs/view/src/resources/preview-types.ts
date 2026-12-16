export type PreviewField = { label: { en: string; ru: string }; value: string };
export type PreviewLoader = (address: string, signal?: AbortSignal) => Promise<PreviewField[]>;
