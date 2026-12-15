---
title: Money
category: Content
covers: Money
summary: An amount with tabular digits and a smaller currency symbol.
---
## Use

Every amount in the interface. Format the number with `Locale.FormatMinor` (from minor units) or your own formatter, and pass the currency symbol.

## Do

- End-align amounts in tables (`class="r-num"` on the cell).
- Use `Tone: Danger` only for debt, `Success` for money received; leave other amounts neutral.
- Label every number: an amount without a label is a guess.

## Don't

- Don't color a whole total red because part of it is unpaid. Show the debt as its own figure.

## Example

```templ
@ruta.Money(ruta.MoneyProps{Value: ruta.LocaleFrom(ctx).FormatMinor(a.DebtMinor), Currency: "₴", Tone: ruta.Danger})
```
