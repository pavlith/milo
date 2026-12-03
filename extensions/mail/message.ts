export interface MessageSummary {
    ID: number;
    FolderID: string;
    Subject: string;
    From: string;
    Unread: boolean;
}

export interface Message extends MessageSummary {
    TextBody: string;
}

export function openMessageAction({ FolderID, ID }: MessageSummary) {
    return { id: "pavlith.mail.open-message", args: { resource: JSON.stringify([FolderID, ID]) } };
}

export function messageQuery(resource: string | undefined) {
    const ref: unknown = JSON.parse(resource ?? "null");
    if (
        !Array.isArray(ref) || ref.length !== 2 || typeof ref[0] !== "string" || !ref[0] ||
        typeof ref[1] !== "number" || !Number.isSafeInteger(ref[1]) || ref[1] < 1
    ) {
        throw new Error("Invalid message reference");
    }
    return { folderId: ref[0], id: ref[1] };
}
