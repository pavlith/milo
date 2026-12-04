export function extensionBuild(plugins, name) {
    return {
        plugins,
        resolve: { dedupe: ["svelte"] },
        define: { "process.env.NODE_ENV": JSON.stringify("production") },
        build: {
            outDir: "build",
            license: true,
            lib: {
                entry: "src/main.ts",
                name: "MiloExtension",
                formats: ["iife"],
                fileName: () => name + ".js",
                cssFileName: name,
            },
        },
    };
}
