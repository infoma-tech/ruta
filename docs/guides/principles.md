---
title: Principles
category: Guide
summary: The rules ruta is built on, and the mistakes they prevent.
---
ruta grew out of a production property-management application. Every rule below answers a problem we saw there.

## 1. Components, not markup

If half the pages write markup by hand, the system does not exist. We counted 330 inline `style` attributes, three red button styles, five label–value patterns and six kinds of info box in one app, all from small one-off decisions. ruta gives each pattern exactly one component, and `ruta lint` keeps raw markup out of pages.

## 2. Tokens for everything, not only color

Colors were tokens; font sizes (18 values), radii (15), spacing and control heights were not, so a button next to a field ended up 2px shorter. ruta has scales for type (7 steps), spacing (4px steps), radius (4), control height (3) and layering.

## 3. Color means a role

Brand for the primary action and the current location; danger only for debt and errors; success, warning and info for states. No decorative color. When blue does six jobs and red marks every amount, nothing stands out.

## 4. One primary action per screen

The primary button is filled; everything else is outlined or text. The current navigation item is a tinted background with a bar, not a solid block that outweighs the primary action.

## 5. Accessibility is enforced, not suggested

Components that cannot be accessible without a prop refuse to render without it: icon buttons need a label, dialogs a title, tables a caption, confirmations a verb. Focus is visible on everything. Navigation marks the current page. Dialogs are native modals.

## 6. The platform first

Native `<dialog>` with `closedby`, `popover` with anchor positioning, invoker commands, `light-dark()` tokens, `:user-invalid`, `field-sizing`, view transitions. ruta.js only fills gaps and adds what HTML has no attribute for.

## 7. State in the URL

Filters, tabs, pages and detail dialogs are links and GET forms. Reload, Back and a shared link all show the same screen. Datastar signals are for state that has no URL: an open form, a live value.

## 8. Plain words

Labels say what happens ("Revoke", not "OK"), name the object ("Delete tariff Water"), and use the words people already use. Avoid jargon and anglicisms in localized text.

## 9. Density where people work

Admin screens are work surfaces: one surface per page, flat tables, borders instead of shadows, no cards in cards. Resident-facing screens explain: few large blocks, the main action first.
