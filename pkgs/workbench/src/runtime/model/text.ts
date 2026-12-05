export type LocalizedText = Readonly<{ en: string; ru?: string }>;
export type DisplayText = string | LocalizedText;
export type Translate = (text: DisplayText, ...args: (string | number)[]) => string;
