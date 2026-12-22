// @ts-check
// dom.js — shared helpers: run an initialiser once per matching element,
// now and for every element added later (Datastar patches, SSE fragments).

/** @typedef {(el: Element) => void} Init */

/** @type {{ selector: string, init: Init }[]} */
const registry = [];
/** @type {WeakMap<Element, Set<Init>>} */
const done = new WeakMap();

/** @param {Element | Document} scope */
function apply(scope) {
  for (const { selector, init } of registry) {
    const self = scope instanceof Element && scope.matches(selector) ? [scope] : [];
    for (const el of [...self, ...scope.querySelectorAll(selector)]) {
      let seen = done.get(el);
      if (!seen) done.set(el, (seen = new Set()));
      if (seen.has(init)) continue;
      seen.add(init);
      init(el);
    }
  }
}

/** @type {MutationObserver | undefined} */
let observer;

/**
 * Call init(el) once for every element that matches selector, now and later.
 * @param {string} selector
 * @param {Init} init
 */
export function onElement(selector, init) {
  registry.push({ selector, init });
  apply(document);
  if (observer) return;
  observer = new MutationObserver((records) => {
    for (const r of records) {
      for (const n of r.addedNodes) if (n instanceof Element) apply(n);
    }
  });
  observer.observe(document.documentElement, { childList: true, subtree: true });
}

/**
 * The element an event started on, or null for text nodes and the window.
 * @param {Event} e
 * @returns {Element | null}
 */
export function targetOf(e) {
  return e.target instanceof Element ? e.target : null;
}

/**
 * Resolve href and return it only if it stays on this origin, so markup can
 * never send the user to another site or run a javascript: URL.
 * @param {string} href
 * @returns {URL | null}
 */
export function sameOriginURL(href) {
  try {
    const url = new URL(href, location.href);
    return url.origin === location.origin ? url : null;
  } catch {
    return null;
  }
}

/** Cancelable event sent before ruta navigates (detail.url): an app that swaps
 * pages itself calls preventDefault() and loads the page its own way. */
export const NAVIGATE_EVENT = 'ruta:navigate';

/** Navigate to a same-origin URL unless a ruta:navigate listener takes over.
 * @param {URL} url */
export function navigate(url) {
  const go = new CustomEvent(NAVIGATE_EVENT, { detail: { url: url.href }, cancelable: true });
  if (document.dispatchEvent(go)) location.assign(url);
}

/** localStorage that never throws (private modes, blocked storage). */
export const store = {
  /** @param {string} key */
  get(key) {
    try { return localStorage.getItem(key); } catch { return null; }
  },
  /** @param {string} key @param {string | null} value */
  set(key, value) {
    try {
      if (value === null) localStorage.removeItem(key);
      else localStorage.setItem(key, value);
    } catch {}
  },
};
