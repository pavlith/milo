<script lang="ts">
    import SettingsChoice from "../settings/settings-choice.svelte";

    let { label, defaultLabel, deviceLabel, missingLabel, devices, value, disabled = false, change }: {
        label: string; defaultLabel: string; deviceLabel: (index: number) => string; missingLabel: string;
        devices: readonly { deviceId: string; label: string }[]; value: string; disabled?: boolean;
        change: (value: string) => void;
    } = $props();
    const available = $derived(devices.filter(device => device.deviceId && device.deviceId !== "default"));
    // SettingsChoice uses a required select, so the system default has an explicit value.
    const options = $derived([
        { value: "default", label: defaultLabel },
        ...available.map((device, index) => ({ value: device.deviceId, label: device.label || deviceLabel(index + 1) })),
        ...(value && !available.some(device => device.deviceId === value) ? [{ value, label: missingLabel }] : []),
    ]);
</script>

<SettingsChoice {label} {options} value={value || "default"} {disabled}
    change={id => change(id === "default" ? "" : id)} />
