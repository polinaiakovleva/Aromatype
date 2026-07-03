# AromaType — conventions for building with this DS

Scope note: this bundle covers the **web-shop UI kit** only
(`frontend/src/web/components/*` — 13 components: `Header`, `BottomNav`, `CartSheet`,
`PerfumeCard`, `NotesBubbles`, `Loader`, and 7 icon components). The Telegram Mini App
survey/catalog kit is a separate, differently-shaped component set not included here.

## Wrapping and setup

`PerfumeCard`, `Header`, `BottomNav`, and `CartSheet` call React Router hooks
(`useNavigate`/`useLocation`) and read app context (`useCart`, `useAuth`). Without a
router in the tree, any screen using them throws immediately. Wrap the app root:

```jsx
import { MemoryRouter, AuthProvider, CartProvider, Header, BottomNav } from 'aromatype'

function App() {
  return (
    <MemoryRouter>
      <AuthProvider>
        <CartProvider>
          <Header />
          {/* screen content */}
          <BottomNav />
        </CartProvider>
      </AuthProvider>
    </MemoryRouter>
  )
}
```

`AuthProvider` must wrap `CartProvider` (cart reads the logged-in user to decide
whether to fetch). With no logged-in user, cart-derived UI (badge count, `CartSheet`)
renders its real empty state — safe default, no login flow required to preview a
screen.

`CartSheet` takes **no props** — it's a global overlay whose visibility is driven
entirely by `CartProvider`'s internal `open` state, toggled by calling `openCart()`
(exported from the same package, via `useCart()`). To show it programmatically:
`const { openCart } = useCart(); openCart()`. It renders nothing until opened.

## Styling idiom

Plain global CSS classes on `className` — **not** utility classes, **not**
prop-driven styling. Every component's look comes from hand-named BEM-ish class
strings (`perfume-card`, `perfume-card__body`, `perfume-card--alt`) matched against
selectors in the shipped stylesheet. When composing new UI, follow the same pattern:
pick a semantic class name, style it against the design tokens below — don't invent
utility classes, there is no such system here.

**Design tokens** (CSS custom properties, defined on `:root` in `styles.css` — use
these `var(--…)` names, never hard-code colors/radii):

| Token | Purpose |
|---|---|
| `--bg`, `--surface`, `--surface-2`, `--surface-3` | Page background → card surfaces, lightest to most tinted |
| `--accent`, `--accent-hover`, `--accent-light` | Brand burgundy — primary actions, active states, eyebrow text |
| `--text`, `--text-muted` | Body text / secondary text |
| `--border` | Hairline borders |
| `--font-serif` (headings, prices), `--font-sans` (body) | Typography families |
| `--radius-sm` `--radius-md` `--radius-lg` `--radius-xl` `--radius-pill` | Corner radii, small→pill |
| `--header-h`, `--bottom-nav-h`, `--page-px`, `--max-w` | Layout constants (fixed header/nav height, page gutter, mobile-first max width) |

**Button family** (already-styled, reuse rather than re-invent): `.btn` (base) +
one modifier — `.btn--primary` (solid accent), `.btn--outline` (accent border),
`.btn--ghost` (muted fill) — plus `.btn--full` for full-width. Example:
`<button className="btn btn--primary btn--full">Оформить заказ</button>`.

## Where the truth lives

Read `styles.css` (the bound copy at the DS root, plus its `@import`ed
`_ds_bundle.css`) before styling anything new — it's the actual shipped stylesheet,
not a summary. Each component's `.prompt.md` documents its own props from the real
`.d.ts`. The app is Russian-only (`lang="ru"`) — copy in new UI should match.

## Example composition

```jsx
import { PerfumeCard } from 'aromatype'

<PerfumeCard
  perfume={{
    id: 1, name: 'No. 5', brand: 'Chanel', image_url: '', gender: 'женский',
    price: 18900, accords: ['цветочный'], description: '',
    notes_top: [], notes_middle: [], notes_base: [],
  }}
  isFav={false}
  onFavToggle={(id) => {}}
/>
```
