package browsertest

import (
	"context"
	"fmt"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/stretchr/testify/require"
)

func openPage(t *testing.T, p pageParams, path string) context.Context {
	t.Helper()
	ctx := openShowcase(t, p)
	do(t, ctx, chromedp.Navigate(showcaseURL+path))
	return ctx
}

func shown(t *testing.T, ctx context.Context, selector string) bool {
	t.Helper()
	return eval[bool](t, ctx, `document.querySelector(`+jsString(selector)+`)?.checkVisibility({ visibilityProperty: true }) ?? false`)
}

func TestSplitViewShowsOnePaneWhereTwoDoNotFit(t *testing.T) {
	for _, tc := range []struct {
		size                pageParams
		path                string
		list, detail, empty bool
	}{
		{wide, "requests", true, false, true},
		{wide, "requests?open=1", true, true, false},
		{narrow, "requests", true, false, false},
		{narrow, "requests?open=1", false, true, false},
	} {
		t.Run(fmt.Sprintf("%s/%d", tc.path, tc.size.Width), func(t *testing.T) {
			ctx := openPage(t, tc.size, tc.path)

			require.Equal(t, tc.list, shown(t, ctx, ".r-split-list"), "list")
			require.Equal(t, tc.detail, shown(t, ctx, ".r-split-detail"), "detail")
			require.Equal(t, tc.empty, shown(t, ctx, ".r-split-empty"), "empty")
		})
	}
}

func TestSplitViewFillsThePageAndScrollsInside(t *testing.T) {
	for _, size := range []pageParams{wide, narrow, {Width: 280, Height: 600}} {
		t.Run(fmt.Sprint(size.Width), func(t *testing.T) {
			ctx := openPage(t, size, "requests")

			got := eval[map[string]int](t, ctx, `(() => {
				const list = document.querySelector(".r-split-list"), rows = list.querySelector(".r-list");
				for (let i = 0; i < 6; i++) rows.append(...[...rows.children].map((r) => r.cloneNode(true)));
				list.scrollTop = 500;
				const top = (el) => Math.round(el.getBoundingClientRect().top);
				return {
					pageOverflow: document.documentElement.scrollHeight - innerHeight,
					sideOverflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
					bottomGap: Math.round(innerHeight - document.querySelector(".r-split").getBoundingClientRect().bottom),
					scrolled: Math.round(list.scrollTop),
					headMoved: top(list.querySelector(".r-pane-head")) - top(list),
				};
			})()`)

			require.Equal(t, map[string]int{"pageOverflow": 0, "sideOverflow": 0, "bottomGap": 0, "scrolled": 500, "headMoved": 0}, got)
		})
	}
}

func TestSelectionActionsShowWhileARowIsTicked(t *testing.T) {
	ctx := openPage(t, wide, "requests")
	require.False(t, shown(t, ctx, ".r-pane-selection button"))

	do(t, ctx, chromedp.Focus(chromedp.CSS("#pick-2")))
	press(t, ctx, " ")
	require.True(t, shown(t, ctx, ".r-pane-selection button"))

	press(t, ctx, " ")
	require.False(t, shown(t, ctx, ".r-pane-selection button"))
}

func TestCompactButtonIsSquareOnPhones(t *testing.T) {
	width := `Math.round(document.querySelector(".r-btn-compact").offsetWidth)`

	require.Greater(t, eval[int](t, openPage(t, wide, "requests"), width), 100)
	require.Equal(t, 38, eval[int](t, openPage(t, narrow, "requests"), width))
}

func TestForcedColorsMarkCurrentAndUnreadRows(t *testing.T) {
	ctx := openPage(t, pageParams{Width: 1280, Height: 900, ForcedColors: true}, "requests?open=1")

	require.Equal(t, []string{"2px", "3px"}, eval[[]string](t, ctx, `[
		getComputedStyle(document.querySelector(".r-list-row:has([aria-current])")).outlineWidth,
		getComputedStyle(document.querySelector(".r-list-row-unread"), "::before").borderInlineStartWidth,
	]`))
}

func TestAxeFindsNoViolationsOnFullPages(t *testing.T) {
	for _, path := range []string{"requests", "requests?open=1", "requests?open=1&lang=uk", "sign-in"} {
		for _, theme := range []string{"light", "dark"} {
			for _, size := range []pageParams{wide, narrow} {
				t.Run(fmt.Sprintf("%s/%s/%d", path, theme, size.Width), func(t *testing.T) {
					t.Parallel()
					size.OwnProfile = true
					ctx := openPage(t, size, path)
					setTheme(t, ctx, theme)
					if path == "requests" {
						eval[bool](t, ctx, `(() => { document.getElementById("pick-2").click(); return true; })()`)
					}
					require.NoError(t, chromedp.Do(ctx, chromedp.Evaluate[chromedp.Void](axeSource)))

					audit(t, ctx, auditParams{Label: "at rest", Scope: "body"})
					auditPseudoStates(t, ctx, "body")
					requireFocusIndicators(t, ctx, "body")
				})
			}
		}
	}
}
