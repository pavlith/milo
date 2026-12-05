const surface = () => import("./surface.svelte");
export default {
    editors: { "pavlith.task.editor": surface },
    destination: { order: 70, icon: "tasks", load: surface },
};
