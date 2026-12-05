export default {
    settingsPages: { "pavlith.mail.settings": () => import("./settings.svelte") },
    editors: {
        "pavlith.mail.composer": () => import("./composer.svelte"),
        "pavlith.mail.message-editor": () => import("./message.svelte"),
    },
    destination: { order: 40, icon: "mail", load: () => import("./inbox.svelte") },
};
