package browsertest

import (
	"context"
	_ "embed"
	"fmt"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/stretchr/testify/require"
)

//go:embed testdata/axe/axe.min.js
var axeSource string

type axeViolation struct {
	ID, Impact, Help string
	Nodes            []struct{ Target, Summary string }
}

func audit(t *testing.T, ctx context.Context) {
	t.Helper()
	require.NoError(t, chromedp.Do(ctx, chromedp.Evaluate[chromedp.Void](axeSource)))

	violations, err := chromedp.Run(ctx, chromedp.Evaluate[[]axeViolation](`(async () => {
		await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
		await Promise.all(document.getAnimations()
			.filter((a) => a.effect.getComputedTiming().endTime !== Infinity)
			.map((a) => a.finished.catch(() => {})));
		const result = await axe.run(document, {
			runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22a", "wcag22aa", "best-practice"] },
			resultTypes: ["violations"],
		});
		return result.violations.map((v) => ({
			id: v.id, impact: v.impact, help: v.help,
			nodes: v.nodes.map((n) => ({ target: n.target.join(" "), summary: n.failureSummary.replace(/\s+/g, " ") })),
		}));
	})()`, chromedp.EvalAwaitPromise))
	require.NoError(t, err)

	if len(violations) == 0 {
		return
	}
	var report strings.Builder
	for _, v := range violations {
		fmt.Fprintf(&report, "\n%s (%s): %s", v.ID, v.Impact, v.Help)
		for _, n := range v.Nodes {
			fmt.Fprintf(&report, "\n    %s\n        %s", n.Target, n.Summary)
		}
	}
	t.Fatalf("axe found %d violated rules:%s", len(violations), report.String())
}

func setTheme(t *testing.T, ctx context.Context, theme string) {
	t.Helper()
	t.Cleanup(func() { eval[bool](t, ctx, `(() => { localStorage.removeItem("ruta-theme"); return true; })()`) })
	require.Equal(t, theme, eval[string](t, ctx, `(() => {
		document.dispatchEvent(new CustomEvent("ruta:theme", { detail: { pref: `+jsString(theme)+` } }));
		return document.documentElement.dataset.theme;
	})()`))
}

func TestAxeFindsNoViolations(t *testing.T) {
	wide := pageParams{Width: 1280, Height: 900}
	narrow := pageParams{Width: 390, Height: 800}

	states := []struct {
		name   string
		widths []pageParams
		open   []chromedp.Action[chromedp.Void]
		opened string
	}{
		{name: "page", widths: []pageParams{wide, narrow}},
		{
			name:   "smereka brand",
			widths: []pageParams{wide},
			open:   []chromedp.Action[chromedp.Void]{script(`document.documentElement.dataset.brand = "smereka"`)},
			opened: `document.documentElement.dataset.brand === "smereka"`,
		},
		{
			name:   "dialog",
			widths: []pageParams{wide, narrow},
			open:   []chromedp.Action[chromedp.Void]{script(`document.getElementById("new-tariff").showModal()`)},
			opened: `document.getElementById("new-tariff").open`,
		},
		{
			name:   "command palette",
			widths: []pageParams{wide, narrow},
			open:   []chromedp.Action[chromedp.Void]{chromedp.KeyEvent("k", chromedp.KeyModifiers(chromedp.ModifierCtrl))},
			opened: `document.getElementById("ruta-command").open`,
		},
		{
			name:   "menu",
			widths: []pageParams{wide, narrow},
			open:   []chromedp.Action[chromedp.Void]{chromedp.Click(chromedp.CSS(`button[popovertarget="demo-menu"]`))},
			opened: `document.getElementById("demo-menu").matches(":popover-open")`,
		},
		{
			name:   "combobox",
			widths: []pageParams{wide, narrow},
			open: []chromedp.Action[chromedp.Void]{
				chromedp.Focus(chromedp.CSS("#resident")),
				chromedp.KeyEvent(kb.ArrowDown),
			},
			opened: `document.getElementById("resident-list").matches(":popover-open")`,
		},
		{
			name:   "confirm",
			widths: []pageParams{wide, narrow},
			open:   []chromedp.Action[chromedp.Void]{script(`document.querySelector("button[data-ruta-confirm]").click()`)},
			opened: `document.getElementById("ruta-confirm").open`,
		},
		{
			name:   "notifications",
			widths: []pageParams{wide, narrow},
			open:   []chromedp.Action[chromedp.Void]{chromedp.Click(chromedp.CSS(".r-bell"))},
			opened: `document.getElementById("ruta-notifications").matches(":popover-open")`,
		},
		{
			name:   "navigation drawer",
			widths: []pageParams{narrow},
			open:   []chromedp.Action[chromedp.Void]{script(`document.getElementById("ruta-nav").showPopover()`)},
			opened: `document.getElementById("ruta-nav").matches(":popover-open")`,
		},
	}

	for _, theme := range []string{"light", "dark"} {
		for _, s := range states {
			for _, size := range s.widths {
				t.Run(fmt.Sprintf("%s/%s/%d", theme, s.name, size.Width), func(t *testing.T) {
					ctx := openShowcase(t, size)
					setTheme(t, ctx, theme)
					if s.open != nil {
						do(t, ctx, s.open...)
						require.True(t, eval[bool](t, ctx, s.opened), "%s did not open", s.name)
					}

					audit(t, ctx)
				})
			}
		}
	}
}

func script(js string) chromedp.Action[chromedp.Void] {
	return chromedp.Evaluate[chromedp.Void](js)
}
