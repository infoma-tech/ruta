package browsertest

import (
	"context"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/stretchr/testify/require"
)

func waitUntil(t *testing.T, ctx context.Context, js string) {
	t.Helper()
	require.Eventually(t, func() bool {
		v, err := chromedp.Run(ctx, chromedp.Evaluate[bool](js))
		return err == nil && v
	}, 3*time.Second, 50*time.Millisecond, "condition never held: %s", js)
}

func stubClipboard(t *testing.T, ctx context.Context, writeText string) {
	t.Helper()
	eval[bool](t, ctx, `(() => {
		window.copied = null;
		Object.defineProperty(navigator, "clipboard", { configurable: true, value: {
			writeText: (text) => { window.copied = text; return `+writeText+`; },
		}});
		return true;
	})()`)
}

func TestEmojiPickFillsFieldAndCloses(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	eval[bool](t, ctx, `(() => {
		window.inputs = 0;
		document.getElementById("icon").addEventListener("input", () => window.inputs++);
		return true;
	})()`)

	do(t, ctx, chromedp.Click(chromedp.CSS(".r-emoji-btn")))
	waitUntil(t, ctx, `document.querySelector(".r-emoji-btn").getAttribute("aria-expanded") === "true"`)
	do(t, ctx, chromedp.Click(chromedp.CSS(".r-emoji-opt:nth-child(2)")))

	require.Equal(t, []string{"🔧", "1", "false", "icon"}, eval[[]string](t, ctx, `(() => [
		document.getElementById("icon").value,
		String(window.inputs),
		String(document.getElementById("icon-emoji").matches(":popover-open")),
		document.activeElement.id,
	])()`))
}

func TestEmojiArrowKeysMoveBetweenChoices(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	focusedIndex := `[...document.querySelectorAll("#icon-emoji .r-emoji-opt")].indexOf(document.activeElement)`

	do(t, ctx, chromedp.Click(chromedp.CSS(".r-emoji-btn")))
	waitUntil(t, ctx, `document.activeElement.matches("#icon-emoji .r-emoji-opt")`)
	require.Equal(t, 0, eval[int](t, ctx, focusedIndex), "the current choice is the first one")

	for _, s := range []struct {
		key  string
		want int
	}{
		{kb.ArrowRight, 1},
		{kb.ArrowLeft, 0},
		{kb.End, 11},
		{kb.Home, 0},
	} {
		press(t, ctx, s.key)
		require.Equal(t, s.want, eval[int](t, ctx, focusedIndex), "after %q", s.key)
	}
}

func TestEmojiAriaExpandedFollowsThePicker(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	expanded := `document.querySelector(".r-emoji-btn").getAttribute("aria-expanded")`
	require.Equal(t, "false", eval[string](t, ctx, expanded))

	do(t, ctx, chromedp.Click(chromedp.CSS(".r-emoji-btn")))
	waitUntil(t, ctx, expanded+` === "true"`)

	press(t, ctx, kb.Escape)
	waitUntil(t, ctx, expanded+` === "false"`)
}

func TestCopyFieldCopiesValueAndShowsLabel(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	stubClipboard(t, ctx, "Promise.resolve()")
	label := `document.querySelector('[data-ruta-copy="api-token"] span').textContent`

	do(t, ctx, chromedp.Click(chromedp.CSS(`[data-ruta-copy="api-token"]`)))
	waitUntil(t, ctx, label+` === "Copied"`)
	require.Equal(t, "rt_live_7f3a9c2e41b8d6", eval[string](t, ctx, `window.copied`))

	waitUntil(t, ctx, label+` === "Copy"`)
}

func TestCopyFieldSelectsTextWhenClipboardIsBlocked(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	stubClipboard(t, ctx, `Promise.reject(new Error("blocked"))`)

	do(t, ctx, chromedp.Click(chromedp.CSS(`[data-ruta-copy="api-token"]`)))
	waitUntil(t, ctx, `document.querySelector('[data-ruta-copy="api-token"] span').textContent === "Copy failed — select and copy by hand"`)
	require.True(t, eval[bool](t, ctx, `(() => {
		const f = document.getElementById("api-token");
		return f.selectionStart === 0 && f.selectionEnd === f.value.length;
	})()`), "the whole value is selected for copying by hand")
}

func TestDateRangeStartLimitsTheEnd(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	eval[bool](t, ctx, `(() => {
		const from = document.querySelector("input[data-end=from]");
		from.value = "2026-01-10";
		from.dispatchEvent(new Event("change", { bubbles: true }));
		return true;
	})()`)
	require.Equal(t, []string{"2026-01-10", "2026-01-31"}, eval[[]string](t, ctx,
		`[document.querySelector("input[data-end=to]").min, document.querySelector("input[data-end=from]").max]`), "the end cannot be before the start; the start keeps the end's bound")
}

func TestDateRangeEndLimitsTheStart(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	eval[bool](t, ctx, `(() => {
		const to = document.querySelector("input[data-end=to]");
		to.value = "2026-06-30";
		to.dispatchEvent(new Event("change", { bubbles: true }));
		return true;
	})()`)
	require.Equal(t, []string{"2026-06-30", "2026-01-01"}, eval[[]string](t, ctx,
		`[document.querySelector("input[data-end=from]").max, document.querySelector("input[data-end=to]").min]`))
}

func TestDateRangeClearingADateRestoresTheOuterBound(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	change := func(name, value string) {
		eval[bool](t, ctx, `(() => {
			const input = document.querySelector("input[data-end=`+name+`]");
			input.value = "`+value+`";
			input.dispatchEvent(new Event("change", { bubbles: true }));
			return true;
		})()`)
	}

	change("from", "2026-01-10")
	change("from", "")
	require.Equal(t, "2026-01-01", eval[string](t, ctx, `document.querySelector("input[data-end=to]").min`), "clearing the start restores the range's Min")

	change("to", "2026-06-30")
	change("to", "")
	require.Equal(t, "2026-12-31", eval[string](t, ctx, `document.querySelector("input[data-end=from]").max`), "clearing the end restores the range's Max")
}

func TestFilterBarSubmitsWhileTyping(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	do(t, ctx, chromedp.Focus(chromedp.CSS("#q")), chromedp.SendKeys(chromedp.CSS("#q"), "Maria"))
	waitUntil(t, ctx, `location.search === "?q=Maria"`)
}

func TestFilterBarLeavesEmptyFieldsOutOfTheURL(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	do(t, ctx, chromedp.Focus(chromedp.CSS("#q")), chromedp.SendKeys(chromedp.CSS("#q"), "Maria"))
	waitUntil(t, ctx, `location.search === "?q=Maria"`)

	do(t, ctx, chromedp.Focus(chromedp.CSS("#q")))
	for range 5 {
		press(t, ctx, kb.Backspace)
	}
	waitUntil(t, ctx, `location.search === ""`)
}

func TestFilterBarReturnsFocusToTheFieldAfterReload(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	do(t, ctx, chromedp.Focus(chromedp.CSS("#q")), chromedp.SendKeys(chromedp.CSS("#q"), "Maria"))
	waitUntil(t, ctx, `location.search === "?q=Maria"`)

	waitUntil(t, ctx, `document.activeElement?.id === "q" && document.activeElement.selectionStart === document.activeElement.value.length`)
}

func openFreshHint(t *testing.T) context.Context {
	t.Helper()
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	eval[bool](t, ctx, `(() => { localStorage.removeItem("ruta-hint:showcase-invoices"); return true; })()`)
	do(t, ctx, chromedp.Reload())
	return ctx
}

func TestHintGotItCollapsesAndStaysCollapsedAfterReload(t *testing.T) {
	ctx := openFreshHint(t)
	require.True(t, eval[bool](t, ctx, `document.querySelector("[data-ruta-hint]").open`), "the hint starts open")

	do(t, ctx, chromedp.Click(chromedp.CSS("[data-ruta-hint-hide]")))
	require.Equal(t, []string{"false", "1"}, eval[[]string](t, ctx,
		`[String(document.querySelector("[data-ruta-hint]").open), localStorage.getItem("ruta-hint:showcase-invoices")]`))

	do(t, ctx, chromedp.Reload())
	require.False(t, eval[bool](t, ctx, `document.querySelector("[data-ruta-hint]").open`), "the hint stays collapsed after a reload")
}

func TestHintOpenedByHandForgetsGotIt(t *testing.T) {
	ctx := openFreshHint(t)
	do(t, ctx, chromedp.Click(chromedp.CSS("[data-ruta-hint-hide]")))
	do(t, ctx, chromedp.Reload())

	do(t, ctx, chromedp.Click(chromedp.CSS("[data-ruta-hint] summary")))
	waitUntil(t, ctx, `document.querySelector("[data-ruta-hint]").open === true`)
	require.True(t, eval[bool](t, ctx, `localStorage.getItem("ruta-hint:showcase-invoices") === null`))

	do(t, ctx, chromedp.Reload())
	require.True(t, eval[bool](t, ctx, `document.querySelector("[data-ruta-hint]").open`), "opening it by hand is remembered")
}

func TestToastEventShowsMessageAsText(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	eval[bool](t, ctx, `(() => {
		document.dispatchEvent(new CustomEvent("ruta:toast", { detail: { tone: "info", message: "Saved <b>now</b>" } }));
		return true;
	})()`)
	require.Equal(t, []string{"Saved <b>now</b>", "0"}, eval[[]string](t, ctx, `(() => [
		document.querySelector("#ruta-toasts .r-toast-msg").textContent,
		String(document.querySelectorAll("#ruta-toasts .r-toast b").length),
	])()`))
}

func TestToastDismissButtonRemovesIt(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	eval[bool](t, ctx, `(() => {
		document.dispatchEvent(new CustomEvent("ruta:toast", { detail: { tone: "success", message: "Saved" } }));
		return true;
	})()`)

	do(t, ctx, chromedp.Click(chromedp.CSS("#ruta-toasts .r-toast-x")))
	waitUntil(t, ctx, `document.querySelectorAll("#ruta-toasts .r-toast").length === 0`)
}

func TestToastsClearEventRemovesAll(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	eval[bool](t, ctx, `(() => {
		document.dispatchEvent(new CustomEvent("ruta:toast", { detail: { tone: "success", message: "Saved" } }));
		document.dispatchEvent(new CustomEvent("ruta:toast", { detail: { tone: "warning", message: "Careful" } }));
		return true;
	})()`)
	require.Equal(t, "2", eval[string](t, ctx, `String(document.querySelectorAll("#ruta-toasts .r-toast").length)`))

	eval[bool](t, ctx, `document.dispatchEvent(new CustomEvent("ruta:toasts-clear")), true`)
	require.Equal(t, "0", eval[string](t, ctx, `String(document.querySelectorAll("#ruta-toasts .r-toast").length)`))
}

func TestToastsClearEventRemovesToastsShownInTheSameTask(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	eval[bool](t, ctx, `(() => {
		document.dispatchEvent(new CustomEvent("ruta:toast", { detail: { tone: "success", message: "Saved" } }));
		document.dispatchEvent(new CustomEvent("ruta:toasts-clear"));
		return true;
	})()`)
	require.Equal(t, 0, eval[int](t, ctx, `document.querySelectorAll(".r-toast").length`))
}

func TestStackedTableCellsCarryTheirColumnLabel(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 390, Height: 800})

	require.Equal(t, []string{"Account", "Resident", "Status", "Debt", ""}, eval[[]string](t, ctx, `
		[...document.querySelector("table.r-table-stack tbody tr").children].map(c => c.dataset.label)`))
	require.Equal(t, `"Resident"`, eval[string](t, ctx,
		`getComputedStyle(document.querySelector("table.r-table-stack tbody tr td"), "::before").content`), "the label is shown before the value")
}

func TestStackedTableRestoresTableRoles(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 390, Height: 800})

	require.Equal(t, []string{"table", "rowgroup", "columnheader", "row", "cell"}, eval[[]string](t, ctx, `(() => {
		const table = document.querySelector("table.r-table-stack");
		return [
			table.getAttribute("role"),
			table.querySelector("tbody").getAttribute("role"),
			table.querySelector("thead th").getAttribute("role"),
			table.querySelector("tbody tr").getAttribute("role"),
			table.querySelector("tbody tr td").getAttribute("role"),
		];
	})()`))
}

func TestMapPinAppliesItsColor(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	require.Equal(t, "#2563eb", eval[string](t, ctx,
		`document.querySelector('[data-ruta-pin-color="#2563eb"]').style.getPropertyValue("--r-pin")`))
}

func TestMapPinIgnoresAColorThatIsNotHex(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	eval[bool](t, ctx, `(() => {
		for (const color of ["javascript:alert(1)", "#abc"]) {
			const pin = document.createElement("span");
			pin.className = "r-map-pin";
			pin.dataset.rutaPinColor = color;
			document.body.append(pin);
		}
		return true;
	})()`)

	waitUntil(t, ctx, `document.querySelector('[data-ruta-pin-color="#abc"]').style.getPropertyValue("--r-pin") === "#abc"`)
	require.Empty(t, eval[string](t, ctx,
		`document.querySelector('[data-ruta-pin-color="javascript:alert(1)"]').style.getPropertyValue("--r-pin")`))
}

func TestNavScrollsToACurrentItemOutOfView(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	eval[bool](t, ctx, `(() => {
		const box = document.createElement("div");
		box.style.cssText = "display:flex;flex-direction:column;height:200px";
		const nav = document.createElement("nav");
		nav.className = "r-nav";
		for (let i = 0; i < 40; i++) {
			const a = document.createElement("a");
			a.className = "r-nav-item";
			a.href = "#item-" + i;
			a.textContent = "Item " + i;
			if (i === 30) a.setAttribute("aria-current", "page");
			nav.append(a);
		}
		box.append(nav);
		document.body.append(box);
		window.testNav = nav;
		return true;
	})()`)

	waitUntil(t, ctx, `window.testNav.scrollTop > 0`)
	require.Equal(t, []bool{true, true}, eval[[]bool](t, ctx, `(() => {
		const nav = window.testNav, item = nav.querySelector('[aria-current="page"]');
		const r = item.getBoundingClientRect(), b = nav.getBoundingClientRect();
		return [nav.scrollHeight > nav.clientHeight, r.top >= b.top && r.bottom <= b.bottom];
	})()`), "the current item ends up inside the navigation")
}
