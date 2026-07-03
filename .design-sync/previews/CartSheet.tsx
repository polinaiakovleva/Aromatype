import { useEffect } from 'react'
import { createPortal } from 'react-dom'
import { CartSheet, useCart } from 'aromatype'

// CartSheet takes no props — visibility and contents come entirely from
// CartContext (see the provider chain in .design-sync/config.json). Opening
// it here is the only way to render its actual (non-null) output; with no
// logged-in user, fetchCart() no-ops so this renders the real "empty cart"
// state safely, no network calls. A populated-cart story would need either a
// live backend or invasive mocking of the cart API module — skipped, see
// .design-sync/NOTES.md.
//
// The openCart() call is deferred to a macrotask (not called directly in the
// mount effect) because CartProvider's OWN mount effect
// (`if (!user) setOpen(false)`) runs AFTER this component's effect in React's
// bottom-up effect order and would otherwise clobber openCart()'s
// setOpen(true) back to false in the same commit.
//
// CartSheet is rendered into a portal targeting document.body rather than
// in place: the card harness wraps single-story previews in a container with
// `transform: translateZ(0)` (for compositing), which — per spec — makes that
// wrapper the containing block for `position: fixed` descendants instead of
// the viewport. CartSheet's `bottom: 0` then resolves against the wrapper's
// box, not the real viewport, and the sheet renders far off-screen. Both
// findings confirmed empirically against the compiled bundle — see
// .design-sync/NOTES.md.
function OpenCart() {
  const { openCart } = useCart()
  useEffect(() => {
    const t = setTimeout(openCart, 0)
    return () => clearTimeout(t)
  }, [openCart])
  return createPortal(<CartSheet />, document.body)
}

export function Empty() {
  return <OpenCart />
}
