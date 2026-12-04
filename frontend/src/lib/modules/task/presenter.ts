import type { PresenterCatalog } from "@milo-platform/view/presenters";
import TaskPresenter from "./task-presenter.svelte";

export interface TaskPresentation {
    title: string;
    description?: string;
    mobile?: boolean;
}

export const taskPresenters: PresenterCatalog<TaskPresentation> = Object.freeze({ task: TaskPresenter });

export function taskPresentation(title: string, description?: string, mobile = false): TaskPresentation {
    return { title, description, mobile };
}
