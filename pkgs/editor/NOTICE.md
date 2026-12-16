# Huly editor port

The unified editor package contains a modified version of the upstream TextEditor.svelte
from Hardcore Engineering's Huly platform, revision a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc:
https://github.com/hcengineering/platform/blob/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc/plugins/text-editor-resources/src/components/TextEditor.svelte

Copyright © 2020, 2021 Anticrm Platform Contributors.
Copyright © 2021, 2023, 2024 Hardcore Engineering Inc.

The port retains EPL-2.0 licensing. Changes: replace Huly markup, services,
editor kit and lifecycle integration with Milo document/adapter contracts,
local Tiptap extensions and Svelte 5 props; add Milo toolbar, bounded schema
validation and explicit failure handling. Source and full license are in
this package. The original Milo document, block and adapter contracts remain MIT. Huly-derived code remains EPL-2.0; see licenses/EPL-2.0.txt. The unified package does not relicense either portion.

Tiptap dependency versions and transitive lock records are taken from the
same upstream revision's foundations/core/common/config/rush/pnpm-lock.yaml.
No Huly runtime service or network endpoint is used.
