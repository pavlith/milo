const surface = () => import("./surface.svelte");
export default {
    settingsPages: { "pavlith.task.settings": () => import("./settings.svelte") },
    editors: { "pavlith.task.editor": surface },
    destination: { order: 70, icon: "tasks", load: surface },
};
