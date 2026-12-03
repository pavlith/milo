import ListTodo from "@lucide/svelte/icons/list-todo";
import Trash2 from "@lucide/svelte/icons/trash-2";
import type { ActionIcon } from "./action/registry";

export function nativeCommandIcon(icon: string): ActionIcon | undefined {
    switch (icon) {
        case "tasks":
            return ListTodo;
        case "trash":
            return Trash2;
    }
}
