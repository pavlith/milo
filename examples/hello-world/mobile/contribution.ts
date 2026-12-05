export default {
    editors: { "example.hello.editor": () => import("./hello.svelte") },
    headerTargets: { "example.hello.task-header": "example.hello.editor" },
    destination: { order: 30, icon: "box", load: () => import("./destination.svelte") },
};
