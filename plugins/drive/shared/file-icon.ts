import File from "@lucide/svelte/icons/file";
import Folder from "@lucide/svelte/icons/folder";
import FileText from "@lucide/svelte/icons/file-text";
import FileImage from "@lucide/svelte/icons/file-image";
import FileAudio from "@lucide/svelte/icons/file-audio";
import FileVideo from "@lucide/svelte/icons/file-video";
import FileArchive from "@lucide/svelte/icons/file-archive";
import type { Entry } from "./client";

export function fileIcon(entry: Pick<Entry, "kind" | "name" | "mime">): typeof File {
    if (entry.kind === "folder") return Folder;
    const extension = entry.name.split(".").at(-1)?.toLowerCase();
    const [type] = entry.mime.toLowerCase().split("/");
    if (type === "image" || /^(jpe?g|png|gif|webp|svg)$/.test(extension ?? "")) return FileImage;
    if (type === "audio" || /^(mp3|wav|flac|ogg)$/.test(extension ?? "")) return FileAudio;
    if (type === "video" || /^(mp4|mkv|webm|mov)$/.test(extension ?? "")) return FileVideo;
    if (/^(zip|gz|bz2|7z|rar|tar)$/.test(extension ?? "")) return FileArchive;
    if (type === "text" || /^(pdf|txt|docx?|odt|md|json|csv)$/.test(extension ?? "")) return FileText;
    return File;
}
