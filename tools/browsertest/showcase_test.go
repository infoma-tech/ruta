package browsertest

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/stretchr/testify/require"
)

type pageParams struct {
	Width, Height int64
	ForcedColors  bool
	OwnProfile    bool
}

func openShowcase(t *testing.T, p pageParams) context.Context {
	t.Helper()
	var opts []chromedp.ContextOption
	if p.OwnProfile {
		opts = append(opts, chromedp.WithNewBrowserContext())
	}
	ctx, cancel := chromedp.NewContext(browserCtx, opts...)
	t.Cleanup(cancel)
	ctx, cancelTimeout := context.WithTimeout(ctx, 30*time.Second)
	t.Cleanup(cancelTimeout)

	forced := ""
	if p.ForcedColors {
		forced = "active"
	}
	require.NoError(t, chromedp.Do(ctx,
		chromedp.EmulateViewport(p.Width, p.Height),
		func(ctx context.Context, _ *chromedp.Target) (chromedp.Void, error) {
			_, err := chromedp.Call(ctx, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
				Features: []*emulation.MediaFeature{{Name: "forced-colors", Value: forced}},
			})
			return chromedp.Void{}, err
		},
		chromedp.Navigate(showcaseURL),
	))
	return ctx
}

func eval[T any](t *testing.T, ctx context.Context, js string) T {
	t.Helper()
	v, err := chromedp.Run(ctx, chromedp.Evaluate[T](js))
	require.NoError(t, err)
	return v
}

func press(t *testing.T, ctx context.Context, key string) {
	t.Helper()
	require.NoError(t, chromedp.Do(ctx, chromedp.KeyEvent(key), chromedp.Sleep(50*time.Millisecond)))
}

func focusedText(t *testing.T, ctx context.Context) string {
	t.Helper()
	return eval[string](t, ctx, `document.activeElement?.textContent.trim().replace(/\s+/g, " ") ?? ""`)
}

func systemColor(t *testing.T, ctx context.Context, name string) string {
	t.Helper()
	return eval[string](t, ctx, `(() => {
		const d = document.createElement("div");
		d.style.background = `+jsString(name)+`;
		document.body.append(d);
		const c = getComputedStyle(d).backgroundColor;
		d.remove();
		return c;
	})()`)
}

func computedStyle(t *testing.T, ctx context.Context, selector, pseudo string) map[string]string {
	t.Helper()
	got := eval[map[string]string](t, ctx, `(() => {
		const el = document.querySelector(`+jsString(selector)+`);
		if (!el) return {};
		const s = getComputedStyle(el, `+jsString(pseudo)+` || null);
		return {
			background: s.backgroundColor,
			borderWidth: s.borderTopWidth,
			borderColor: s.borderTopColor,
			forcedColorAdjust: s.forcedColorAdjust,
		};
	})()`)
	require.NotEmpty(t, got, "no element matches %s", selector)
	return got
}

func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestForcedColorsMarkChosenStatesWithHighlight(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900, ForcedColors: true})
	highlight := systemColor(t, ctx, "Highlight")

	for _, selector := range []string{
		".r-seg-item[aria-current]",
		".r-radio-tiles .r-radio-option:has(.r-radio:checked)",
		".r-radio-segmented .r-radio-option:has(.r-radio:checked)",
		".r-nav-item[aria-current]",
		".r-btn-toggle[aria-pressed=true]",
	} {
		t.Run(selector, func(t *testing.T) {
			got := computedStyle(t, ctx, selector, "")

			require.Equal(t, highlight, got["background"])
			require.Equal(t, "none", got["forcedColorAdjust"], "without it Chrome paints a Canvas backplate under the text and hides it")
		})
	}
}

func TestForcedColorsKeepSwitchVisible(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900, ForcedColors: true})
	highlight, text := systemColor(t, ctx, "Highlight"), systemColor(t, ctx, "CanvasText")

	eval[bool](t, ctx, `document.querySelector(".r-switch").checked = false`)
	track, knob := computedStyle(t, ctx, ".r-switch", ""), computedStyle(t, ctx, ".r-switch", "::before")
	require.Equal(t, "1px", track["borderWidth"])
	require.Equal(t, text, track["borderColor"])
	require.Equal(t, text, knob["background"])

	eval[bool](t, ctx, `document.querySelector(".r-switch").checked = true`)
	require.NoError(t, chromedp.Do(ctx, chromedp.Sleep(400*time.Millisecond)))
	require.Equal(t, highlight, computedStyle(t, ctx, ".r-switch", "")["background"])
}

func TestModalDialogKeepsThePageStill(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	eval[bool](t, ctx, `scrollTo(0, 600); document.getElementById("new-tariff").showModal(); true`)
	require.NoError(t, chromedp.Do(ctx,
		chromedp.Sleep(300*time.Millisecond),
		chromedp.MouseEvent(input.DispatchMouseEventTypeMouseWheel, 30, 450, func(p *input.DispatchMouseEventParams) { p.DeltaX, p.DeltaY = 1, 900 }),
		chromedp.Sleep(500*time.Millisecond),
	))

	require.Equal(t, 600, eval[int](t, ctx, `Math.round(scrollY)`))
}

func TestMenuMovesFocusWithArrowKeys(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})
	trigger := `button[popovertarget="demo-menu"]`

	require.NoError(t, chromedp.Do(ctx, chromedp.Focus(chromedp.CSS(trigger))))
	press(t, ctx, kb.Enter)
	require.NoError(t, chromedp.Do(ctx, chromedp.Sleep(150*time.Millisecond)))

	steps := []struct {
		key, want string
	}{
		{"", "Edit"},
		{kb.ArrowDown, "Duplicate"},
		{kb.End, "Delete"},
		{kb.ArrowDown, "Edit"},
		{kb.ArrowUp, "Delete"},
		{kb.Home, "Edit"},
	}
	for _, s := range steps {
		if s.key != "" {
			press(t, ctx, s.key)
		}
		require.Equal(t, s.want, focusedText(t, ctx), "after %q", s.key)
	}

	press(t, ctx, kb.Escape)
	require.True(t, eval[bool](t, ctx, `document.activeElement.matches(`+"`"+trigger+"`"+`)`), "Esc returns focus to the trigger")
}

func TestMenuOpenedByMouseShowsNoFocusRing(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	require.NoError(t, chromedp.Do(ctx,
		chromedp.Click(chromedp.CSS(`button[popovertarget="demo-menu"]`)),
		chromedp.Sleep(150*time.Millisecond),
	))

	require.Equal(t, "Edit", focusedText(t, ctx))
	require.False(t, eval[bool](t, ctx, `document.activeElement.matches(":focus-visible")`))
}

func TestNarrowScreensDoNotScrollSideways(t *testing.T) {
	for _, width := range []int64{390, 360, 320, 280} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			ctx := openShowcase(t, pageParams{Width: width, Height: 800})

			require.False(t, eval[bool](t, ctx, `document.documentElement.scrollWidth > document.documentElement.clientWidth`))
		})
	}
}

func TestFlushCardWithoutHeadStartsWithItsTable(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	got := eval[string](t, ctx, `getComputedStyle(document.querySelector(".r-card-flush > .r-card-body:first-child")).paddingTop`)

	require.Equal(t, "0px", got)
}

func TestSidebarStaysInPlaceWhileThePageScrolls(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 1280, Height: 900})

	eval[bool](t, ctx, `(() => { scrollTo(0, 2000); return true; })()`)
	require.NoError(t, chromedp.Do(ctx, chromedp.Sleep(100*time.Millisecond)))

	require.Equal(t, []int{2000, 0}, eval[[]int](t, ctx,
		`[Math.round(scrollY), Math.round(document.getElementById("ruta-nav").getBoundingClientRect().top)]`))
}

func TestPhoneDrawerOpensAndCloses(t *testing.T) {
	ctx := openShowcase(t, pageParams{Width: 390, Height: 800})
	eval[bool](t, ctx, `(() => { document.querySelector(".r-tabbar").remove(); return true; })()`)
	drawer := func() []int {
		return eval[[]int](t, ctx, `(() => { const n = document.getElementById("ruta-nav"), r = n.getBoundingClientRect();
			return [Number(n.matches(":popover-open")), Math.round(r.top), Math.round(r.left), Math.round(r.height)]; })()`)
	}
	require.Equal(t, 0, drawer()[0])

	require.NoError(t, chromedp.Do(ctx, chromedp.Click(chromedp.CSS(".r-burger")), chromedp.Sleep(300*time.Millisecond)))
	require.Equal(t, []int{1, 0, 0, 800}, drawer(), "the drawer covers the left edge from top to bottom")

	press(t, ctx, kb.Escape)
	require.Equal(t, 0, drawer()[0])

	require.NoError(t, chromedp.Do(ctx,
		chromedp.Click(chromedp.CSS(".r-burger")), chromedp.Sleep(300*time.Millisecond),
		chromedp.Click(chromedp.CSS(".r-sidebar-close")), chromedp.Sleep(300*time.Millisecond),
	))
	require.Equal(t, 0, drawer()[0])
}
