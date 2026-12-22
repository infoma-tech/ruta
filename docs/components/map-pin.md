---
title: Map pin
category: Content
covers: MapPin
summary: A map marker in a category color with an emoji, for lists and previews that must match the map.
---
## Use

`MapPin` draws the marker an object has on a map: a teardrop filled with `Color` and holding `Icon` (an emoji, 📍 by default). Put it next to an object's name in lists, directories and edit forms, so people recognise the marker before they open the map.

- `Tone: ruta.Danger` rings the pin in red: out of order, broken.
- `Pulse` adds a pulsing ring for something that needs attention now (an alarm). It stops when the system asks for reduced motion.
- `Attrs` and `IconAttrs` take Datastar attributes for a live preview: `data-style` with `--r-pin` for the color, `data-text` for the glyph.

A map library that builds markers in script (Leaflet `divIcon`, MapLibre `Marker`) uses the same markup, so the map and the lists match: a `span.r-map-pin` with the `--r-pin` custom property, `.r-tone-danger` and `.r-map-pin-pulse` as needed, holding a `span.r-map-pin-icon` with the glyph. Set the color with `style.setProperty('--r-pin', color)` and the glyph with `textContent`.

## Do

- Keep the same color and emoji for a category everywhere: map, list, form preview.
- Show the object's name as text next to a decorative pin.

## Don't

- Don't use a pin as a status badge in tables that have nothing to do with a map; use `Badge`.
- Don't rely on color alone: the emoji and the name carry the meaning too.

## Accessibility

- Without `Label` the pin is decorative (`aria-hidden`); with `Label` it is an image with that name.
- The colors are fixed rather than theme tokens because the pin sits on map tiles; the white border keeps it visible on light and dark tiles.

## Example

```templ
@ruta.MapPin(ruta.MapPinProps{Icon: "🔧", Color: "#2563eb"})
@ruta.MapPin(ruta.MapPinProps{Icon: "🧯", Color: "#dc2626", Tone: ruta.Danger, Label: "Fire extinguisher, out of order"})
```
