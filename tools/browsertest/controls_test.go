package browsertest

import (
	"context"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/stretchr/testify/require"
)

func do(t *testing.T, ctx context.Context, steps ...chromedp.Action[chromedp.Void]) {
	t.Helper()
	require.NoError(t, chromedp.Do(ctx, append(steps, chromedp.Sleep(100*time.Millisecond))...))
}

func TestComboboxFiltersAndPicksWithKeyboard(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	do(t, ctx,
		chromedp.Focus(chromedp.CSS("#resident")),
		chromedp.SetValue(chromedp.CSS("#resident"), ""),
		chromedp.SendKeys(chromedp.CSS("#resident"), "vas"),
	)
	require.Equal(t, "true", eval[string](t, ctx, `document.getElementById("resident").getAttribute("aria-expanded")`))
	require.Equal(t, []string{"Vasyl Sydorenko"}, eval[[]string](t, ctx,
		`[...document.querySelectorAll("#resident-list [role=option]:not([hidden])")].map(o => o.textContent.trim())`))
	require.Empty(t, eval[string](t, ctx, `document.querySelector("[name=resident]").value`), "typing clears the chosen value")

	press(t, ctx, kb.ArrowDown)
	require.Equal(t, "resident-opt-2", eval[string](t, ctx, `document.getElementById("resident").getAttribute("aria-activedescendant")`))

	press(t, ctx, kb.Enter)
	require.Equal(t, []string{"Vasyl Sydorenko", "2", "false"}, eval[[]string](t, ctx, `(() => {
		const input = document.getElementById("resident");
		return [input.value, document.querySelector("[name=resident]").value, String(document.getElementById("resident-list").matches(":popover-open"))];
	})()`))
}

func TestComboboxDropsTextThatNamesNoOption(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	do(t, ctx,
		chromedp.Focus(chromedp.CSS("#resident")),
		chromedp.SetValue(chromedp.CSS("#resident"), ""),
		chromedp.SendKeys(chromedp.CSS("#resident"), "nobody"),
	)
	require.Equal(t, "false", eval[string](t, ctx, `String(document.querySelector("#resident-list .r-option-empty").hidden)`), "an empty list says so")

	do(t, ctx, chromedp.Focus(chromedp.CSS("#code")))
	require.Equal(t, []string{"", ""}, eval[[]string](t, ctx,
		`[document.getElementById("resident").value, document.querySelector("[name=resident]").value]`))
}

func TestPhoneInputGroupsDigitsAndSendsTheFullNumber(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	do(t, ctx, chromedp.SendKeys(chromedp.CSS("#mobile"), "0501234567"))
	require.Equal(t, "50 123 45 67", eval[string](t, ctx, `document.getElementById("mobile").value`), "the trunk 0 is dropped")
	require.Equal(t, "+380501234567", eval[string](t, ctx, `(() => {
		const form = document.createElement("form");
		document.body.append(form);
		form.append(document.querySelector("[data-ruta-phone]").closest(".r-field"));
		return new FormData(form).get("mobile");
	})()`))

	eval[bool](t, ctx, `(() => { document.getElementById("mobile").value = "+38 (050) 765-43-21"; return true; })()`)
	require.Equal(t, "50 765 43 21", eval[string](t, ctx, `document.getElementById("mobile").value`), "a pasted or autofilled number in any form")
}

func TestPhoneInputReportsAnIncompleteNumberAfterLeaving(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	do(t, ctx, chromedp.SendKeys(chromedp.CSS("#mobile"), "5012"))
	require.True(t, eval[bool](t, ctx, `document.getElementById("mobile-phone-err").hidden`), "no error while typing")

	do(t, ctx, chromedp.Focus(chromedp.CSS("#code")))
	require.Equal(t, []string{"false", "true", "Enter all 9 digits after +380"}, eval[[]string](t, ctx, `(() => {
		const input = document.getElementById("mobile"), err = document.getElementById("mobile-phone-err");
		return [String(err.hidden), input.getAttribute("aria-invalid"), input.validationMessage];
	})()`))
}

func TestTagsInputAddsAndRemovesValues(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	tags := func() []string {
		return eval[[]string](t, ctx, `[...document.querySelectorAll("[data-ruta-tags] input[type=hidden]")].map(i => i.value)`)
	}
	require.Equal(t, []string{"billing", "urgent"}, tags())

	do(t, ctx, chromedp.SendKeys(chromedp.CSS(".r-tags-input"), "water,"))
	do(t, ctx, chromedp.SendKeys(chromedp.CSS(".r-tags-input"), "billing"+kb.Enter))
	require.Equal(t, []string{"billing", "urgent", "water"}, tags(), "a comma ends a tag; a repeat is skipped")

	press(t, ctx, kb.Backspace)
	require.Equal(t, []string{"billing", "urgent"}, tags(), "Backspace in the empty field removes the last tag")

	do(t, ctx, chromedp.Click(chromedp.CSS(`.r-tag-x[aria-label="Remove billing"]`)))
	require.Equal(t, []string{"urgent"}, tags())
	require.True(t, eval[bool](t, ctx, `document.activeElement.matches(".r-tags-input")`), "focus goes back to the field")
}

func TestConfirmAsksAndAnswers(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	ask := `(() => {
		window.answer = null;
		document.dispatchEvent(new CustomEvent("ruta:confirm", { detail: {
			question: "Delete <b>it</b>?", label: "Delete", tone: "danger", answer: (ok) => { window.answer = ok; },
		}}));
		return true;
	})()`

	eval[bool](t, ctx, ask)
	require.Equal(t, []string{"true", "Delete <b>it</b>?", "Cancel", "true"}, eval[[]string](t, ctx, `(() => {
		const d = document.getElementById("ruta-confirm");
		return [String(d.open), d.querySelector("#ruta-confirm-q").textContent, document.activeElement.textContent.trim(),
			String(d.querySelector("[data-ruta-confirm-ok]").classList.contains("r-btn-danger"))];
	})()`), "the question goes in as text, and focus starts on Cancel")

	press(t, ctx, kb.Escape)
	require.Equal(t, "false", eval[string](t, ctx, `String(window.answer)`), "Esc is a no")

	eval[bool](t, ctx, ask)
	do(t, ctx, chromedp.Click(chromedp.CSS("[data-ruta-confirm-ok]")))
	require.Equal(t, []string{"true", "false"}, eval[[]string](t, ctx,
		`[String(window.answer), String(document.getElementById("ruta-confirm").open)]`))
}

func TestConfirmButtonHoldsTheSubmitUntilConfirmed(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	eval[bool](t, ctx, `(() => {
		window.submitted = 0;
		const form = document.querySelector("button[data-ruta-confirm]").form;
		form.addEventListener("submit", (e) => { e.preventDefault(); window.submitted++; });
		return true;
	})()`)

	do(t, ctx, chromedp.Click(chromedp.CSS("button[data-ruta-confirm]")))
	require.Equal(t, []string{"0", "true"}, eval[[]string](t, ctx,
		`[String(window.submitted), String(document.getElementById("ruta-confirm").open)]`))

	do(t, ctx, chromedp.Click(chromedp.CSS("[data-ruta-confirm-cancel]")))
	require.Equal(t, 0, eval[int](t, ctx, `window.submitted`))

	do(t, ctx, chromedp.Click(chromedp.CSS("button[data-ruta-confirm]")))
	do(t, ctx, chromedp.Click(chromedp.CSS("[data-ruta-confirm-ok]")))
	require.Equal(t, 1, eval[int](t, ctx, `window.submitted`))
}

func TestThemeToggleCyclesAndRemembers(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	state := func() []string {
		return eval[[]string](t, ctx, `[document.documentElement.dataset.themePref || "system", document.documentElement.dataset.theme,
			document.querySelector("[data-ruta-theme-toggle]").getAttribute("aria-label")]`)
	}
	eval[bool](t, ctx, `(() => { localStorage.removeItem("ruta-theme"); return true; })()`)

	do(t, ctx, chromedp.Click(chromedp.CSS("[data-ruta-theme-toggle]")))
	require.Equal(t, []string{"light", "light", "Theme: Light"}, state())

	do(t, ctx, chromedp.Click(chromedp.CSS("[data-ruta-theme-toggle]")))
	require.Equal(t, []string{"dark", "dark", "Theme: Dark"}, state())

	do(t, ctx, chromedp.Reload())
	require.Equal(t, []string{"dark", "dark", "Theme: Dark"}, state(), "the choice survives a reload")

	do(t, ctx, chromedp.Click(chromedp.CSS("[data-ruta-theme-toggle]")))
	require.Equal(t, "system", state()[0])
	require.Empty(t, eval[string](t, ctx, `localStorage.getItem("ruta-theme") ?? ""`), "system is the default and is not stored")
}

func TestCommandPaletteOpensWithShortcutAndRunsACommand(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	do(t, ctx, chromedp.KeyEvent("k", chromedp.KeyModifiers(chromedp.ModifierCtrl)))
	require.True(t, eval[bool](t, ctx, `document.getElementById("ruta-command").open`))
	require.True(t, eval[bool](t, ctx, `document.activeElement.matches(".r-command-input")`))

	do(t, ctx, chromedp.SendKeys(chromedp.CSS(".r-command-input"), "resid"))
	require.Equal(t, []string{"Residents"}, eval[[]string](t, ctx,
		`[...document.querySelectorAll("#ruta-command-list [role=option]")].filter(o => !o.closest("[hidden]")).map(o => o.textContent.trim())`))

	press(t, ctx, kb.Enter)
	require.Equal(t, []string{"false", "#app-controls"}, eval[[]string](t, ctx,
		`[String(document.getElementById("ruta-command").open), location.hash]`))
}

func TestPasswordRevealTogglesTheField(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	state := func() []string {
		return eval[[]string](t, ctx, `(() => { const b = document.querySelector("[data-ruta-reveal]");
			return [document.getElementById("password").type, b.getAttribute("aria-pressed"), b.getAttribute("aria-label")]; })()`)
	}

	do(t, ctx, chromedp.Click(chromedp.CSS("[data-ruta-reveal]")))
	require.Equal(t, []string{"text", "true", "Hide password"}, state())

	do(t, ctx, chromedp.Click(chromedp.CSS("[data-ruta-reveal]")))
	require.Equal(t, []string{"password", "false", "Show password"}, state())
}
