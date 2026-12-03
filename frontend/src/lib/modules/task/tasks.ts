import type { Change, Snapshot, Task } from "../../../../bindings/github.com/pavlith/milo/services/task/models";

export function applyTaskChange(snapshot: Snapshot, { revision, task, evicted }: Change): Snapshot {
    const active = (snapshot.active ?? []).filter(({ run }) => run !== task.run);
    const completed = (snapshot.completed ?? []).filter(({ run }) => run !== evicted && run !== task.run);
    if (task.status === "running") {
        active.push(task);
        active.sort((a, b) => a.run - b.run);
    } else completed.push(task);
    return { revision, active, completed };
}

export function aggregateProgress(active: readonly Task[]) {
    if (!active.length || active.some(({ progress }) => progress == null)) return undefined;
    return active.reduce((sum, { progress }) => sum + (progress ?? 0), 0) / active.length;
}

export const percent = (progress: number) => Math.round(progress * 100);

export function taskElapsed(item: Pick<Task, "started" | "completed">, now = Date.now()) {
    const elapsed = Math.floor(((item.completed ? Date.parse(item.completed) : now) - Date.parse(item.started)) / 1000);
    if (!Number.isFinite(elapsed)) return "";
    const seconds = Math.max(0, elapsed);
    const minutes = Math.floor(seconds / 60);
    const tail = String(seconds % 60).padStart(2, "0");
    if (minutes < 60) return `${minutes}:${tail}`;
    return `${Math.floor(minutes / 60)}:${String(minutes % 60).padStart(2, "0")}:${tail}`;
}

export async function requestTaskCancellation(
    item: Task,
    pending: Set<number>,
    cancel: (id: string, run: number) => PromiseLike<void>
) {
    if (item.status !== "running" || !item.canCancel || item.cancellationRequested || pending.has(item.run)) return;
    pending.add(item.run);
    try {
        await cancel(item.id, item.run);
    } catch (error) {
        pending.delete(item.run);
        throw error;
    }
}

export function acknowledgeTaskCancellations(active: readonly Task[], pending: Set<number>) {
    if (!pending.size) return;
    for (const run of pending) {
        if (!active.some((item) => item.run === run && !item.cancellationRequested)) pending.delete(run);
    }
}

// Live events are authoritative for responsiveness. Keep a fallback for missed
// terminal events, and a slower fallback for a missed task start while idle.
export function taskReconcileInterval(snapshot: Snapshot | undefined) {
    return !snapshot || snapshot.active?.length ? 1_000 : 15_000;
}
