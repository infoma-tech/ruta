---
title: Кнопка з підтвердженням
category: Actions
covers: ConfirmButton, ConfirmHost
summary: Відправляє форму лише після того, як користувач підтвердить дію в діалозі.
---
## Коли

Небезпечні або важковідворотні дії: видалити, відкликати, вимкнути. Це кнопка відправлення форми; ruta.js перехоплює натискання, питає в спільному діалозі `ConfirmHost` (його рендерить `AppShell`) і відправляє форму, якщо користувач погодився.

## Так

- Ставте питання, що називає дію й обʼєкт: «Відкликати токен CI deploy?».
- Повторіть дієслово в `ConfirmLabel`: «Відкликати». Без нього компонент не рендериться.

## Ні

- Не підписуйте кнопку підтвердження «Видалити», коли дія — «Вимкнути» чи «Відʼєднати».
- Не використовуйте `window.confirm`.

## Доступність

Фокус спершу стоїть на «Скасувати», тож Enter не підтвердить дію випадково.

## Приклад

```templ
<form method="post" action={ templ.SafeURL("/tokens/" + t.ID + "/revoke") }>
	@ruta.ConfirmButton(ruta.ConfirmButtonProps{
		ButtonProps:  ruta.ButtonProps{Variant: ruta.DangerQuiet, Size: ruta.Small},
		Question:     "Відкликати токен " + t.Name + "?",
		ConfirmLabel: "Відкликати",
	}) {
		Відкликати
	}
</form>
```
