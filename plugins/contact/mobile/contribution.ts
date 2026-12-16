export default {
    settingsPages: { "pavlith.contact.settings": () => import("./settings.svelte") },
    editors: { "pavlith.contact.editor": () => import("./editor.svelte") },
    destination: { order: 50, icon: "users", load: () => import("./destination.svelte") },
};
