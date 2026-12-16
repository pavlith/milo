import Contact from "@lucide/svelte/icons/contact-round";
import User from "@lucide/svelte/icons/user-round";
import Star from "@lucide/svelte/icons/star";
import Building from "@lucide/svelte/icons/building-2";
import Box from "@lucide/svelte/icons/box";
import FileText from "@lucide/svelte/icons/file-text";
import Mail from "@lucide/svelte/icons/mail";
import Users from "@lucide/svelte/icons/users";
import Inbox from "@lucide/svelte/icons/inbox";
import Send from "@lucide/svelte/icons/send";
import Folder from "@lucide/svelte/icons/folder";
import ListTodo from "@lucide/svelte/icons/list-todo";
import Search from "@lucide/svelte/icons/search";
import Terminal from "@lucide/svelte/icons/terminal";
import Trash2 from "@lucide/svelte/icons/trash-2";
import Table from "@lucide/svelte/icons/table";
import type { ActionIcon } from "@milo-platform/workbench/actions/registry";

export function nativeCommandIcon(icon: string): ActionIcon | undefined {
    switch (icon) {
        case "contact":
            return Contact;
        case "user":
            return User;
        case "star":
            return Star;
        case "building":
            return Building;
        case "box":
            return Box;
        case "users":
            return Users;
        case "mail":
            return Mail;
        case "inbox":
            return Inbox;
        case "sent":
            return Send;
        case "folder":
            return Folder;
        case "file":
            return FileText;
        case "search":
            return Search;
        case "terminal":
            return Terminal;
        case "tasks":
            return ListTodo;
        case "table":
            return Table;
        case "trash":
            return Trash2;
    }
}
