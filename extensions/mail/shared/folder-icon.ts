import type { Folder } from "./client";

export function folderIcon(folder: Pick<Folder, "role" | "name">): "inbox" | "sent" | "folder" {
    if (folder.role === "sent") return "sent";
    if (folder.role === "inbox" || folder.name === "INBOX") return "inbox";
    return "folder";
}
