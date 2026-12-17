import calendar from "../../../plugins/calendar/mobile/contribution";
import mail from "../../../plugins/mail/mobile/contribution";
import contacts from "../../../plugins/contact/mobile/contribution";
import drive from "../../../plugins/drive/mobile/contribution";
import tasks from "../../../plugins/project/mobile/contribution";
import type { BundledUI } from "../lib/workbench/mobile/plugins";

export const androidPlugins = {
    "pavlith.mail": mail,
    "pavlith.calendar": calendar,
    "pavlith.contact": contacts,
    "pavlith.drive": drive,
    "pavlith.task": tasks,
} satisfies Readonly<Record<string, BundledUI>>;
