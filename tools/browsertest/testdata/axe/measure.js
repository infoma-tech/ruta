(el) => {
	const { scrollX, scrollY } = window;
	const paint = document.createElement("canvas").getContext("2d", { willReadFrequently: true });
	const fill = (color, alpha) => {
		paint.globalAlpha = alpha;
		paint.fillStyle = color;
		paint.fillRect(0, 0, 1, 1);
		return [...paint.getImageData(0, 0, 1, 1).data].slice(0, 3);
	};
	const opaque = (color) => {
		paint.clearRect(0, 0, 1, 1);
		paint.globalAlpha = 1;
		paint.fillStyle = color;
		paint.fillRect(0, 0, 1, 1);
		return paint.getImageData(0, 0, 1, 1).data[3] === 255;
	};

	const layers = [];
	let alpha = 1;
	let surface = null;
	for (let node = el; node && !surface; node = node.parentElement) {
		const style = getComputedStyle(node);
		if (style.backgroundImage !== "none") return "an image lies behind the text";
		layers.unshift(style.backgroundColor);
		if (opaque(style.backgroundColor)) surface = node;
		else alpha *= Number(style.opacity);
	}

	const covering = () => {
		el.scrollIntoView({ block: "center", inline: "center", behavior: "instant" });
		const range = document.createRange();
		range.selectNodeContents(el);
		const box = [...range.getClientRects()].find((r) => r.width && r.height);
		if (!box) return "it has no text on screen";
		for (const hit of document.elementsFromPoint(box.x + box.width / 2, box.y + box.height / 2)) {
			if (hit === surface) break;
			if (!el.contains(hit) && !hit.contains(el)) return "another element overlaps the text: " + hit.outerHTML.slice(0, 80);
		}
		return "";
	};
	const covered = covering();
	window.scrollTo({ left: scrollX, top: scrollY, behavior: "instant" });
	if (covered !== "") return covered;

	fill("Canvas", 1);
	const luminance = (rgb) => rgb
		.map((c) => c / 255)
		.map((c) => c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)
		.reduce((sum, c, i) => sum + c * [0.2126, 0.7152, 0.0722][i], 0);
	const background = layers.map((color) => fill(color, 1)).at(-1);
	const style = getComputedStyle(el);
	const text = fill(style.color, alpha);
	const [low, high] = [luminance(background), luminance(text)].sort((a, b) => a - b);
	const ratio = (high + 0.05) / (low + 0.05);
	const size = parseFloat(style.fontSize);
	const needed = size >= 24 || (size >= 18.66 && Number(style.fontWeight) >= 700) ? 3 : 4.5;
	return ratio >= needed ? "" : "measured contrast " + ratio.toFixed(2) + ", needs " + needed;
}
