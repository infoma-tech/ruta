package ruta

import (
	"context"
	"strconv"
	"strings"
)

// Locale holds every string and number format that components render on
// their own (close buttons, pagination, skip link). Page content is the
// application's job; Locale only covers text the library itself adds.
//
// Pass a locale through the request context with WithLocale. Components
// fall back to English when none is set. To add a language, copy English,
// translate the fields, and register nothing: a Locale is a plain value.
type Locale struct {
	// Lang is the BCP 47 tag of the locale, for <html lang>.
	Lang string

	Close         string
	Cancel        string
	Back          string
	Prev          string
	Next          string
	SkipToContent string
	MainMenu      string
	OpenMenu      string
	CloseMenu     string
	Breadcrumbs   string
	ShowPassword  string
	HidePassword  string
	// Copy, Copied and CopyFailed label the CopyField button and its result.
	Copy, Copied, CopyFailed string
	PickEmoji                string
	// PhoneIncomplete asks for the rest of a phone number:
	// "Enter all 9 digits after +380".
	PhoneIncomplete     func(digits int, prefix string) string
	Steps               string
	Tabs                string
	Pages               string
	Notifications       string
	DismissNotification string
	Theme               string
	ThemeSystem         string
	ThemeLight          string
	ThemeDark           string
	Search              string
	Filters             string
	Reset               string
	NoResults           string
	Remove              string
	From                string
	To                  string
	GotIt               string
	NoNotifications     string
	// Unread marks a ListRow for screen readers.
	Unread string
	// SelectedItems names the actions for ticked rows in a PaneHead.
	SelectedItems string
	// TreeItems names the button that shows and hides the rows inside a row of
	// a Tree: "Items in Building A".
	TreeItems func(name string) string
	// TreeTop is shown while a row of a Tree is dragged: the place to drop it
	// to move it out of all others.
	TreeTop            string
	Files              string
	CommandPlaceholder string

	// UnreadCount names the notifications trigger with its count, e.g.
	// "Notifications, 3 unread".
	UnreadCount func(n int) string

	// PageRange renders the pagination summary, e.g. "1–50 of 120".
	PageRange func(from, to, total int) string

	// DecimalSep and GroupSep format amounts in FormatMinor.
	DecimalSep string
	GroupSep   string
}

// English is the default locale.
var English = Locale{
	Lang:          "en",
	Close:         "Close",
	Cancel:        "Cancel",
	Back:          "Back",
	Prev:          "Previous",
	Next:          "Next",
	SkipToContent: "Skip to content",
	MainMenu:      "Main menu",
	OpenMenu:      "Open menu",
	CloseMenu:     "Close menu",
	Breadcrumbs:   "Breadcrumbs",
	ShowPassword:  "Show password",
	HidePassword:  "Hide password",
	Copy:          "Copy",
	Copied:        "Copied",
	CopyFailed:    "Copy failed — select and copy by hand",
	PickEmoji:     "Choose an emoji",
	PhoneIncomplete: func(digits int, prefix string) string {
		return "Enter all " + strconv.Itoa(digits) + " digits after " + prefix
	},
	Steps:               "Steps",
	Tabs:                "Tabs",
	Pages:               "Pages",
	Notifications:       "Notifications",
	DismissNotification: "Dismiss notification",
	Theme:               "Theme",
	ThemeSystem:         "Match system",
	ThemeLight:          "Light",
	ThemeDark:           "Dark",
	Search:              "Search",
	Filters:             "Filters",
	Reset:               "Reset",
	NoResults:           "Nothing found",
	Remove:              "Remove",
	From:                "From",
	To:                  "To",
	GotIt:               "Got it, hide",
	NoNotifications:     "No notifications",
	Unread:              "Unread",
	SelectedItems:       "Selected items",
	Files:               "Files",
	TreeItems:           func(name string) string { return "Items in " + name },
	TreeTop:             "Drop here for the top level",
	CommandPlaceholder:  "Search pages and actions…",
	UnreadCount: func(n int) string {
		if n == 0 {
			return "Notifications"
		}
		return "Notifications, " + strconv.Itoa(n) + " unread"
	},
	PageRange: func(from, to, total int) string {
		return strconv.Itoa(from) + "–" + strconv.Itoa(to) + " of " + strconv.Itoa(total)
	},
	DecimalSep: ".",
	GroupSep:   ",",
}

// Ukrainian locale.
var Ukrainian = Locale{
	Lang:          "uk",
	Close:         "Закрити",
	Cancel:        "Скасувати",
	Back:          "Назад",
	Prev:          "Назад",
	Next:          "Далі",
	SkipToContent: "Перейти до вмісту",
	MainMenu:      "Головне меню",
	OpenMenu:      "Відкрити меню",
	CloseMenu:     "Закрити меню",
	Breadcrumbs:   "Навігаційний ланцюжок",
	ShowPassword:  "Показати пароль",
	HidePassword:  "Сховати пароль",
	Copy:          "Скопіювати",
	Copied:        "Скопійовано",
	CopyFailed:    "Не вдалося — виділіть і скопіюйте вручну",
	PickEmoji:     "Обрати емоджі",
	PhoneIncomplete: func(digits int, prefix string) string {
		return "Введіть усі " + strconv.Itoa(digits) + " " + ukPlural(digits, "цифру", "цифри", "цифр") + " після " + prefix
	},
	Steps:               "Кроки",
	Tabs:                "Вкладки",
	Pages:               "Сторінки",
	Notifications:       "Сповіщення",
	DismissNotification: "Закрити повідомлення",
	Theme:               "Тема",
	ThemeSystem:         "Як у системі",
	ThemeLight:          "Світла",
	ThemeDark:           "Темна",
	Search:              "Пошук",
	Filters:             "Фільтри",
	Reset:               "Скинути",
	NoResults:           "Нічого не знайдено",
	Remove:              "Прибрати",
	From:                "З",
	To:                  "По",
	GotIt:               "Зрозуміло, сховати",
	NoNotifications:     "Сповіщень немає",
	Unread:              "Непрочитане",
	SelectedItems:       "Вибране",
	Files:               "Файли",
	TreeItems:           func(name string) string { return "Вміст: " + name },
	TreeTop:             "Відпустіть тут, щоб винести на верхній рівень",
	CommandPlaceholder:  "Пошук сторінки або дії…",
	UnreadCount: func(n int) string {
		if n == 0 {
			return "Сповіщення"
		}
		return "Сповіщення, непрочитаних: " + strconv.Itoa(n)
	},
	PageRange: func(from, to, total int) string {
		return strconv.Itoa(from) + "–" + strconv.Itoa(to) + " з " + strconv.Itoa(total)
	},
	DecimalSep: ",",
	GroupSep:   " ",
}

type localeKey struct{}

// WithLocale returns a context whose components render with loc.
func WithLocale(ctx context.Context, loc Locale) context.Context {
	return context.WithValue(ctx, localeKey{}, loc)
}

// LocaleFrom returns the locale set with WithLocale, or English.
func LocaleFrom(ctx context.Context) Locale {
	if loc, ok := ctx.Value(localeKey{}).(Locale); ok {
		return loc
	}
	return English
}

// FormatMinor formats an amount given in minor units (cents, kopiyky) with
// two decimals and the locale's separators: 10924981 → "109,249.81" in
// English, "109 249,81" in Ukrainian.
func (l Locale) FormatMinor(minor int64) string {
	neg := minor < 0
	if neg {
		minor = -minor
	}
	whole := strconv.FormatInt(minor/100, 10)
	var b strings.Builder
	if neg {
		b.WriteString("−")
	}
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteString(l.GroupSep)
		}
		b.WriteRune(r)
	}
	b.WriteString(l.DecimalSep)
	frac := minor % 100
	if frac < 10 {
		b.WriteByte('0')
	}
	b.WriteString(strconv.FormatInt(frac, 10))
	return b.String()
}

// ukPlural picks the Ukrainian noun form for n: one (1, 21…), few (2–4,
// 22–24…) or many (the rest, including 11–14).
func ukPlural(n int, one, few, many string) string {
	switch n10, n100 := n%10, n%100; {
	case n10 == 1 && n100 != 11:
		return one
	case n10 >= 2 && n10 <= 4 && (n100 < 12 || n100 > 14):
		return few
	default:
		return many
	}
}
