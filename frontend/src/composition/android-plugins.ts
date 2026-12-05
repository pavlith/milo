import mail from "../../../plugins/mail/mobile/contribution";
import contacts from "../../../plugins/contact/mobile/contribution";
import drive from "../../../plugins/drive/mobile/contribution";
import tasks from "../../../plugins/task/mobile/contribution";
import hello from "../../../examples/hello-world/mobile/contribution";
import type { BundledUI } from "../lib/workbench/mobile/plugins";

export const androidPlugins = {
    "pavlith.mail": mail,
    "pavlith.contact": contacts,
    "pavlith.drive": drive,
    "pavlith.task": tasks,
    "example.hello": hello,
} satisfies Readonly<Record<string, BundledUI>>;
