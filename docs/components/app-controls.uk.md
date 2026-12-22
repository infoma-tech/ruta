---
title: Керування інтерфейсом
category: Layout
covers: Hint, Stat, StatGroup, NotificationsMenu, NotificationCount, NotificationList, CommandPalette, CommandTrigger, SectionLayout
summary: Дрібні будівельні блоки для рамки застосунку: згортні підказки, показники, панель сповіщень, командна палітра й навігація розділу.
---
## Коли

- `Hint` — пояснення, яке варто прочитати один раз: як працює сторінка, що означає термін. Початок відкритий; «Зрозуміло, сховати» згортає й запам'ятовує це в `localStorage`, а заголовок залишається, щоб підказку можна було знову відкрити. `Dismissed` використовуйте, якщо додаток веже сховання на сервері. Не для поточного стану чи помилок: для цього `Callout`.
- `Stat` показує один ключовий показник із підписом; `StatGroup` розташовує кілька в одному обмеженому рядку (на телефоні — дві колонки). Підпис каже, що саме число; `Hint` додає контекст («35 рахунків», «за листопад»), а `Tone` — лише стан (Danger для боргу). `Href` робить весь показник посиланням на деталі.
- `NotificationsMenu` — дзвінок у верхній панелі зі лічильником непрочитаних і панеллю останніх сповіщень. `NotificationCount` і `NotificationList` рендерять частини, які сервер оновлює живо (SSE). `Actions` показується в заголовку панелі (наприклад, «Позначити все прочитаним»).
- `CommandPalette` — діалог пошуку сторінок і дій, який відкривається Ctrl+K або ⌘K будь-де, або `CommandTrigger` у верхній панелі. Введення фільтрує, стрілки переміщують, Enter виконує. Команда з `Href` переходьте; без неї `Attrs` (наприклад, `data-on:click`) виконують дію.
- `SectionLayout` ділить розділ із кількома підсторінками (налаштування, профіль) на бічну навігацію й вміст. На вузьких екранах навігація стає горизонтальним рядком над вмістом.

## Робіть

- Давайте `Hint` стабільний `Key` і короткий `Title`; тримайте тіло кількома рядками.
- Використовуйте `StatGroup` для ряду показників, тримайте підписи короткими, а контекст — у `Hint`.
- Ставте `NotificationsMenu` у верхнюю панель і оновлюйте лічильник і список через SSE; додайте дію «Позначити все прочитаним», якщо панель може зростати.
- Тримайте групи команд невеликими, додавайте ключові слова для синонімів і ясні підписи для дій, які змінюють стан.

## Не робіть

- Не використовуйте `Hint` для помилок чи поточного стану: для цього `Callout` або `Stat`.
- Не додавайте команду в палітрі, яка змінює глобальний стан, без підтвердження чи ясного результату.
- Не рендерьте `NotificationList` з ідентифікаторами, які не збігаються з панеллю `NotificationsMenu`; ідентифікатори мають збігатися.

## Доступність

- `Hint` використовує `details`/`summary`, тож керується з клавіатури й оголошує розгортання; контроль сховання — справжня кнопка.
- `Stat` — текст, а не сигнал лише кольором: підпис і підказку несуть значення, `Tone` додає семантичний тон.
- `NotificationsMenu` використовує кнопку, чия `aria-label` включає лічильник непрочитаних, і панель popover; елементи `NotificationList` — посилання, якщо є `Href`.
- `CommandPalette` — нативний `dialog` з комбобоксом, `role="listbox"`/`option`, стрілками й Esc; `CommandTrigger` має видимий підпис і підказку про клавішу.
- `SectionLayout` використовує `nav` з доступною назвою й `aria-current="page"` для активного елемента.

## Приклад

```templ
@ruta.Hint(ruta.HintProps{Key: "invoices-definitions", Title: "Як розраховуються рахунки"}) {
	<p>Рахунки використовують підтверджені показання за період, а не ті, що ще очікують на підтвердження.</p>
}

@ruta.StatGroup() {
	@ruta.Stat(ruta.StatProps{Label: "Рахунки", Value: "128", Hint: "активних"})
	@ruta.Stat(ruta.StatProps{Label: "Борг", Value: "1 200", Hint: "грн", Tone: ruta.Danger, Href: "/finance/debt"})
}

@ruta.NotificationsMenu(ruta.NotificationsMenuProps{Unread: 2, Items: []ruta.Notification{
	{Title: "Показання підтверджено", Message: "Листопадові показання будинку А", Time: "5 хв тому", Href: "/meters/10", Unread: true},
}}) {
	// Слот Actions, наприклад кнопка «Позначити все прочитаним».
}

@ruta.CommandPalette(ruta.CommandPaletteProps{Groups: []ruta.CommandGroup{
	{Title: "Сторінки", Items: []ruta.Command{{Label: "Мешканці", Href: "/residents", Icon: ruta.IconUsers}}},
	{Title: "Дії", Items: []ruta.Command{{Label: "Новий тариф", Icon: ruta.IconPlus, Attrs: templ.Attributes{"data-on:click": "openTariffForm()"}}}},
}})

@ruta.SectionLayout(ruta.SectionLayoutProps{Label: "Секції налаштувань", Items: []ruta.NavItem{
	{Label: "Профіль", Href: "/settings/profile", Active: true},
	{Label: "Безпека", Href: "/settings/security"},
}}) {
	<!-- вміст сторінки -->
}
```