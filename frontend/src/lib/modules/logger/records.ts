import type { Locale } from "../../i18n.ts";
import type {
    Change,
    Level,
    Record,
    Snapshot,
} from "../../../../bindings/github.com/pavlith/milo/services/logger/models";

export const levels = ["debug", "info", "warn", "error"] as const;
export type LogLevel = (typeof levels)[number] | "";

export function applyLogChange(snapshot: Snapshot, change: Change): Snapshot {
    const previous = snapshot.records ?? [];
    const records = change.cleared
        ? []
        : change.evicted
          ? previous[0]?.id === change.evicted
              ? previous.slice(1)
              : previous.filter(({ id }) => id !== change.evicted)
          : previous.slice();
    if (change.added) records.push(change.added);
    return { revision: change.revision, records };
}

const serializedFields = new WeakMap<Record, string>();
const searchableText = new WeakMap<Record, string>();

export function logTimeFormatter(locale: Locale) {
    const timestamp = new Intl.DateTimeFormat(locale, {
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
        fractionalSecondDigits: 3,
        hourCycle: "h23",
    });
    const displayTimes = new WeakMap<Record, string>();
    return (record: Record) => {
        let time = displayTimes.get(record);
        if (time === undefined) {
            time = timestamp.format(new Date(record.time));
            displayTimes.set(record, time);
        }
        return time;
    };
}

export function fieldsText(record: Record) {
    let text = serializedFields.get(record);
    if (text === undefined) {
        text = record.fields && Object.keys(record.fields).length ? JSON.stringify(record.fields) : "";
        serializedFields.set(record, text);
    }
    return text;
}

function logSearchText(record: Record) {
    let text = searchableText.get(record);
    if (text === undefined) {
        text = `${record.message} ${record.owner} ${fieldsText(record)}`.toLowerCase();
        searchableText.set(record, text);
    }
    return text;
}

export function filterLogs(records: readonly Record[], level: LogLevel, owner: string, query: string) {
    const text = query.trim().toLowerCase();
    if (!level && !owner && !text) return records;
    const minimum = levels.indexOf(level as Exclude<LogLevel, "">);
    return records.filter(
        (record) =>
            (!level || levels.indexOf(record.level as Exclude<LogLevel, "">) >= minimum) &&
            (!owner || record.owner === owner) &&
            (!text || logSearchText(record).includes(text))
    );
}

export function copyText(records: readonly Record[], selected: ReadonlySet<number>) {
    const visibleSelection = selected.size ? records.filter(({ id }) => selected.has(id)) : [];
    return (visibleSelection.length ? visibleSelection : records)
        .map((record) =>
            [record.time, record.level.toUpperCase(), record.owner, record.message, fieldsText(record)]
                .filter(Boolean)
                .join(" ")
        )
        .join("\n");
}

export function atLogBottom({
    scrollTop,
    scrollHeight,
    clientHeight,
}: Pick<HTMLElement, "scrollTop" | "scrollHeight" | "clientHeight">) {
    return scrollHeight - clientHeight - scrollTop <= 2;
}

export function severityClass(level: Level) {
    switch (level) {
        case "warn":
            return "bg-amber-500/10 text-amber-700 dark:text-amber-400";
        case "error":
            return "bg-destructive/10 text-destructive";
        case "debug":
            return "bg-muted text-muted-foreground";
        default:
            return "bg-secondary text-secondary-foreground";
    }
}
