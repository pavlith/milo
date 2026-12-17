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
