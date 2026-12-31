package ruta_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/require"

	"github.com/infoma-tech/ruta"
)

func render(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var b bytes.Buffer
	require.NoError(t, c.Render(ctx, &b))
	return b.String()
}

func renderErr(c templ.Component) error {
	var b bytes.Buffer
	return c.Render(context.Background(), &b)
}

func TestRequiredPropsRefuseToRender(t *testing.T) {
	cases := map[string]templ.Component{
		"IconButton":    ruta.IconButton(ruta.IconButtonProps{Icon: ruta.IconTrash}),
		"ToggleButton":  ruta.ToggleButton(ruta.ToggleButtonProps{Icon: ruta.IconEye}),
		"Input":         ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "q"}}),
		"TextArea":      ruta.TextArea(ruta.TextAreaProps{FieldProps: ruta.FieldProps{Name: "q"}}),
		"Select":        ruta.Select(ruta.SelectProps{FieldProps: ruta.FieldProps{Name: "q"}}),
		"Checkbox":      ruta.Checkbox(ruta.CheckProps{Name: "q"}),
		"Dialog":        ruta.Dialog(ruta.DialogProps{ID: "d"}),
		"ConfirmButton": ruta.ConfirmButton(ruta.ConfirmButtonProps{Question: "Delete?"}),
		"Menu":          ruta.Menu(ruta.MenuProps{ID: "m"}),
		"Table":         ruta.Table(ruta.TableProps{}),
		"Combobox":      ruta.Combobox(ruta.ComboboxProps{FieldProps: ruta.FieldProps{Name: "q"}}),
		"ComboboxSearch": ruta.Combobox(ruta.ComboboxProps{
			FieldProps: ruta.FieldProps{Name: "q", Label: "Account"}, SearchURL: "/accounts",
		}),
		"TagsInput":       ruta.TagsInput(ruta.TagsInputProps{FieldProps: ruta.FieldProps{Name: "q"}}),
		"CheckboxGroup":   ruta.CheckboxGroup(ruta.CheckboxGroupProps{}),
		"RadioGroup":      ruta.RadioGroup(ruta.RadioGroupProps{Name: "q", Options: []ruta.RadioOption{{Value: "a", Label: "A"}}}),
		"PhoneInput":      ruta.PhoneInput(ruta.PhoneInputProps{FieldProps: ruta.FieldProps{Name: "q", Label: "Phone"}}),
		"EmojiInput":      ruta.EmojiInput(ruta.EmojiInputProps{InputProps: ruta.InputProps{FieldProps: ruta.FieldProps{Name: "q", Label: "Icon"}}}),
		"CopyField":       ruta.CopyField(ruta.CopyFieldProps{FieldProps: ruta.FieldProps{Label: "Token"}, Value: "abc"}),
		"FileInput":       ruta.FileInput(ruta.FileInputProps{FieldProps: ruta.FieldProps{Name: "f"}}),
		"DateRange":       ruta.DateRange(ruta.DateRangeProps{Label: "Period", FromName: "from"}),
		"Hint":            ruta.Hint(ruta.HintProps{Title: "How it works"}),
		"SectionLayout":   ruta.SectionLayout(ruta.SectionLayoutProps{}),
		"CompactButton":   ruta.Button(ruta.ButtonProps{Compact: true}),
		"SplitView":       ruta.SplitView(ruta.SplitViewProps{}),
		"SplitViewDetail": ruta.SplitView(ruta.SplitViewProps{ListLabel: "Requests", Detail: templ.Raw("open")}),
		"ListRow":         ruta.ListRow(ruta.ListRowProps{Href: "/requests/1"}),
		"TreeItem":        ruta.Tree(ruta.TreeProps{Items: []ruta.TreeItem{{Label: "Work"}}}),
		"TreeMovable":     ruta.Tree(ruta.TreeProps{Items: []ruta.TreeItem{{Label: "Work", Href: "/work", Movable: true}}}),
		"AppShell":        ruta.AppShell(ruta.AppShellProps{TabBar: []ruta.NavItem{{Label: "Home", Href: "/", Icon: ruta.IconHome}}}),
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var missing ruta.ErrMissingProp
			require.True(t, errors.As(renderErr(c), &missing), "want ErrMissingProp")
		})
	}
}

func TestButtonDefaultsToTypeButton(t *testing.T) {
	html := render(t, context.Background(), ruta.Button(ruta.ButtonProps{}))
	require.Contains(t, html, `type="button"`)
}

func TestButtonWithHrefIsLink(t *testing.T) {
	html := render(t, context.Background(), ruta.Button(ruta.ButtonProps{Href: "/x", Variant: ruta.Primary}))
	require.Contains(t, html, `<a href="/x" class="r-btn r-btn-primary"`)
}

func TestInputLinksHintAndError(t *testing.T) {
	html := render(t, context.Background(), ruta.Input(ruta.InputProps{
		FieldProps: ruta.FieldProps{Name: "phone", Label: "Phone", Hint: "h", Error: "e"},
	}))
	require.Contains(t, html, `aria-describedby="phone-hint phone-err"`)
	require.Contains(t, html, `aria-invalid="true"`)
	require.Contains(t, html, `<label class="r-label" for="phone">`)
}

func TestDialogBindsSignal(t *testing.T) {
	html := render(t, context.Background(), ruta.Dialog(ruta.DialogProps{Signal: "editOpen", Title: "Edit"}))
	require.Contains(t, html, `id="dlg-editOpen"`)
	require.Contains(t, html, `data-on:close="$editOpen=false"`)
	require.Contains(t, html, `closedby="any"`)
	require.Contains(t, html, `aria-labelledby="dlg-editOpen-title"`)
}

func TestRouteDialogAutoshows(t *testing.T) {
	html := render(t, context.Background(), ruta.Dialog(ruta.DialogProps{Title: "T", CloseHref: "/tickets"}))
	require.Contains(t, html, `data-ruta-autoshow`)
	require.Contains(t, html, `data-ruta-close-href="/tickets"`)
}

func TestLocaleChangesComponentText(t *testing.T) {
	ctx := ruta.WithLocale(context.Background(), ruta.Ukrainian)
	html := render(t, ctx, ruta.Pagination(ruta.PaginationProps{Page: 2, PageSize: 50, Total: 120, PrevHref: "?p=1", NextHref: "?p=3"}))
	require.Contains(t, html, "51–100 з 120")
	require.Contains(t, html, "Далі")

	html = render(t, context.Background(), ruta.Pagination(ruta.PaginationProps{Page: 3, PageSize: 50, Total: 120}))
	require.Contains(t, html, "101–120 of 120")
}

func TestPaginationHiddenOnSinglePage(t *testing.T) {
	html := render(t, context.Background(), ruta.Pagination(ruta.PaginationProps{Page: 1, PageSize: 50, Total: 10}))
	require.Empty(t, html)
}

func TestNavMarksCurrentPage(t *testing.T) {
	html := render(t, context.Background(), ruta.Tabs(ruta.TabsProps{Items: []ruta.TabItem{
		{Label: "A", Href: "?a", Active: true}, {Label: "B", Href: "?b"},
	}}))
	require.Equal(t, 1, bytes.Count([]byte(html), []byte(`aria-current="page"`)))
}

func TestFormatMinor(t *testing.T) {
	require.Equal(t, "109,249.81", ruta.English.FormatMinor(10924981))
	require.Equal(t, "109 249,81", ruta.Ukrainian.FormatMinor(10924981))
	require.Equal(t, "0.05", ruta.English.FormatMinor(5))
	require.Equal(t, "−1,000.00", ruta.English.FormatMinor(-100000))
}

func TestIconNamesAllRender(t *testing.T) {
	fallback := render(t, context.Background(), ruta.Icon(ruta.IconName("no-such-icon")))
	for _, n := range ruta.IconNames {
		require.NotEqual(t, fallback, render(t, context.Background(), ruta.Icon(n)), n)
	}
}

func TestIconNamesMatchSource(t *testing.T) {
	src, err := os.ReadFile("icons.templ")
	require.NoError(t, err)
	cases := regexp.MustCompile(`case Icon\w+:`).FindAllString(string(src), -1)
	require.Len(t, ruta.IconNames, len(cases), "every icon in icons.templ belongs in IconNames")
}

func TestComboboxShowsSelectedLabelAndSubmitsValue(t *testing.T) {
	html := render(t, context.Background(), ruta.Combobox(ruta.ComboboxProps{
		FieldProps: ruta.FieldProps{Name: "account", Label: "Account"},
		Options:    []ruta.Option{{Value: "a1", Label: "Flat 1"}, {Value: "a2", Label: "Flat 2"}},
		Value:      "a2",
	}))
	require.Contains(t, html, `name="account" value="a2"`)
	require.Contains(t, html, `role="combobox"`)
	require.Contains(t, html, `value="Flat 2"`)
	require.Contains(t, html, `data-value="a2" aria-selected="true"`)
}

func TestComboboxBoundFollowsSignal(t *testing.T) {
	html := render(t, context.Background(), ruta.Combobox(ruta.ComboboxProps{
		FieldProps: ruta.FieldProps{Name: "account", Label: "Account"},
		Options:    []ruta.Option{{Value: "a1", Label: "Flat 1"}},
		Bind:       "acc",
	}))
	require.Contains(t, html, `data-bind="acc"`)
	require.Contains(t, html, `ruta-combobox-sync`)
	require.Contains(t, html, `detail: $acc`)
}

func TestComboboxServerSearchQuotesURL(t *testing.T) {
	html := render(t, context.Background(), ruta.Combobox(ruta.ComboboxProps{
		FieldProps: ruta.FieldProps{Name: "account", Label: "Account"},
		SearchURL:  "/accounts?it's", SearchSignal: "q",
	}))
	require.Contains(t, html, "data-remote")
	require.Contains(t, html, `data-bind:q`)
	require.Contains(t, html, `@get(&#39;/accounts?it\&#39;s&#39;)`)
}

func TestDateRangeBoundsEachEnd(t *testing.T) {
	html := render(t, context.Background(), ruta.DateRange(ruta.DateRangeProps{
		Label: "Period", FromName: "from", ToName: "to", FromValue: "2026-01-01", ToValue: "2026-02-01",
	}))
	require.Contains(t, html, `name="from" value="2026-01-01" aria-label="From" data-end="from" max="2026-02-01"`)
	require.Contains(t, html, `name="to" value="2026-02-01" aria-label="To" data-end="to" min="2026-01-01"`)
}

func TestNotificationCountHidesAtZeroAndCaps(t *testing.T) {
	require.Contains(t, render(t, context.Background(), ruta.NotificationCount("n", 0)), "hidden")
	require.Contains(t, render(t, context.Background(), ruta.NotificationCount("n", 250)), ">99+<")
}

func TestHintDismissedRendersClosed(t *testing.T) {
	open := render(t, context.Background(), ruta.Hint(ruta.HintProps{Key: "k", Title: "T"}))
	closed := render(t, context.Background(), ruta.Hint(ruta.HintProps{Key: "k", Title: "T", Dismissed: true}))
	require.Contains(t, open, " open")
	require.NotContains(t, closed, " open")
}

func TestAppShellNavGroupsCrumbsAndTabBar(t *testing.T) {
	html := render(t, context.Background(), ruta.AppShell(ruta.AppShellProps{
		Nav: []ruta.NavSection{{Items: []ruta.NavItem{
			{Label: "Billing", Icon: ruta.IconReceipt, Children: []ruta.NavItem{{Label: "Invoices", Href: "/invoices", Active: true}}},
			{Label: "Settings", Icon: ruta.IconSettings, Children: []ruta.NavItem{{Label: "Profile", Href: "/profile"}}},
		}}},
		Crumbs:      []ruta.Crumb{{Label: "Billing", Href: "/billing"}, {Label: "Invoices"}},
		TabBar:      []ruta.NavItem{{Label: "Home", Href: "/", Icon: ruta.IconHome}},
		TabBarLabel: "Sections",
	}))
	require.Contains(t, html, `<details class="r-nav-group" open>`)
	require.Contains(t, html, `<details class="r-nav-group">`)
	require.Contains(t, html, `<a href="/billing">Billing</a>`)
	require.Contains(t, html, `<span aria-current="page">Invoices</span>`)
	require.Contains(t, html, `<nav class="r-tabbar" aria-label="Sections">`)
}

func TestCheckboxUncheckedValueComesFirst(t *testing.T) {
	html := render(t, context.Background(), ruta.Checkbox(ruta.CheckProps{Name: "debt", Label: "In debt", Value: "1", UncheckedValue: "0"}))
	hidden := strings.Index(html, `type="hidden" name="debt" value="0"`)
	box := strings.Index(html, `type="checkbox"`)
	require.NotEqual(t, -1, hidden)
	require.Less(t, hidden, box)
}

func TestFilterBarDefaultsToLocaleLabels(t *testing.T) {
	ctx := ruta.WithLocale(context.Background(), ruta.Ukrainian)
	html := render(t, ctx, ruta.FilterBar(ruta.FilterBarProps{Action: "/tickets", ResetHref: "/tickets"}))
	require.Contains(t, html, `aria-label="Фільтри"`)
	require.Contains(t, html, `Скинути`)
}

func TestSearchInputHasIconAndNoAutocomplete(t *testing.T) {
	html := render(t, context.Background(), ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "q", Label: "Search", LabelHidden: true}, Type: ruta.InputSearch}))
	require.Contains(t, html, `class="r-search"`)
	require.Contains(t, html, `autocomplete="off"`)
	require.Contains(t, html, `spellcheck="false"`)
}

func TestInputAutocompleteIsSetOnce(t *testing.T) {
	html := render(t, context.Background(), ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "q", Label: "Search"}, Type: ruta.InputSearch, Autocomplete: ruta.AutocompleteTel}))
	require.Equal(t, 1, strings.Count(html, "autocomplete="))
	require.Contains(t, html, `autocomplete="tel"`)
	require.NotContains(t, html, " else")
}

func TestToastRegionHoldsTemplatesForScriptToasts(t *testing.T) {
	html := render(t, context.Background(), ruta.ToastRegion())
	for _, tone := range []string{"success", "info", "warning", "danger"} {
		require.Contains(t, html, `<template data-ruta-toast-template="`+tone+`">`)
	}
	require.Equal(t, 1, strings.Count(html, `role="alert"`), "only the danger template is an alert")
}

func TestNotificationOpenActionPostsIDAndHref(t *testing.T) {
	html := render(t, context.Background(), ruta.NotificationList(ruta.NotificationsMenuProps{
		OpenAction: "/notifications/open",
		Items:      []ruta.Notification{{ID: "n1", Title: "Paid", Href: "/payments/1", Unread: true}},
	}))
	require.Contains(t, html, `<form method="post" action="/notifications/open">`)
	require.Contains(t, html, `name="id" value="n1"`)
	require.Contains(t, html, `name="href" value="/payments/1"`)
	require.Contains(t, html, `id="ruta-notifications-list"`)
}

func TestTagsInputSplitLinesMarksTheField(t *testing.T) {
	plain := render(t, context.Background(), ruta.TagsInput(ruta.TagsInputProps{FieldProps: ruta.FieldProps{Name: "tags", Label: "Tags"}}))
	require.NotContains(t, plain, "data-split")
	lines := render(t, context.Background(), ruta.TagsInput(ruta.TagsInputProps{FieldProps: ruta.FieldProps{Name: "options", Label: "Options"}, Split: ruta.TagSplitLines}))
	require.Contains(t, lines, `data-split="lines"`)
}

func TestEmojiInputOffersChoicesInAPopover(t *testing.T) {
	html := render(t, context.Background(), ruta.EmojiInput(ruta.EmojiInputProps{
		InputProps: ruta.InputProps{FieldProps: ruta.FieldProps{ID: "icon", Name: "icon", Label: "Icon"}, Bind: "cIcon"},
		Choices:    []string{"📦", "🔧"},
	}))
	require.Contains(t, html, `popovertarget="icon-emoji"`)
	require.Contains(t, html, `id="icon-emoji" class="r-emoji-pop" popover`)
	require.Contains(t, html, `data-value="🔧"`)
	require.Contains(t, html, `data-bind="cIcon"`)
}

func TestRadioGroupChecksTheValueOrBinds(t *testing.T) {
	opts := []ruta.RadioOption{{Value: "a", Label: "A"}, {Value: "b", Label: "B", Description: "Second"}}
	html := render(t, context.Background(), ruta.RadioGroup(ruta.RadioGroupProps{Legend: "Pick", Name: "p", Options: opts, Value: "b", Variant: ruta.RadioTiles}))
	require.Contains(t, html, `class="r-choice-group r-radio-tiles"`)
	require.Contains(t, html, `value="b" checked`)
	require.NotContains(t, html, `value="a" checked`)
	require.Contains(t, html, `<span class="r-check-desc">Second</span>`)

	html = render(t, context.Background(), ruta.RadioGroup(ruta.RadioGroupProps{Legend: "Pick", Name: "p", Options: opts, Value: "b", Bind: "pick"}))
	require.Contains(t, html, `data-bind="pick"`)
	require.NotContains(t, html, `checked`)
}

func TestAttrsClassJoinsComponentClass(t *testing.T) {
	a := templ.Attributes{"class": "mine", "data-x": "1"}
	for name, c := range map[string]templ.Component{
		"Button":   ruta.Button(ruta.ButtonProps{Attrs: a}),
		"Input":    ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "n", Label: "L"}, Attrs: a}),
		"Checkbox": ruta.Checkbox(ruta.CheckProps{Name: "c", Label: "L", Attrs: a}),
		"Card":     ruta.Card(ruta.CardProps{Attrs: a}),
		"Stack":    ruta.Stack(ruta.StackProps{Attrs: a}),
	} {
		html := render(t, context.Background(), c)
		require.Regexp(t, `class="r-[^"]* mine"`, html, name)
		require.Contains(t, html, `data-x="1"`, name)
		require.NotContains(t, html, `class="mine"`, name)
	}
}

func TestSplitViewShowsEmptyOnlyWhileNothingIsOpen(t *testing.T) {
	props := ruta.SplitViewProps{ListLabel: "Requests", Empty: templ.Raw("nothing open")}
	closed := render(t, context.Background(), ruta.SplitView(props))
	require.Contains(t, closed, "nothing open")
	require.NotContains(t, closed, "r-split-open")

	props.Detail, props.DetailLabel = templ.Raw("a request"), "Request"
	open := render(t, context.Background(), ruta.SplitView(props))
	require.Contains(t, open, "a request")
	require.Contains(t, open, "r-split-open")
	require.NotContains(t, open, "nothing open")
}

func TestListRowSaysItsStateInTheLink(t *testing.T) {
	ctx := ruta.WithLocale(context.Background(), ruta.Ukrainian)
	html := render(t, ctx, ruta.ListRow(ruta.ListRowProps{
		Href: "/requests/1", Title: "Марія", Unread: true, Current: true,
		Select: ruta.CheckProps{Name: "request", Value: "1", Label: "Вибрати звернення"},
	}))
	require.Regexp(t, `<a [^>]*aria-current="true"[^>]*>.*<span class="r-sr-only">Непрочитане\. </span>\s*Марія`, html)
	require.Contains(t, html, `class="r-check-label r-sr-only"`)

	plain := render(t, ctx, ruta.ListRow(ruta.ListRowProps{Href: "/requests/1", Title: "Марія"}))
	require.NotContains(t, plain, "aria-current")
	require.NotContains(t, plain, "checkbox")
	require.NotContains(t, plain, "Непрочитане")
}

func TestFileListRemovesByName(t *testing.T) {
	html := render(t, context.Background(), ruta.FileList(ruta.FileListProps{Items: []ruta.FileItem{
		{Name: "a.pdf", Href: "/files/1", InputName: "keep", InputValue: "1", Remove: templ.Attributes{"data-remove": true}},
		{Name: "b.pdf"},
	}}))
	require.Contains(t, html, `<input type="hidden" name="keep" value="1">`)
	require.Contains(t, html, `aria-label="Remove a.pdf"`)
	require.NotContains(t, html, `aria-label="Remove b.pdf"`)
	require.Contains(t, html, `aria-label="Files"`)
	require.Empty(t, render(t, context.Background(), ruta.FileList(ruta.FileListProps{})))
}

func TestTreeOpensTheRowsAroundTheCurrentOne(t *testing.T) {
	tree := func(current bool) string {
		return render(t, context.Background(), ruta.Tree(ruta.TreeProps{Items: []ruta.TreeItem{
			{Label: "Work", Href: "/work", Collapsed: true, Items: []ruta.TreeItem{{Label: "Bills", Href: "/bills", Current: current}}},
		}}))
	}
	require.Contains(t, tree(true), `<details class="r-tree-toggle" open`)
	require.Contains(t, tree(true), `aria-current="page"`)
	require.NotContains(t, tree(false), `<details class="r-tree-toggle" open`)
	require.Contains(t, tree(false), `<summary aria-label="Items in Work">`)
}

func TestTreeCanBeDraggedOnlyWhereItSaysSo(t *testing.T) {
	plain := render(t, context.Background(), ruta.Tree(ruta.TreeProps{Items: []ruta.TreeItem{{Label: "Work", Href: "/work"}}}))
	require.NotContains(t, plain, "draggable")
	require.NotContains(t, plain, "r-tree-top")

	html := render(t, context.Background(), ruta.Tree(ruta.TreeProps{Items: []ruta.TreeItem{
		{Label: "Inbox", Href: "/inbox", ID: "inbox", Accepts: true},
		{Label: "Work", Href: "/work", ID: "work", Movable: true},
	}}))
	require.Contains(t, html, `data-ruta-tree-id="inbox" data-ruta-tree-accepts draggable="false"`)
	require.Contains(t, html, `data-ruta-tree-id="work" draggable="true"`)
	require.Contains(t, html, "Drop here for the top level")
}
