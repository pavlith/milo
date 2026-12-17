import type { Folder, Locale, Status } from "./client";

import { createTranslator } from "@milo-platform/plugin-ui/i18n";
import english from "../locale/en.json" with { type: "json" };
import russian from "../locale/ru.json" with { type: "json" };

export type Label = keyof typeof english;
export const translator = createTranslator(english, russian);
export type Translate = ReturnType<typeof translator>;

export const addressLabel = (t: Translate, address: string) => address || t("unknownSender");
export const folderLabel = (t: Translate, folder: Folder) =>
    folder.role ? t(folder.role) : folder.name === "INBOX" ? t("inbox") : folder.name;

export function dateFormatter(locale: Locale, compact = false) {
    const formatter = new Intl.DateTimeFormat(locale, { dateStyle: compact ? "short" : "medium", timeStyle: "short" });
    return (seconds: number) => (seconds ? formatter.format(seconds * 1000) : "");
}

const jobErrors: Readonly<Record<string, Label>> = {
    "invalid IMAP account settings": "invalidConnection",
    "IMAP account already exists": "duplicate",
    "IMAP account not found": "missing",
    "mail credentials unavailable": "storageUnavailable",
    "could not establish a verified TLS connection to the IMAP server": "tlsFailed",
    "IMAP sign-in failed": "loginFailed",
    "could not read a complete IMAP inbox snapshot": "snapshotFailed",
    "IMAP sync already running for this account": "alreadyRunning",
    "Mail operation timed out": "timedOut",
};

export function jobLabel(status: Status | undefined): Label {
    if (!status?.kind || !status.state) return "syncIdle";
    if (status.state === "running") return status.kind === "oauth" ? "oauthRunning" : status.kind === "sync" ? "syncRunning" : status.kind === "seen" ? "seenRunning" : status.kind === "favorite" ? "favoriteRunning" : status.kind === "move" ? "moveRunning" : status.kind === "hydrate" || status.kind === "attachment" ? "contentRunning" : status.kind === "send" ? "sendRunning" : status.kind === "smtp" ? "smtpRunning" : "saving";
    if (status.state === "cancelled") return "syncCancelled";
    if (status.state === "failed") {
        return (
            (status.errorKey && Object.hasOwn(english, status.errorKey) ? status.errorKey as Label : undefined) ??
            jobErrors[status.error ?? ""] ??
            ({
                sync: "syncFailed",
                add: "saveFailed",
                update: "connectionFailed",
                password: "passwordFailed",
                seen: "seenFailed",
                favorite: "favoriteFailed",
                move: "moveFailed",
                smtp: "smtpFailed",
                send: "sendFailed",
                hydrate: "contentFailed",
                attachment: "contentFailed",
                folder: "folderOperationFailed",
                oauth: "oauthFailed",
            }[status.kind] as Label)
        );
    }
    const completed = {
        sync: "syncDone",
        add: "accountSaved",
        update: "connectionSaved",
        password: "passwordSaved",
        seen: "seenDone",
        favorite: "favoriteDone",
        move: "moveDone",
        smtp: "smtpSaved",
        send: "sendDone",
        hydrate: "contentReady",
        attachment: "contentReady",
        folder: "folderChanged",
        oauth: "oauthConnected",
    } as const;
    return completed[status.kind];
}
