# Phase 1 – Audit of the existing Vartique World storefront

Audited: `index.html` (single file, 726 lines: inline CSS + markup + vanilla JS) and `img/` (91 studio product photos). No build step, no backend.

## Design system (must be preserved)
- Fonts: Inter (all UI), Cormorant Garamond 700 (wordmark only), loaded from Google Fonts.
- Colours: header `#131921`, sub-nav `#232f3e`, page `#eaeded`, cards white, brand gold `#c99a3c`, buttons yellow `#ffd814` / orange `#ffa41c`, deal red `#cc0c39`, hero gradient `#5c0c26 → #7d1235`. Light/dark via `light-dark()` CSS tokens.
- Breakpoints: 1100px, 760px, 560px. Reduced-motion aware image zoom.

## Page sections (one page)
| Section | Element | Behaviour |
|---|---|---|
| Sticky header | `.top .bar` | Wordmark, "Springfield, VA 22150", search (3-option select: All brands / Perfumes / Souvenirs + text), live open/closed status, "Ask us anything", cart count |
| Departments bar | `nav.sub` | Quick filters: Perfumes, 3 for $24, All Souvenirs, Holiday Deals, Khamrah, Yara, Asad, Confession, Al Haramain, Premium $50+, Store info |
| Today's Best Deals | `.topdeals .row` | Horizontal scroller of all discounted items, ascending price, prev/next arrows |
| Hero | `.hero` | Holiday headline + 3 product images |
| Quad cards | `.quads` | Khamrah, Yara, Bold scents for him, Souvenirs (B5G1) |
| Shop | `.results` | Filter rail (brand checkboxes with counts, souvenir sub-groups, price radios, deals), sort (Featured / Low / High / Biggest savings), souvenir sub-tabs, product grid |
| Store info | `.info` | Location, live weekly hours table (America/New_York), shopping options |
| Footer | `footer` | 4 columns, contact (240) 992-9502, info@vartiqueworld.com |
| Product modal | `.modal .pdp` | Gallery with thumbnails, price block, "About this item", buy box, qty, Add/Buy now; value-perfume set picker (3 scent dropdowns) |
| Cart drawer | `.drawer` | Lines with +/−, promo notes, Subtotal / Sales tax 6% / Total, Pickup vs Delivery (> $50, address), name/phone, generates order text to copy |
| Chat | `.chat` | Rule-based assistant in EN/ES/BN/AR (language detection, transliteration aliases), product price lookup with "Add to bag" |

## Business rules found in code
- Catalogue: 163 entries (perfumes, 76 value perfumes hidden behind one "Mix & Match" product, 11 souvenirs).
- Holiday sale: 20% off only perfumes whose name matches the Dubai brand list; list price kept as `was`.
- Value perfumes: 1 for $9.99, 2 for $18, 3 for $24 (mix & match, tiered per 3).
- Magnets: $6.99, Buy 5 Get 1 Free (every 6th free).
- Sales tax 6% applied on the discounted subtotal, shown only in cart.
- Free local delivery only for orders over $50 within 10 miles; otherwise pickup.
- Featured sort: perfumes before souvenirs, Dubai deals first, then price ascending.
- Hours: Mon–Sat 10–9, Sun 11–7. 5-day exchange. Gift box available.

## Gaps (to be built)
No customer accounts, persistent cart, wishlist, real checkout/payment, orders, order tracking, inventory/stock, purchase price/profit, staff roles, admin/manager tooling, reporting, or API. Catalogue and prices are hard-coded in JS; orders are copied as text.

## Migration decisions
- The original `index.html` is kept unchanged in `legacy/` as the visual reference.
- The CSS is moved verbatim to `frontend/src/styles/storefront.css`; React components keep the same markup and class names.
- Images move to `frontend/public/img/` (same file names).
- Pricing rules are implemented once on the Go backend (authoritative for orders) and mirrored in `frontend/src/utils/pricing.js` for display.
