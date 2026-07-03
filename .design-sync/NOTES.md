# design-sync notes — AromaType

## Repo shape

`frontend/` is a private Vite app (`private: true`, no `main`/`module`/`exports`,
`build` = `vite build`, an app bundle not a library entry). There is no publishable
component-library dist anywhere in this repo. This sync targets a scoped subset of
`src/web/components/*` (the web-shop UI kit) via **synth-entry mode** — the converter
parses the `.tsx` files directly instead of reading a compiled `dist/` + `.d.ts` tree.
TMA components (`src/components/*`: PerfumeCard, ProgressBar, SurveyCard, Loader) were
explicitly excluded from this pass — see "Re-sync risks" below.

## PKG_DIR workaround (load-bearing — do not remove without understanding this)

`package-build.mjs` only synthesizes an entry when it can determine `PKG_DIR` via
`join(NODE_MODULES, PKG)` (the "package installed as a dependency" path) — passing
`--entry` short-circuits `resolveDistEntry` and disables synth mode entirely, and
there's no other way to point `PKG_DIR` at a local, un-installed, dist-less repo.

Fix: a self-referencing symlink `frontend/node_modules/aromatype -> ..` (created via
`ln -sfn .. frontend/node_modules/aromatype`). This makes `PKG_DIR` resolve to
`frontend/` while `--node-modules ./frontend/node_modules` still resolves real deps
(react, react-router-dom) correctly for esbuild. The symlink lives inside
`node_modules/` (gitignored) — **recreate it on every fresh clone** before re-syncing:
```sh
cd frontend/node_modules && ln -sfn .. aromatype
```
**Consequence for `../`-relative config paths**: `path.resolve()` treats the symlink
lexically, not semantically — `..` from `frontend/node_modules/aromatype` pops to
`frontend/node_modules/`, NOT `frontend/` (the real target). Any config path needing to
escape PKG_DIR upward (e.g. `extraFonts` pointing at `.design-sync/fonts-src/` at repo
root) needs **three** `../../../` to reach the real repo root, not one. Forward
(non-`..`) relative paths are unaffected — the filesystem resolves the symlink hop
transparently when the file is actually read.

Build command actually used (note: **no `--entry` flag** — its absence is what
triggers synth mode):
```sh
node .ds-sync/package-build.mjs --config .design-sync/config.json \
  --node-modules ./frontend/node_modules --out ./ds-bundle
```

## Provider wiring

`PerfumeCard`, `Header`, `BottomNav`, `CartSheet` all call `useNavigate`/`useLocation`
(react-router) and `BottomNav`/`CartSheet` also read `CartContext`. None of that is a
package export the normal `cfg.provider` mechanism could reference on its own, so:

- `extraEntries: ["react-router-dom", "./src/web/context/AuthContext.tsx", "./src/web/context/CartContext.tsx"]`
  merges these onto `window.AromaType` (bare specifier → node_modules; `./` paths →
  repo files, workspaceRoot-bounded).
- `provider: MemoryRouter > AuthProvider > CartProvider` (nested via `inner`).

Verified safe to use the **real** (not mocked) `AuthProvider`/`CartProvider` in
previews: `AuthContext`'s only side effect is reading `tg_init_data` from the URL
query string (absent in preview iframes → no-op) and `localStorage.getItem('tg_user')`
(returns `null`, no crash). `CartContext.fetchCart()` only fires when `user` is
truthy AND `openCart()`/a cart action is explicitly called — with no logged-in user in
a static preview, zero network calls happen at mount. Confirmed via source reading,
not runtime tracing — re-verify if either context changes.

**CartSheet preview gotcha (real, empirically confirmed via a direct probe against
the compiled bundle — see `.design-sync/previews/CartSheet.tsx`)**: `CartSheet` takes
no props; its visibility is entirely `CartContext`'s `open` boolean, flipped only by
calling `openCart()`. Calling `openCart()` directly inside a mount effect does NOT
work — `CartProvider`'s own mount effect (`if (!user) { setOpen(false) }`) runs AFTER
child effects in React's bottom-up effect order and clobbers the `setOpen(true)` back
to `false` in the same commit. The preview defers the call via `setTimeout(fn, 0)` so
it fires on the next macrotask, after `CartProvider`'s mount effect has already
settled. This never manifests in the real app because `openCart()` there is only ever
called from a later user click, long after mount. If `CartContext`'s mount effect
changes, re-verify this preview still opens (empirically — the render check alone
would silently start showing `rootEmpty` again, exactly as it did before this fix).

**Second CartSheet gotcha, found after the first fix**: even with `open` correctly
`true`, the render check flagged `[RENDER_BLANK]` (real DOM content, but a ~4.5KB —
effectively blank — screenshot). Root cause, confirmed by comparing a clean bare page
against the actual preview harness page: the single-story card wrapper
(`.ds-single { transform: translateZ(0) }` in the emitted `<Name>.html`) creates a CSS
containing block for `position: fixed` descendants (any non-`none` `transform` on an
ancestor does this per spec). `CartSheet`'s `bottom: 0` then resolves against that
small wrapper's box instead of the real viewport, and the sheet renders ~680px above
where it should, entirely off-screen. Fixed by rendering `<CartSheet/>` into a
`createPortal(..., document.body)` in the preview — this moves its actual DOM parent
to `<body>` (untransformed), escaping the wrapper, while React context (provider
chain) still passes through the portal normally. This is a property of the preview
harness's single-card markup, not of `CartSheet` or the app — any other `position:
fixed`/overlay component added to this DS later will need the same portal treatment.

## Fonts

The repo's own CSS declares `font-family: 'Inter'` / `'Cormorant Garamond'` but **ships
neither** — no `@font-face`, no `<link>` in `index.html`, no local `.woff2` anywhere.
This is a pre-existing gap in the app itself, not something the sync introduced.
User chose to source real fonts from Google Fonts (both OFL-licensed) rather than
ship system-font substitutes.

`.design-sync/fonts-src/fonts.css` + 8 `.woff2` files (4 subsets × 2 families:
latin, latin-ext, cyrillic, cyrillic-ext — dropped greek/vietnamese, app is
Russian-only) were fetched from `fonts.googleapis.com` with a Chrome UA (default UA
gets `.ttf`, not `.woff2`) and committed as sync input, wired via
`cfg.extraFonts: ["../../../.design-sync/fonts-src/fonts.css"]`. The 28 `@font-face`
rules (400/500/600/700 × subsets) legitimately share only 8 physical files — Google
serves each subset as one variable-font file reused across multiple pinned-weight
declarations; this is correct, not a fetch bug.

## Known render warns (checked against on every re-sync)

- `[RENDER_THIN]` on **BagIcon, BottleIcon, FlowerLogoIcon, HeartOutlineIcon,
  LeafIcon, LockIcon, SearchEmptyIcon** — legitimate. These are textless single-glyph
  SVG icons; "mounts have no text" is definitionally true for an icon and not a defect.
  Confirmed via contact sheet: all 7 render their glyph correctly in the brand's dusty
  rose (`--accent-light`). Do not chase this warn on re-sync.

## Re-sync risks

- **TMA components not synced.** `src/components/{PerfumeCard,ProgressBar,SurveyCard,Loader}.tsx`
  are a second, differently-named component set (`PerfumeCard`/`Loader` collide with
  the web versions) living outside `srcDir`. Synth-entry mode can only bundle one
  `srcDir` tree per run — including both would require either a second sync pass with
  a different `srcDir`/output merged by hand, or authoring a proper library build with
  distinct export names. Not attempted this round.
- **`AuthProvider`/`CartProvider` safety-for-preview was verified by reading the
  source, not by exhaustively testing every code path.** If either context gains a
  mount-time effect that fires regardless of `user`, previews using them could start
  making live network calls during capture/render-check. Re-check both files' `useEffect`
  bodies on re-sync if renders start behaving oddly.
- **Google Fonts URLs are content-hashed but not literally pinned to a version** — if
  Google rotates the underlying files at the same URL (rare but not impossible) the
  committed `.woff2`s could drift from what a fresh fetch would produce. The committed
  files are the source of truth going forward; there's no need to re-fetch on re-sync
  unless the fonts look wrong.
- **`frontend/node_modules/aromatype` symlink is not real state** — it's gitignored
  (falls under the `node_modules` rule) and must be recreated after every fresh clone
  or `npm ci`. See "PKG_DIR workaround" above.
