---
title: File list
category: Content
covers: FileList
summary: Stored files with icon, size, link and an optional remove button.
---
## Use

Files that the server already has: attachments of a message, documents of a request. `FileInput` picks new ones. Without `Items` it renders nothing.

- `Href` opens the file; `Attrs` go on that link (`target`, `download`).
- `Remove` adds a button and goes on it as attributes: a Datastar action, or `name` and `value` with `RemoveType: ruta.ButtonSubmit` to work without script.
- `InputName` and `InputValue` add a hidden field to the item, so a form sends the files that are still in the list.

## Do

- Format `Size` for people ("2.4 MB").
- Ask first when removing deletes the file for good: see `Confirm`.

## Accessibility

The list is named "Files" in the language of the locale, or by `Label`. The remove button is named after its file ("Remove act.pdf").

## Example

```templ
@ruta.FileList(ruta.FileListProps{Items: []ruta.FileItem{{
	Name: "act.pdf", Size: "84 KB", Href: "/files/17", InputName: "keep", InputValue: "17",
	Remove: ds.On(ds.Click, ds.Post("/files/17/remove")),
}}})
```
