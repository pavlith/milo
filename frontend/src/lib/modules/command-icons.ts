import Box from "@lucide/svelte/icons/box";
import FileText from "@lucide/svelte/icons/file-text";
import ListTodo from "@lucide/svelte/icons/list-todo";
import Search from "@lucide/svelte/icons/search";
import Terminal from "@lucide/svelte/icons/terminal";
import Trash2 from "@lucide/svelte/icons/trash-2";
import type { ActionIcon } from "./action/registry";

export function nativeCommandIcon(icon: string): ActionIcon | undefined {
    switch (icon) {
        case "box":
            return Box;
        case "file":
            return FileText;
        case "search":
            return Search;
        case "terminal":
            return Terminal;
        case "tasks":
            return ListTodo;
        case "trash":
            return Trash2;
    }
}
