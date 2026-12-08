# Extension SDK

The [plugin contract](PLUGINS.md) is the current reference for the Go and TypeScript SDKs, manifests, activation, isolation and packaging. The host resolves inter-plugin requests through [versioned capabilities](PLUGINS.md#capability-registry). For an example that can be built independently, see the [Contacts package](stages/plugins/contact.md).

Contacts publishes a [directory and a recipient projection](PLUGINS.md#contacts-capabilities). The [upgrade instructions](PLUGINS.md#upgrading-from-extensions) cover packages and data from the earlier Extensions host.
