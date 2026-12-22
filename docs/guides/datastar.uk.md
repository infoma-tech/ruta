---
title: Datastar
category: Guide
summary: Як компоненти ruta працюють із сигналами й діями Datastar.
---
## Атрибути

Кожен компонент має `Attrs templ.Attributes`, що потрапляють на кореневий елемент (у полів — на сам контрол). Пакет `ds` будує атрибути Datastar v1 із правильними назвами:

```go
ds.Signals(map[string]any{"editOpen": false, "name": ""})
ds.On(ds.Click, ds.Set("editOpen", "true"))
ds.On(ds.Input, ds.Get("/search"), ds.Debounce(300*time.Millisecond))
ds.Bind("name")      // або Bind: "name" у полях
ds.Show("$count > 0")
ds.Indicator("saving")
ds.Merge(a, b)       // обʼєднати набори
```

## Патерни

- **Модалка за сигналом.** `Dialog{Signal: "editOpen"}`. Модалка читає сигнал у самодостатньому виразі, тож працює за будь-якого порядку завантаження скриптів, а закриття через Esc чи клік повз скидає сигнал.
- **Кнопка в очікуванні.** `Button{Busy: "saving"}` разом із `ds.Indicator("saving")` на елементі, що запускає запит.
- **Двостороннє звʼязування.** `Bind` у `Input`, `TextArea`, `Select`, `Checkbox`, `Switch` замість `Value`.
- **Фрагменти із сервера.** Тости й маршрутні модалки, які Datastar вставляє в сторінку, ініціалізуються самі: ruta.js стежить за DOM.

## Коли сигнали не потрібні

- Фільтри й вкладки: `FilterBar` і `Tabs`, щоб стан був в URL.
- Випадні меню: `Menu` на popover, без `data-show` і обробників кліку повз.
- Збереження даних: POST форми й redirect із тостом. `@post` — коли сторінка не має перезавантажуватись.
