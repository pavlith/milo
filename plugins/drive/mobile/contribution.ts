const surface = () => import("./surface.svelte");
export default {
    editors: { "pavlith.drive.browser": surface },
    destination: { order: 60, icon: "folder", load: surface },
};
