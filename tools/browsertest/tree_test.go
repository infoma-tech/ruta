package browsertest

import (
	"context"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/stretchr/testify/require"
)

// The browser remembers collapsed rows, so every test has its own profile.
var ownWide = pageParams{Width: wide.Width, Height: wide.Height, OwnProfile: true}

func treeRow(id string) string { return `#places [data-ruta-tree-id="` + id + `"]` }

func focusedRow(t *testing.T, ctx context.Context) string {
	t.Helper()
	return eval[string](t, ctx, `document.activeElement.dataset.rutaTreeId ?? ""`)
}

func TestTreeArrowKeysMoveAndCollapse(t *testing.T) {
	ctx := openShowcase(t, ownWide)
	do(t, ctx, chromedp.Focus(chromedp.CSS(treeRow("a-2-roof"))))

	press(t, ctx, kb.ArrowDown)
	require.Equal(t, "b", focusedRow(t, ctx))
	press(t, ctx, kb.ArrowDown)
	require.Equal(t, "yard", focusedRow(t, ctx), "rows inside a collapsed one are skipped")
	press(t, ctx, kb.ArrowUp)
	press(t, ctx, kb.ArrowRight)
	require.True(t, shown(t, ctx, treeRow("b-1")))

	do(t, ctx, chromedp.Focus(chromedp.CSS(treeRow("a-2-roof"))))
	press(t, ctx, kb.ArrowLeft)
	require.Equal(t, "a-2", focusedRow(t, ctx), "left goes to the row around")
	press(t, ctx, kb.ArrowLeft)
	require.False(t, shown(t, ctx, treeRow("a-2-roof")))
}

func TestTreeRemembersCollapsedRowsButShowsTheCurrentOne(t *testing.T) {
	ctx := openShowcase(t, ownWide)
	for _, id := range []string{"a", "a-2", "b"} {
		do(t, ctx, chromedp.Evaluate[chromedp.Void](`document.querySelector('`+treeRow(id)+`').parentElement.querySelector("summary").click()`))
	}
	require.False(t, shown(t, ctx, treeRow("a-1")))

	do(t, ctx, chromedp.Reload())

	require.True(t, shown(t, ctx, treeRow("b-1")), "opened by hand")
	require.False(t, shown(t, ctx, treeRow("a-2-roof")), "closed by hand")
	require.True(t, shown(t, ctx, treeRow("a-1")), "the current page is in Building A")
}

func TestTreeActionsTakeThePlaceOfTheCounterOnFocus(t *testing.T) {
	ctx := openShowcase(t, ownWide)
	clip := `getComputedStyle(document.querySelector('` + treeRow("b") + `').parentElement.querySelector(".r-tree-actions")).clipPath`
	if !eval[bool](t, ctx, `matchMedia("(hover: hover) and (pointer: fine)").matches`) {
		require.Equal(t, "none", eval[string](t, ctx, clip), "touch screens always show them")
		return
	}
	require.NotEqual(t, "none", eval[string](t, ctx, clip))

	eval[bool](t, ctx, `(document.querySelector('`+treeRow("b")+`').parentElement.querySelector("button").focus(), true)`)

	require.Equal(t, "none", eval[string](t, ctx, clip))
}

// drag starts on one element and lets go over another; it returns whether the
// target was marked and the events the tree sent.
const drag = `(from, to) => {
	const seen = [];
	for (const type of ["ruta:tree-move", "ruta:tree-drop"]) document.addEventListener(type, (e) => seen.push([type, e.detail.id ?? "", e.detail.into].join(" ")), { once: true });
	const dataTransfer = new DataTransfer();
	const fire = (el, type) => el.dispatchEvent(new DragEvent(type, { bubbles: true, cancelable: true, dataTransfer }));
	const a = document.querySelector(from), b = document.querySelector(to);
	fire(a, "dragstart");
	fire(b, "dragover");
	const marked = !!document.querySelector(".r-tree-drop");
	fire(b, "drop");
	fire(a, "dragend");
	return [String(marked), ...seen];
}`

func TestTreeSendsWhatWasDroppedWhere(t *testing.T) {
	for name, tc := range map[string]struct {
		from, to string
		want     []string
	}{
		"onto another row":        {treeRow("a-1"), treeRow("b"), []string{"true", "ruta:tree-move a-1 b"}},
		"to the top level":        {treeRow("a-1"), "#places .r-tree-top", []string{"true", "ruta:tree-move a-1 "}},
		"already at the top":      {treeRow("a"), "#places .r-tree-top", []string{"false"}},
		"where it already is":     {treeRow("a-1"), treeRow("a"), []string{"false"}},
		"onto itself":             {treeRow("a"), treeRow("a"), []string{"false"}},
		"into itself":             {treeRow("a"), treeRow("a-2-roof"), []string{"false"}},
		"onto a row that refuses": {treeRow("a-1"), treeRow("yard"), []string{"false"}},
		"something else":          {"h1", treeRow("b"), []string{"false"}},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := openShowcase(t, ownWide)
			require.Equal(t, tc.want, eval[[]string](t, ctx, "("+drag+")("+jsString(tc.from)+","+jsString(tc.to)+")"))
		})
	}
}

func TestTreeLetsTheApplicationDropOtherThings(t *testing.T) {
	ctx := openShowcase(t, ownWide)

	got := eval[[]string](t, ctx, `(() => {
		document.addEventListener("ruta:tree-drag", (e) => { if (e.detail.into === "yard") e.preventDefault(); });
		return [...(`+drag+`)("h1", '`+treeRow("b")+`'), ...(`+drag+`)("h1", '`+treeRow("yard")+`')];
	})()`)

	require.Equal(t, []string{"false", "true", "ruta:tree-drop  yard"}, got)
}

func TestTreeMoveReachesDatastar(t *testing.T) {
	ctx := openShowcase(t, ownWide)
	eval[[]string](t, ctx, "("+drag+")("+jsString(treeRow("a-1"))+","+jsString(treeRow("b"))+")")
	waitUntil(t, ctx, `!!document.querySelector(".r-toast")`)
}
