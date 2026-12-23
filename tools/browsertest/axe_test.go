package browsertest

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/css"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/stretchr/testify/require"
)

//go:embed testdata/axe/axe.min.js
var axeSource string

//go:embed testdata/axe/measure.js
var measureContrast string

type axeFinding struct {
	ID, Impact, Help string
	Nodes            []struct{ Target, Summary string }
}

type contrastException struct {
	Selector string `json:"selector"`
	Reason   string `json:"reason"`
}

var unmeasurableContrast = []contrastException{
	{Selector: "#q", Reason: "an empty search field has no text to measure"},
	{Selector: ".r-command-input", Reason: "an empty palette field has no text to measure"},
}

type auditParams struct {
	Label string
	Scope string
	Rules []string
}

func audit(t *testing.T, ctx context.Context, p auditParams) {
	t.Helper()
	runOnly := map[string]any{"type": "tag", "values": []string{"wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22a", "wcag22aa", "best-practice"}}
	if p.Rules != nil {
		runOnly = map[string]any{"type": "rule", "values": p.Rules}
	}
	options, err := json.Marshal(map[string]any{"runOnly": runOnly, "resultTypes": []string{"violations", "incomplete"}})
	require.NoError(t, err)
	exceptions, err := json.Marshal(unmeasurableContrast)
	require.NoError(t, err)

	findings, err := chromedp.Run(ctx, chromedp.Evaluate[[]axeFinding](`(async (options, exceptions, scopeSelector) => {
		await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
		await Promise.all(document.getAnimations()
			.filter((a) => a.effect.getComputedTiming().endTime !== Infinity)
			.map((a) => a.finished.catch(() => {})));
		const scope = document.querySelector(scopeSelector);
		const result = await axe.run(document, options);
		const measure = `+measureContrast+`;
		const unmeasured = [];
		for (const rule of result.incomplete.filter((v) => v.id === "color-contrast")) {
			const nodes = [];
			for (const node of rule.nodes) {
				const el = document.querySelector(node.target.join(" "));
				if (!scope.contains(el) || exceptions.some((e) => el.matches(e.selector))) continue;
				const measured = measure(el);
				if (measured !== "") nodes.push({ ...node, failureSummary: node.any.map((c) => c.message).join(" ") + "; " + measured });
			}
			unmeasured.push({ ...rule, id: "color-contrast (incomplete)", nodes });
		}
		return [...result.violations, ...unmeasured].filter((v) => v.nodes.length).map((v) => ({
			id: v.id, impact: v.impact, help: v.help,
			nodes: v.nodes.map((n) => ({ target: n.target.join(" "), summary: n.failureSummary.replace(/\s+/g, " ") })),
		}));
	})(`+string(options)+`, `+string(exceptions)+`, `+jsString(p.Scope)+`)`, chromedp.EvalAwaitPromise))
	require.NoError(t, err)

	if len(findings) == 0 {
		return
	}
	var report strings.Builder
	for _, v := range findings {
		fmt.Fprintf(&report, "\n%s (%s): %s", v.ID, v.Impact, v.Help)
		for _, n := range v.Nodes {
			fmt.Fprintf(&report, "\n    %s\n        %s", n.Target, n.Summary)
		}
	}
	t.Errorf("%s: axe found %d rules to look at:%s", p.Label, len(findings), report.String())
}

func setTheme(t *testing.T, ctx context.Context, theme string) {
	t.Helper()
	t.Cleanup(func() { eval[bool](t, ctx, `(() => { localStorage.removeItem("ruta-theme"); return true; })()`) })
	require.Equal(t, theme, eval[string](t, ctx, `(() => {
		document.dispatchEvent(new CustomEvent("ruta:theme", { detail: { pref: `+jsString(theme)+` } }));
		return document.documentElement.dataset.theme;
	})()`))
}

type pageState struct {
	name   string
	widths []pageParams
	open   []chromedp.Action[chromedp.Void]
	opened string
	scope  string
	rules  []string
}

var (
	wide   = pageParams{Width: 1280, Height: 900}
	narrow = pageParams{Width: 390, Height: 800}
)

func clickTrigger(id string) []chromedp.Action[chromedp.Void] {
	return []chromedp.Action[chromedp.Void]{chromedp.Click(chromedp.CSS(`button[popovertarget="` + id + `"]`))}
}

func popoverOpen(id string) string {
	return `document.getElementById("` + id + `").matches(":popover-open")`
}

var (
	showcasePage = pageState{name: "page", widths: []pageParams{wide, narrow}, scope: "body"}

	commandState = pageState{
		name:   "command palette",
		widths: []pageParams{wide, narrow},
		open:   []chromedp.Action[chromedp.Void]{chromedp.KeyEvent("k", chromedp.KeyModifiers(chromedp.ModifierCtrl))},
		opened: `document.getElementById("ruta-command").open`,
		scope:  "#ruta-command",
	}
	confirmState = pageState{
		name:   "confirm",
		widths: []pageParams{wide, narrow},
		open:   []chromedp.Action[chromedp.Void]{script(`document.querySelector("button[data-ruta-confirm]").click()`)},
		opened: `document.getElementById("ruta-confirm").open`,
		scope:  "#ruta-confirm",
	}
	notificationsState = pageState{
		name:   "notifications",
		widths: []pageParams{wide, narrow},
		open:   []chromedp.Action[chromedp.Void]{chromedp.Click(chromedp.CSS(".r-bell"))},
		opened: popoverOpen("ruta-notifications"),
		scope:  "#ruta-notifications",
	}
)

var englishStates = []pageState{
	showcasePage,
	{
		name:   "smereka brand",
		widths: []pageParams{wide},
		open:   []chromedp.Action[chromedp.Void]{script(`document.documentElement.dataset.brand = "smereka"`)},
		opened: `document.documentElement.dataset.brand === "smereka"`,
		scope:  "body",
	},
	{
		name:   "open details",
		widths: []pageParams{wide},
		open:   []chromedp.Action[chromedp.Void]{script(`document.querySelectorAll("details").forEach((d) => { d.open = true; })`)},
		opened: `[...document.querySelectorAll("details")].every((d) => d.open)`,
		scope:  "body",
	},
	{
		name:   "dialog",
		widths: []pageParams{wide, narrow},
		open:   []chromedp.Action[chromedp.Void]{script(`document.getElementById("new-tariff").showModal()`)},
		opened: `document.getElementById("new-tariff").open`,
		scope:  "#new-tariff",
	},
	{
		name:   "signal dialog",
		widths: []pageParams{wide, narrow},
		open:   []chromedp.Action[chromedp.Void]{script(`[...document.querySelectorAll("#overlays button")].find((b) => b.textContent.trim() === "Dialog via signal").click()`)},
		opened: `document.getElementById("dlg-editOpen").open`,
		scope:  "#dlg-editOpen",
	},
	{
		name:   "skip link",
		widths: []pageParams{wide, narrow},
		open:   []chromedp.Action[chromedp.Void]{chromedp.Focus(chromedp.CSS(".r-skip"))},
		opened: `document.activeElement.matches(".r-skip")`,
		scope:  ".r-skip",
		rules:  []string{"color-contrast"},
	},
	commandState,
	{name: "menu", widths: []pageParams{wide, narrow}, open: clickTrigger("demo-menu"), opened: popoverOpen("demo-menu"), scope: "#demo-menu"},
	{name: "icon menu", widths: []pageParams{wide, narrow}, open: clickTrigger("demo-menu-2"), opened: popoverOpen("demo-menu-2"), scope: "#demo-menu-2"},
	{name: "menu with head", widths: []pageParams{wide, narrow}, open: clickTrigger("demo-menu-3"), opened: popoverOpen("demo-menu-3"), scope: "#demo-menu-3"},
	{
		name:   "combobox",
		widths: []pageParams{wide, narrow},
		open: []chromedp.Action[chromedp.Void]{
			chromedp.Focus(chromedp.CSS("#resident")),
			chromedp.KeyEvent(kb.ArrowDown),
		},
		opened: popoverOpen("resident-list"),
		scope:  "#resident-list",
	},
	{
		name:   "emoji picker",
		widths: []pageParams{wide, narrow},
		open:   []chromedp.Action[chromedp.Void]{chromedp.Click(chromedp.CSS(".r-emoji-btn"))},
		opened: popoverOpen("icon-emoji"),
		scope:  "#icon-emoji",
	},
	{
		name:   "toasts",
		widths: []pageParams{wide, narrow},
		open: []chromedp.Action[chromedp.Void]{
			script(`["success", "info", "warning", "danger"].forEach((tone) => document.dispatchEvent(new CustomEvent("ruta:toast", { detail: { tone, message: "Message: " + tone } })))`),
			chromedp.Sleep(50 * time.Millisecond),
			script(`document.querySelectorAll("#ruta-toasts .r-toast").forEach((t) => t.dispatchEvent(new PointerEvent("pointerenter")))`),
		},
		opened: `document.querySelectorAll("#ruta-toasts .r-toast").length === 4`,
		scope:  "#ruta-toasts",
	},
	confirmState,
	notificationsState,
	{
		name:   "navigation drawer",
		widths: []pageParams{narrow},
		open:   []chromedp.Action[chromedp.Void]{script(`document.getElementById("ruta-nav").showPopover()`)},
		opened: popoverOpen("ruta-nav"),
		scope:  "#ruta-nav",
	},
}

var ukrainianStates = []pageState{showcasePage, commandState, confirmState, notificationsState}

func TestAxeFindsNoViolations(t *testing.T) {
	for _, lang := range []struct {
		tag    string
		query  string
		states []pageState
	}{
		{tag: "en", states: englishStates},
		{tag: "uk", query: "?lang=uk", states: ukrainianStates},
	} {
		for _, theme := range []string{"light", "dark"} {
			for _, s := range lang.states {
				for i, size := range s.widths {
					t.Run(fmt.Sprintf("%s/%s/%s/%d", lang.tag, theme, s.name, size.Width), func(t *testing.T) {
						t.Parallel()
						size.OwnProfile = true
						ctx := openShowcase(t, size)
						if lang.query != "" {
							do(t, ctx, chromedp.Navigate(showcaseURL+lang.query))
						}
						require.Equal(t, lang.tag, eval[string](t, ctx, `document.documentElement.lang`))
						setTheme(t, ctx, theme)
						if s.open != nil {
							do(t, ctx, s.open...)
							require.True(t, eval[bool](t, ctx, s.opened), "%s did not open", s.name)
						}
						require.NoError(t, chromedp.Do(ctx, chromedp.Evaluate[chromedp.Void](axeSource)))

						audit(t, ctx, auditParams{Label: "at rest", Scope: s.scope, Rules: s.rules})
						if lang.tag == "en" && (i == 0 || s.name == "page") {
							auditPseudoStates(t, ctx, s.scope)
							if theme == "light" {
								requireFocusIndicators(t, ctx, s.scope)
							}
						}
					})
				}
			}
		}
	}
}

const interactive = `a[href]:not(.r-skip), button, input, select, textarea, summary, label, [tabindex], [role=option], tbody tr`

func auditPseudoStates(t *testing.T, ctx context.Context, scope string) {
	t.Helper()
	eval[bool](t, ctx, `(() => {
		const probe = document.createElement("button");
		probe.id = "pseudo-probe";
		const style = document.createElement("style");
		style.id = "pseudo-probe-style";
		style.textContent = "#pseudo-probe { order: 0 } #pseudo-probe:hover { order: 1 } #pseudo-probe:focus-visible { order: 2 } #pseudo-probe:active { order: 3 }";
		document.head.append(style);
		document.body.append(probe);
		return true;
	})()`)
	defer eval[bool](t, ctx, `(() => { document.getElementById("pseudo-probe").remove(); document.getElementById("pseudo-probe-style").remove(); return true; })()`)
	nodes := interactiveNodes(t, ctx)
	order := `getComputedStyle(document.getElementById("pseudo-probe")).order`

	for _, pseudo := range [][]string{{"hover"}, {"focus", "focus-visible"}, {"active"}, {"hover", "active"}} {
		forcePseudoState(t, ctx, nodes, pseudo)
		require.NotEqual(t, "0", eval[string](t, ctx, order), "%v was not applied", pseudo)

		audit(t, ctx, auditParams{Label: strings.Join(pseudo, "+"), Scope: scope, Rules: []string{"color-contrast"}})
	}
	forcePseudoState(t, ctx, nodes, []string{})
}

func interactiveNodes(t *testing.T, ctx context.Context) []cdp.NodeID {
	t.Helper()
	var ids []cdp.NodeID
	require.NoError(t, chromedp.Do(ctx, func(ctx context.Context, _ *chromedp.Target) (chromedp.Void, error) {
		if _, err := chromedp.Call(ctx, dom.Enable, dom.EnableParams{}); err != nil {
			return chromedp.Void{}, fmt.Errorf("enable DOM: %w", err)
		}
		if _, err := chromedp.Call(ctx, css.Enable, cdp.Empty{}); err != nil {
			return chromedp.Void{}, fmt.Errorf("enable CSS: %w", err)
		}
		doc, err := chromedp.Call(ctx, dom.GetDocument, dom.GetDocumentParams{})
		if err != nil {
			return chromedp.Void{}, fmt.Errorf("get document: %w", err)
		}
		found, err := chromedp.Call(ctx, dom.QuerySelectorAll, dom.QuerySelectorAllParams{NodeID: doc.Root.NodeID, Selector: interactive})
		if err != nil {
			return chromedp.Void{}, fmt.Errorf("query interactive elements: %w", err)
		}
		ids = found.NodeIDs
		return chromedp.Void{}, nil
	}))
	require.NotEmpty(t, ids)
	return ids
}

func forcePseudoState(t *testing.T, ctx context.Context, nodes []cdp.NodeID, classes []string) {
	t.Helper()
	require.NoError(t, chromedp.Do(ctx, func(ctx context.Context, _ *chromedp.Target) (chromedp.Void, error) {
		for _, id := range nodes {
			if _, err := chromedp.Call(ctx, css.ForcePseudoState, css.ForcePseudoStateParams{NodeID: id, ForcedPseudoClasses: classes}); err != nil {
				return chromedp.Void{}, fmt.Errorf("force %v: %w", classes, err)
			}
		}
		return chromedp.Void{}, nil
	}))
}

type focusReport struct {
	Checked int
	Missing []string
}

func requireFocusIndicators(t *testing.T, ctx context.Context, scope string) {
	t.Helper()
	press(t, ctx, kb.Shift)
	got := eval[focusReport](t, ctx, `((scope) => {
		const still = document.createElement("style");
		still.textContent = "*, *::before, *::after { transition: none !important; animation: none !important; }";
		document.head.append(still);
		const name = (el) => el.tagName.toLowerCase() + (el.id ? "#" + el.id : "") + [...el.classList].map((c) => "." + c).join("") + " " + JSON.stringify((el.getAttribute("aria-label") || el.textContent).trim().slice(0, 40));
		const shown = (s) => {
			const outline = s.outlineStyle === "none" || parseFloat(s.outlineWidth) === 0 ? "" : [s.outlineStyle, s.outlineWidth, s.outlineColor].join(" ");
			const border = ["Top", "Right", "Bottom", "Left"].map((side) => parseFloat(s["border" + side + "Width"]) && s["border" + side + "Style"] !== "none" ? s["border" + side + "Width"] + " " + s["border" + side + "Color"] : "").join(",");
			return [outline, s.boxShadow, border, s.backgroundColor].join("|");
		};
		const clippedSides = (el) => {
			const s = getComputedStyle(el);
			if (s.outlineStyle === "none") return [];
			const grow = parseFloat(s.outlineOffset) + parseFloat(s.outlineWidth);
			const r = el.getBoundingClientRect();
			const sides = new Set();
			for (let box = el.parentElement; box && box !== document.body; box = box.parentElement) {
				const style = getComputedStyle(box);
				if (style.overflowX === "visible" && style.overflowY === "visible") continue;
				const b = box.getBoundingClientRect();
				if (r.top - grow < b.top + box.clientTop - 0.5) sides.add("top");
				if (r.left - grow < b.left + box.clientLeft - 0.5) sides.add("left");
				if (r.bottom + grow > b.top + box.clientTop + box.clientHeight + 0.5) sides.add("bottom");
				if (r.right + grow > b.left + box.clientLeft + box.clientWidth + 0.5) sides.add("right");
			}
			return [...sides];
		};
		const root = document.querySelector(scope);
		const all = [root, ...root.querySelectorAll("*")].filter((el) =>
			el.matches("a[href], button, input, select, textarea, summary, [tabindex]") && el.tabIndex >= 0 && !el.disabled
			&& el.checkVisibility({ visibilityProperty: true }) && !el.closest("[inert]"));
		const report = { checked: 0, missing: [] };
		for (const el of all) {
			const standIn = el.closest(".r-radio-segmented .r-radio-option, .r-radio-tiles .r-radio-option, .r-phone, .r-tags, .r-command-search, .r-file-btn");
			const hidden = getComputedStyle(el).opacity === "0" || el.offsetWidth <= 1;
			const targets = [hidden ? null : el, standIn].filter(Boolean);
			document.activeElement?.blur();
			const before = targets.map((x) => shown(getComputedStyle(x)));
			el.focus({ focusVisible: true });
			if (document.activeElement !== el) continue;
			report.checked++;
			if (!el.matches(":focus-visible")) report.missing.push(name(el) + ": does not match :focus-visible");
			else if (targets.every((x, i) => shown(getComputedStyle(x)) === before[i])) report.missing.push(name(el) + ": no visible change");
			for (const x of targets) {
				const sides = clippedSides(x);
				if (sides.length) report.missing.push(name(el) + ": outline cut off on the " + sides.join(", "));
			}
		}
		document.activeElement?.blur();
		still.remove();
		return report;
	})(`+jsString(scope)+`)`)

	if len(got.Missing) > 0 {
		t.Errorf("focus indicator missing or cut off in %s:\n    %s", scope, strings.Join(got.Missing, "\n    "))
	}
	t.Logf("focus indicators checked in %s: %d", scope, got.Checked)
}

func script(js string) chromedp.Action[chromedp.Void] {
	return chromedp.Evaluate[chromedp.Void](js)
}

func TestPlaceholdersAreReadable(t *testing.T) {
	for _, theme := range []string{"light", "dark"} {
		t.Run(theme, func(t *testing.T) {
			ctx := openShowcase(t, pageParams{Width: 1280, Height: 900, OwnProfile: true})
			setTheme(t, ctx, theme)
			do(t, ctx, chromedp.Sleep(300*time.Millisecond))

			low := eval[[]string](t, ctx, `(() => {
				const paint = document.createElement("canvas").getContext("2d", { willReadFrequently: true });
				const luminance = () => [...paint.getImageData(0, 0, 1, 1).data].slice(0, 3)
					.map((c) => c / 255)
					.map((c) => c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)
					.reduce((sum, c, i) => sum + c * [0.2126, 0.7152, 0.0722][i], 0);
				const fill = (color, alpha) => { paint.globalAlpha = alpha; paint.fillStyle = color; paint.fillRect(0, 0, 1, 1); };
				const fields = [...document.querySelectorAll(".r-input[placeholder]:not([placeholder=''])")];
				if (!fields.length) return ["no field with a placeholder"];
				return fields.flatMap((el) => {
					const text = getComputedStyle(el, "::placeholder");
					fill(getComputedStyle(document.body).backgroundColor, 1);
					fill(getComputedStyle(el).backgroundColor, 1);
					const back = luminance();
					fill(text.color, Number(text.opacity));
					const [a, b] = [back, luminance()].sort((x, y) => x - y);
					const ratio = (b + 0.05) / (a + 0.05);
					return ratio >= 4.5 ? [] : [el.id + " " + ratio.toFixed(2)];
				});
			})()`)
			require.Empty(t, low, "placeholder contrast below 4.5")
		})
	}
}
