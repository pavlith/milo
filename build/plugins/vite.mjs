export function pluginBuild(plugins, name) {
    return {
        plugins,
        resolve: { dedupe: ["svelte"] },
        define: { "process.env.NODE_ENV": JSON.stringify("production") },
        build: {
            outDir: "build",
            license: true,
            lib: {
                entry: "src/main.ts",
                name: "MiloPlugin",
                formats: ["iife"],
                fileName: () => name + ".js",
                cssFileName: name,
            },
        },
    };
}
