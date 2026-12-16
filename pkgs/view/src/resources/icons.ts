import Link from "@lucide/svelte/icons/link";
import Box from "@lucide/svelte/icons/box";
import FileText from "@lucide/svelte/icons/file-text";
import Search from "@lucide/svelte/icons/search";
import Terminal from "@lucide/svelte/icons/terminal";
import Mail from "@lucide/svelte/icons/mail";
import Users from "@lucide/svelte/icons/users";
import Folder from "@lucide/svelte/icons/folder";
import ListTodo from "@lucide/svelte/icons/list-todo";
import Contact from "@lucide/svelte/icons/contact-round";
import Building from "@lucide/svelte/icons/building-2";
import Table from "@lucide/svelte/icons/table";

export function resourceIcon(icon?: string) {
    switch (icon) {
        case "box": return Box;
        case "file": return FileText;
        case "search": return Search;
        case "terminal": return Terminal;
        case "mail": return Mail;
        case "users": return Users;
        case "folder": return Folder;
        case "tasks": return ListTodo;
        case "contact": return Contact;
        case "building": return Building;
        case "table": return Table;
        default: return Link;
    }
}
