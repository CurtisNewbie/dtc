**Status:** done

## Problem Statement

Ticketbox.app has no application icon, so macOS shows a generic placeholder icon in Finder and the
Dock. The web page also carries a separate inline favicon, leaving no shared Ticketbox visual mark.

## Solution

Add one SVG Ticketbox icon source and use it everywhere Ticketbox shows its mark. The SVG is a bold
white ticket stub rising from an open box tray on an inset blue rounded-square gradient background,
following macOS squircle styling with a transparent outer margin and readable at small sizes. The app
build renders that SVG into a macOS `.icns` iconset, places `AppIcon.icns` in the bundle resources,
declares `CFBundleIconFile`, and signs the finished bundle. The embedded web page serves the same SVG
file as its favicon instead of an inline data URI.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want Ticketbox.app to show a distinct app icon in Finder and the Dock, so that I can recognize it among other apps.
2. As a Ticketbox user, I want the icon to show a white ticket stub rising from an open box tray on a blue rounded-square background, so that it communicates the ticket box idea at a glance.
3. As a Ticketbox user, I want the icon to use an inset macOS-style rounded squircle with a subtle blue gradient, so that it looks native in the macOS Dock.
4. As a Ticketbox user, I want the icon to stay legible at small sizes, so that it reads at 16px and 32px as well as 512px.
5. As a Ticketbox user, I want the SVG source kept in the repo, so that the icon is editable as vector artwork.
6. As a Ticketbox user, I want the app build to generate the required `.icns` representations from the SVG and copy them into the bundle, so that the icon is produced from the single source.
7. As a Ticketbox user, I want the bundle `Info.plist` to declare the app icon file, so that macOS uses the bundled icon.
8. As a Ticketbox user, I want the icon copied before ad-hoc signing, so that the signed bundle verifies successfully.
9. As a Ticketbox user, I want the install script to preserve the icon when installing, so that the installed Ticketbox.app shows it.
10. As a Ticketbox user, I want the web page favicon to use the same SVG, so that browser and app share one mark.
11. As a Ticketbox user, I want the favicon SVG embedded in the binary, so that it loads without network or extra files.
12. As a Ticketbox user, I want the build to fail with a clear message when a required icon tool is missing, so that I know what to install.
13. As a Ticketbox user, I want build and install checks to assert the icon resource and plist key, so that regressions are caught.
14. As a Ticketbox user, I want no database or API changes, so that existing data and endpoints stay untouched.

## Implementation Decisions

- One SVG file is the single source for both the app icon and the embedded web favicon. It lives in the embedded static assets and is served as a static file; the web page links to it with `rel="icon"` and removes the inline data-URI favicon.
- Icon artwork: 1024×1024 viewBox with a transparent outer margin around an inset rounded-square macOS-style squircle. Background uses a blue gradient anchored near the existing favicon blue `#1f6feb` with a subtle highlight. Foreground is a white ticket stub with notched sides/perforation rising out of an open white box tray, with subtle shading and no text. Shapes stay bold with clear negative space so the mark reads at 16px.
- The build script renders the SVG at the macOS iconset sizes using `rsvg-convert`, assembles the `.iconset` with `iconutil -c icns`, places the resulting `AppIcon.icns` in the bundle's `Contents/Resources/`, and sets `Info.plist` `CFBundleIconFile` to `AppIcon`. If `rsvg-convert` or `iconutil` is missing, the build exits non-zero with an error naming the missing tool.
- The app build copies the icon before running codesign, so ad-hoc signing covers the final bundle contents. Rebuilds replace the bundle completely; no stale icon remains.
- No runtime dock-icon API is added: the icon is delivered through the app bundle and `Info.plist`.
- No database schema, API payload, config key, or Go handler changes.

## Contracts

### Data

None — no database tables, rows, or payload shapes change.

### Interfaces

App bundle contract:

| Path/Key | Value |
|---|---|
| `Ticketbox.app/Contents/Resources/AppIcon.icns` | Generated macOS icon containing 16, 32, 128, 256, 512 and 1024 pixel representations (with @2x counterparts) |
| `Info.plist` `CFBundleIconFile` | `AppIcon` |

Web contract: the embedded web page's `<link rel="icon">` resolves to the embedded SVG icon asset served under the static path; the resource returns valid SVG markup before and after embed/build.

Build tool dependency: `rsvg-convert` (SVG rendering) and macOS `iconutil` (icns assembly) are required by the app build; no new Go or runtime dependency is added.

### Config

None — no application config keys change. The icon tool dependency is a build-time requirement, not a runtime config knob.

## Invariants

- The single SVG source stays the only artwork definition for both the app bundle icon and the web favicon.
- The generated `.icns` is produced from that SVG during the app build and placed inside the bundle before signing.
- The bundle `Info.plist` names `AppIcon` and `Contents/Resources/AppIcon.icns` exists in every built and installed bundle.
- The favicon remains embedded in the Go binary and works offline without external URLs.
- Existing bundle checks, install behavior, app name, and signing verification stay intact.

## States and failure

- Icon generation is a build-time state change with no runtime states.
- If `rsvg-convert` or `iconutil` is unavailable, the build fails with a clear non-zero error naming the missing tool and does not sign an incomplete bundle.
- If SVG rendering or `iconutil` assembly fails, the build stops before codesign and does not leave a partially built app bundle as successful.
- The installed app bundle is a full copy of the built bundle; reinstalling replaces it wholesale including the icon resource.

## Boundaries

No external services or network access. The build script owns rendering, iconset assembly, copying the icon, writing the plist key, and signing, in that order; the embedded static filesystem serves the SVG at runtime. No cache or lock changes are introduced.

## Testing Decisions

- Tests verify observable build artifacts and embedded markup, not SVG implementation details or exact pixel art.
- Proposed seams:
  1. App build seam (`scripts/build-app-test.sh` running `scripts/build-app.sh`): asserts `Contents/Resources/AppIcon.icns` exists and is a valid Mac icon (contains expected representations), `Info.plist` `CFBundleIconFile` equals `AppIcon`, and ad-hoc `codesign --verify --deep --strict` passes. Catches missing resource, plist key, or signing order; misses visual quality.
  2. Install seam (`scripts/install-test.sh` bundle assertion): asserts installed bundle carries the same icon resource and plist key. Catches install copy/rewrite omission.
  3. Embedded frontend/markup seam (Node tests over embedded static files): asserts the page links a favicon to the embedded SVG asset instead of an inline data URI, the asset is a valid SVG, and the build/check script passes. Catches favicon drift; visual quality is reviewed by rendering the SVG at icon sizes.
- Prior art: existing build-app and install shell assertion scripts and Node-based static/markup checks in the check script.

## Required Skills

- `miso` — embedded static asset serving conventions.
- `tdd` — build/markup assertions written test-first at the confirmed seams.
- `code-review` — review after implementation.
- `frontend-verification`, `frontend-code-review` — web favicon change review.

## Acceptance Criteria

- [x] One SVG icon source exists with a white ticket stub rising from an open box tray on an inset blue rounded-square gradient background, transparent outer margin, no text, legible at 16px.
- [x] `scripts/build-app.sh` generates `AppIcon.icns` from the SVG via `rsvg-convert` and `iconutil`, copies it to `Contents/Resources/AppIcon.icns`, and sets `Info.plist` `CFBundleIconFile` to `AppIcon` before codesigning.
- [x] Missing `rsvg-convert` or `iconutil` fails the build with a clear error naming the missing tool.
- [x] `scripts/build-app-test.sh` and `scripts/install-test.sh` verify the icon resource and plist key in built and installed bundles; `codesign --verify` passes.
- [x] The embedded web page uses the same SVG as its favicon via embedded static serving, with the old inline data URI removed.
- [x] Icon renders correctly at 16, 32, 128, 256, 512 and 1024 pixel sizes; full check suite passes.
- [x] No database schema, API, or runtime config changes.

## Out of Scope

- Windows `.ico` or Linux icon variants.
- Setting a runtime Dock icon when running the bare backend binary without a `.app` bundle.
- Changing the app name, bundle identifier, version, or signing scope.
- Redesigning the in-page UI logo or adding other brand assets.

## Further Notes

Covers ticketbox ticket `201MA1EDYD0RQ0NST3EY44AK39T`. The current generic macOS placeholder comes from the bundle having no icon resource and no `CFBundleIconFile` key.
