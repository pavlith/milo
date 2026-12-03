# M04 — Mobile Design System

The Android Workbench uses the existing Carbon-inspired light and dark
palettes, font stack, Lucide icons and shadcn-svelte primitives. The App Bar
uses the mobile lowercase `m` mark. Mobile styles load with the lazy Android
shell and apply to elements inside `.mobile-shell`. [Workbench UI standards](../../WORKBENCH.md#ui-standards)

| Token | Default or source |
| --- | --- |
| `--mobile-touch` | 48 CSS pixels. List rows are at least 56 pixels. |
| `--mobile-app-bar` | 56 pixels plus the top safe-area inset. |
| `--mobile-bottom-nav` | 64 pixels plus the bottom safe-area inset. |
| `--mobile-icon`, `--mobile-icon-small` | 24 pixels in navigation and 20 pixels in resource rows. |
| `--mobile-body`, `--mobile-input`, `--mobile-caption` | 14, 16 and 12 pixels. |
| `--mobile-title`, `--mobile-heading` | 18 and 28 pixels. |
| `--mobile-gap`, `--mobile-padding`, `--mobile-section-gap` | 8, 16 and 24 pixels. |
| `--mobile-border`, `--mobile-radius` | 1 pixel semantic border and 6 pixel radius. |
| `--mobile-top`, `--mobile-right`, `--mobile-bottom`, `--mobile-left` | The larger of the WebView safe-area value and the Android system-bar inset for each edge. |
| `--mobile-pressed`, `--mobile-selected`, `--mobile-selected-text` | Workbench pressed and selection colors. |

The App Bar and Bottom Navigation frame a scrollable Screen. Content is
centered within 42 rem when space permits. Sections and List Items group
related controls and results. The search field composes the existing Input
Group. The action sheet uses a bottom-positioned Dialog with a focus trap
and labeled dismissal. Loading, empty and error states use status or alert
announcements. The close confirmation and editor renderer are shared with
Desktop.

Touch interactions use immediate pressed colors. The active destination
has its own icon background and `aria-current="page"`. The shell gives
the App Bar title focus on navigation. It applies the WebView's layout or
visual viewport height when the keyboard reduces the available space.
Bottom Navigation hides while Search is focused in a viewport shorter than
360 CSS pixels. Mobile overlays and controls honor reduced motion.

Rendering checks and physical-device follow-up are recorded with
[Mobile Workbench verification](mobile-workbench.md#verification).
