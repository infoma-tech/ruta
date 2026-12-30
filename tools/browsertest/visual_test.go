package browsertest

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/stretchr/testify/require"
)

// Pixels depend on the Chrome build and the fonts, so the goldens match only
// inside the container of this directory's Dockerfile, which sets visualEnv.
const (
	visualEnv = "RUTA_VISUAL"
	goldenDir = "testdata/visual"
	outputDir = "visual-output"

	// channelTolerance is how far one color channel of a pixel may move before
	// the pixel counts as different.
	channelTolerance = 2
	// maxDiffShare is the share of different pixels a shot may have.
	maxDiffShare = 0.00003

	desktopWidth, desktopHeight = 1280, 900
	phoneWidth, phoneHeight     = 390, 844
	overlayMargin               = 16
)

var updateGoldens = flag.Bool("visual.update", false, "rewrite the visual goldens")

type colorTheme string

const (
	themeLight colorTheme = "light"
	themeDark  colorTheme = "dark"
)

func visualAllocatorOptions() []chromedp.ExecAllocatorOption {
	if os.Getenv(visualEnv) != "1" {
		return nil
	}
	return []chromedp.ExecAllocatorOption{
		chromedp.NoSandbox,
		chromedp.Flag("font-render-hinting", "none"),
		chromedp.Flag("disable-lcd-antialiasing", true),
		chromedp.Flag("disable-skia-runtime-opts", true),
		chromedp.Flag("disable-partial-raster", true),
		chromedp.Flag("force-device-scale-factor", "1"),
		chromedp.Flag("lang", "en-US"),
	}
}

func TestVisual(t *testing.T) {
	if os.Getenv(visualEnv) != "1" {
		t.Skip("visual regression tests compare pixels and need the pinned container: run `make visual-test`")
	}
	for _, theme := range []colorTheme{themeLight, themeDark} {
		t.Run(string(theme), func(t *testing.T) {
			shootSections(t, theme)
			shootOverlays(t, theme)
			t.Run("desktop", func(t *testing.T) {
				ctx := openVisual(t, theme, desktopWidth, desktopHeight)
				matchGolden(t, "desktop-"+string(theme), capture(t, ctx, nil))
			})
			for _, p := range []struct {
				name, path    string
				width, height int64
			}{
				{"requests", "requests?open=1", desktopWidth, desktopHeight},
				{"requests-phone", "requests", phoneWidth, phoneHeight},
				{"sign-in", "sign-in", phoneWidth, phoneHeight},
			} {
				t.Run(p.name, func(t *testing.T) {
					ctx := openVisualPage(t, theme, p.path, p.width, p.height)
					matchGolden(t, p.name+"-"+string(theme), capture(t, ctx, nil))
				})
			}
			t.Run("phone", func(t *testing.T) {
				ctx := openVisual(t, theme, phoneWidth, phoneHeight)
				matchGolden(t, "phone-"+string(theme), capture(t, ctx, nil))
			})
		})
	}
}

func shootSections(t *testing.T, theme colorTheme) {
	t.Helper()
	ctx := openTall(t, theme)
	ids := eval[[]string](t, ctx, `[...document.querySelectorAll("section.r-section")].map(s => s.id)`)
	require.NotEmpty(t, ids)

	for _, id := range ids {
		require.NotEmpty(t, id, "every showcase section needs an id to name its golden")
		t.Run(id, func(t *testing.T) {
			clip := clipOf(t, ctx, 0, "#"+id)
			matchGolden(t, id+"-"+string(theme), capture(t, ctx, &clip))
		})
	}
}

func shootOverlays(t *testing.T, theme colorTheme) {
	t.Helper()
	overlays := []struct {
		name, open string
		tall       bool
		shown      []string
	}{
		{
			name:  "dialog",
			open:  `document.getElementById("new-tariff").showModal()`,
			shown: []string{"#new-tariff"},
		},
		{
			name:  "menu",
			open:  `document.querySelector('[popovertarget="demo-menu"]').click()`,
			tall:  true,
			shown: []string{`[popovertarget="demo-menu"]`, "#demo-menu"},
		},
		{
			name:  "command",
			open:  `document.querySelector(".r-command-trigger").click()`,
			shown: []string{"#ruta-command"},
		},
	}
	for _, o := range overlays {
		t.Run(o.name, func(t *testing.T) {
			var ctx context.Context
			if o.tall {
				ctx = openTall(t, theme)
			} else {
				ctx = openVisual(t, theme, desktopWidth, desktopHeight)
			}
			eval[bool](t, ctx, `(() => { `+o.open+`; return true; })()`)
			settle(t, ctx)

			overlay := o.shown[len(o.shown)-1]
			require.True(t, eval[bool](t, ctx, `document.querySelector(`+jsString(overlay)+`).matches(":popover-open, [open]")`), "%s did not open", overlay)
			clip := clipOf(t, ctx, overlayMargin, o.shown...)
			matchGolden(t, o.name+"-"+string(theme), capture(t, ctx, &clip))
		})
	}
}

func openVisual(t *testing.T, theme colorTheme, width, height int64) context.Context {
	t.Helper()
	return openVisualPage(t, theme, "", width, height)
}

func openVisualPage(t *testing.T, theme colorTheme, path string, width, height int64) context.Context {
	t.Helper()
	ctx, cancel := chromedp.NewContext(browserCtx)
	t.Cleanup(cancel)
	ctx, cancelTimeout := context.WithTimeout(ctx, 2*time.Minute)
	t.Cleanup(cancelTimeout)

	require.NoError(t, chromedp.Do(ctx,
		chromedp.EmulateViewport(width, height),
		func(ctx context.Context, _ *chromedp.Target) (chromedp.Void, error) {
			_, err := chromedp.Call(ctx, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
				Features: []*emulation.MediaFeature{
					{Name: "prefers-color-scheme", Value: string(theme)},
					{Name: "prefers-reduced-motion", Value: "reduce"},
				},
			})
			return chromedp.Void{}, err
		},
		chromedp.Navigate(showcaseURL+path),
	))
	eval[bool](t, ctx, `(() => {
		document.dispatchEvent(new CustomEvent("ruta:theme", { detail: { pref: `+jsString(string(theme))+` } }));
		const still = document.createElement("style");
		still.textContent = "*, *::before, *::after { animation: none !important; transition: none !important; caret-color: transparent !important; }";
		document.head.append(still);
		return true;
	})()`)
	settle(t, ctx)
	return ctx
}

// openTall makes the viewport as high as the page, so that nothing scrolls and
// the sticky top bar never covers what is being shot.
func openTall(t *testing.T, theme colorTheme) context.Context {
	t.Helper()
	ctx := openVisual(t, theme, desktopWidth, desktopHeight)
	height := eval[int64](t, ctx, `document.documentElement.scrollHeight`)
	require.NoError(t, chromedp.Do(ctx, chromedp.EmulateViewport(desktopWidth, height)))
	settle(t, ctx)
	return ctx
}

func settle(t *testing.T, ctx context.Context) {
	t.Helper()
	_, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`(async () => {
		const frame = () => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
		await document.fonts.ready;
		await frame();
		document.activeElement?.blur();
		for (const a of document.getAnimations()) a.finish();
		await frame();
		return true;
	})()`, func(p *runtime.EvaluateParams) { chromedp.EvalAwaitPromise(p) }))
	require.NoError(t, err)
}

// clipOf is the page area that holds every element the selectors name.
func clipOf(t *testing.T, ctx context.Context, margin int, selectors ...string) page.Viewport {
	t.Helper()
	left, top := math.Inf(1), math.Inf(1)
	right, bottom := math.Inf(-1), math.Inf(-1)
	for _, s := range selectors {
		r := eval[[]float64](t, ctx, `(() => {
			const r = document.querySelector(`+jsString(s)+`).getBoundingClientRect();
			return [r.left + scrollX, r.top + scrollY, r.right + scrollX, r.bottom + scrollY];
		})()`)
		left, top = min(left, r[0]), min(top, r[1])
		right, bottom = max(right, r[2]), max(bottom, r[3])
	}
	left, top = max(0, math.Floor(left)-float64(margin)), max(0, math.Floor(top)-float64(margin))
	return page.Viewport{
		X: left, Y: top, Scale: 1,
		Width:  math.Ceil(right) + float64(margin) - left,
		Height: math.Ceil(bottom) + float64(margin) - top,
	}
}

func capture(t *testing.T, ctx context.Context, clip *page.Viewport) []byte {
	t.Helper()
	res, err := chromedp.Call(ctx, page.CaptureScreenshot, page.CaptureScreenshotParams{Clip: clip})
	require.NoError(t, err)
	return res.Data
}

func matchGolden(t *testing.T, name string, shot []byte) {
	t.Helper()
	actual, err := decodePNG(shot)
	require.NoError(t, err)
	golden := filepath.Join(goldenDir, name+".png")

	if *updateGoldens {
		require.NoError(t, writePNG(golden, actual))
		return
	}

	raw, err := os.ReadFile(golden)
	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("no golden %s; the shot is in %s. Run `make visual-update` and look at the new image", golden, saveOutput(t, name+".actual", actual))
	}
	require.NoError(t, err)
	want, err := decodePNG(raw)
	require.NoError(t, err)

	if want.Bounds() != actual.Bounds() {
		t.Fatalf("%s: size %v, golden %v; actual: %s", name, actual.Bounds().Size(), want.Bounds().Size(), saveOutput(t, name+".actual", actual))
	}

	d := comparePixels(want, actual)
	share := float64(d.over) / float64(want.Bounds().Dx()*want.Bounds().Dy())
	if d.changed > 0 {
		t.Logf("%s: %d pixels changed, max channel delta %d, %d over tolerance (share %.6f)", name, d.changed, d.maxDelta, d.over, share)
	}
	if share > maxDiffShare {
		t.Fatalf("%s differs from its golden: %d pixels (share %.6f, allowed %.6f); actual: %s, diff: %s",
			name, d.over, share, maxDiffShare, saveOutput(t, name+".actual", actual), saveOutput(t, name+".diff", d.image))
	}
}

type pixelDiff struct {
	changed, over int
	maxDelta      uint8
	// image is the golden faded to gray with the pixels over tolerance in red.
	image *image.NRGBA
}

func comparePixels(want, got *image.NRGBA) pixelDiff {
	d := pixelDiff{image: image.NewNRGBA(want.Bounds())}
	for y := want.Rect.Min.Y; y < want.Rect.Max.Y; y++ {
		for x := want.Rect.Min.X; x < want.Rect.Max.X; x++ {
			a, b := want.NRGBAAt(x, y), got.NRGBAAt(x, y)
			delta := max(channelDelta(a.R, b.R), channelDelta(a.G, b.G), channelDelta(a.B, b.B), channelDelta(a.A, b.A))
			d.maxDelta = max(d.maxDelta, delta)
			if delta > 0 {
				d.changed++
			}
			if delta > channelTolerance {
				d.over++
				d.image.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
				continue
			}
			gray := 192 + uint8((int(a.R)+int(a.G)+int(a.B))/12)
			d.image.SetNRGBA(x, y, color.NRGBA{R: gray, G: gray, B: gray, A: 255})
		}
	}
	return d
}

func channelDelta(a, b uint8) uint8 {
	return max(a, b) - min(a, b)
}

func decodePNG(b []byte) (*image.NRGBA, error) {
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("decode png: %w", err)
	}
	out := image.NewNRGBA(img.Bounds())
	draw.Draw(out, out.Rect, img, img.Bounds().Min, draw.Src)
	return out, nil
}

func writePNG(path string, img image.Image) error {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return fmt.Errorf("encode png: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create image directory: %w", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write image: %w", err)
	}
	return nil
}

// saveOutput writes a failure image and returns its path from the repository
// root.
func saveOutput(t *testing.T, name string, img image.Image) string {
	t.Helper()
	path := filepath.Join(outputDir, name+".png")
	require.NoError(t, writePNG(path, img))
	return filepath.Join("tools/browsertest", path)
}
