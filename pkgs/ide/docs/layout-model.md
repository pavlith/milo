# IDE06 — Layout snapshot model (partial)

The pure layout model is the first step towards IDE06a and IDE06d. It describes a
versioned split tree with unique stable IDs, horizontal and vertical groups,
hidden regions, and percentage, pixel, flexible and collapsed sizes. A collapsed
size retains the expanded size. The parser creates independent canonical data
and rejects unknown versions, duplicate IDs, invalid sizes, excessively deep or
large trees, and focus on an unavailable region.

This is not yet a replacement for the existing Layout class. It deliberately
does not own Svelte state, PaneForge instances, editor groups, documents, Monaco
models or storage. The next step is to integrate a single layout runtime with
the existing renderer, reconcile registered region IDs and constraints, and
add the host storage adapter and default-layout fallback. Do not introduce a
second independent runtime alongside the current Layout class.

Verification: standalone TypeScript strict compilation and 13 smoke assertions
passed in an isolated environment. Five Vitest cases are included; the full
workspace install, Vitest suite, Svelte check and browser acceptance were not
run in this environment. No existing IDE04 work is modified by this change.

## IDE06a.2 — reactive shell migration (partial)

LayoutRuntime now owns the versioned logical shell per Workbench. Its raw
snapshot is replaced only after validation. The current Layout facade delegates
primary/secondary sidebar visibility, bottom panel visibility and sidebar order
to that runtime. WorkbenchState's existing view, auxiliary and panel properties
delegate to Layout; selected view IDs remain separate from visibility. Derived
boolean selectors avoid unnecessary notifications for unrelated changes.

The existing renderer and its PaneForge calls are unchanged. shellSnapshot()
is diagnostic only: sizes are initial logical defaults, editor groups are
represented by a single region, and maximized mode, active views, measured
sizes and host persistence are not yet serialized. No second mutable public
layout API is introduced; the runtime stays private to Layout. IDE06a.2 is
partial until remaining layout state and rendering are migrated.

Strict standalone TypeScript compilation of model, operations and runtime
passed. 18 Node smoke assertions passed using a plain identity shim for
$state.raw (not Svelte compilation or reactive testing). Five Vitest cases
were added, including Workbench integration and editor identity checks; the
full workspace suite, Svelte check and browser tests were not run here.

## IDE06a.3 — logical operations (partial)

LayoutRuntime now offers show, hide, toggle, collapse, expand, resize, focus,
move, restore and reset alongside sibling reorder and snapshot. All edits are
validated before replacing the current state; rejected edits leave it unchanged.
Collapse and visibility are separate. Resizing a collapsed node changes only
its restoration size. Focus targets visible leaf regions and is cleared when
an edit obscures it. Moving a node preserves its identity and size; the index
is relative to the destination after removal. Root moves, cycles, and moves
leaving a unary split are rejected rather than silently normalizing topology.
Restore validates structure, not the set of host-registered views. Reset uses
the instance's original initial snapshot.

These operations are internal to the runtime; collapse, resize, focus, move
and restore are not exposed through the Workbench facade until the renderer
can honor them. PaneForge constraints, DOM focus, nested editor groups,
persistence and default fallback remain pending.

Verification: standalone TypeScript 5.8.3 strict compilation of the model
and four new pure operations, plus 26 Node assertions, passed. Six Vitest
cases for runtime behavior were added but not executed here. The full
workspace checks and browser suite have not been run.

## IDE06b.1 — recursive renderer (partial acceptance)

Workbench now renders the shell through layout/renderer.svelte instead of
three hard-coded PaneGroup levels. The transient projection filters hidden and
collapsed regions, preserves sibling order and expands the editor placeholder
using the current EditorState group IDs and direction. Unary render splits
retain the existing group sizing API without weakening snapshot validation.
Panel maximization is a projection, not a destructive edit of the shell.
Document models remain owned by Workbench outside the renderer.

The renderer uses the shared PaneForge primitives and keyed children; split
references register with the existing Layout facade and are removed by
identity on cleanup. Percentage defaults and existing constraints are passed
through. Pixel/flex conversion, measured size synchronization, durable sizing,
DOM focus, arbitrary topology mutations and nested editor splits are still
pending. The public facade continues to expose only existing operations.

Verification: standalone TypeScript 5.8.3 strict compilation of projection.ts
against the existing model type declarations and 14 Node assertions passed.
Three Vitest cases and a two-instance Playwright fixture/test were added.
The workspace install, full Vitest, Svelte compilation and Playwright were
not run in this environment. Browser acceptance is pending, including sizing,
focus, pane reordering and editor mount behavior.
