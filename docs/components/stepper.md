---
title: Stepper
category: Navigation
covers: Stepper
summary: Progress through a multi-step form or process.
---
## Use

Onboarding, wizards, a meeting that goes through fixed stages. `Current` is zero-based; earlier steps show a check.

## Do

- Keep step names short nouns or verbs ("Details", "Review", "Done").

## Accessibility

The current step has `aria-current="step"`; the list's name defaults to the locale's "Steps".

## Example

```templ
@ruta.Stepper(ruta.StepperProps{Steps: []string{"Organization", "Properties", "Residents"}, Current: 1})
```
