// Keep links and complete static documents as the fallback. Enhance the main
// destinations and regional selectors in browsers with native history support.
(() => {
  if (!window.navigation) return;

  const views = new WeakMap();
  let activePath = location.pathname;
  const release = 'meta[name="mercury-release"]';
  const destinations = ".top a, a[data-region], a[data-saved-link], #saved-mine, #library-filters";
  const metadata = [
    "title", 'link[rel="canonical"]', 'meta[name="description"]',
    'meta[property^="og:"]', 'meta[name="robots"]',
  ].join(",");

  navigation.addEventListener("navigate", (event) => {
    const link = event.sourceElement;
    const url = new URL(event.destination.url);
    const back = event.navigationType === "traverse";
    if (!event.canIntercept || event.hashChange || event.downloadRequest !== null ||
        url.origin !== location.origin) return;
    if (back) {
      // Collection hashes and shared lists have their own in-page handlers.
      if (!event.destination.sameDocument || url.pathname === activePath) return;
    } else if (!link?.matches(destinations)) return;

    const region = link?.hasAttribute("data-region");
    const library = link?.id === "library-filters";
    const search = document.querySelector("#lookup, #search");
    // Search terms live only in memory. Keep them out of history state and URLs.
    views.set(navigation.currentEntry, {
      query: search?.value,
      free: document.querySelector("#free")?.getAttribute("aria-pressed"),
      filters: document.querySelector("#filters")?.getAttribute("aria-expanded"),
    });
    const restore = back
      ? views.get(navigation.entries()[event.destination.index])
      : library && { query: search.value, filters: "true" };
    const offset = document.querySelector(".shelf")?.scrollLeft;
    const retainFilters = region && !document.getElementById("options").hidden;
    link?.setAttribute("aria-busy", "true");
    event.intercept({
      scroll: region ? "manual" : "after-transition",
      focusReset: "manual",
      async handler() {
        try {
          const { signal } = event;
          // Start the index and the page together. Saved owns the retry UI.
          const items = url.pathname === "/saved/"
            ? fetch("/items.json", { signal }).catch(() => Response.error())
            : undefined;
          const response = await fetch(url, { signal });
          if (!response.ok || response.redirected) throw new Error();
          const html = await response.text();
          if (signal.aborted) return;
          const page = new DOMParser().parseFromString(html, "text/html");
          if (!page.querySelector("main") ||
              page.querySelector(release)?.content !== document.querySelector(release).content)
            throw new Error();

          window.dispatchEvent(new Event("winding:leave"));
          // Scripts stay in the original head. Copy only page-specific metadata.
          document.head.querySelectorAll(metadata).forEach((el) => el.remove());
          document.head.append(...page.head.querySelectorAll(metadata));
          // DOMParser parses noscript children as live markup, including styles.
          page.body.querySelectorAll("noscript").forEach((el) => el.remove());
          document.body.replaceWith(page.body);
          activePath = url.pathname;
          const field = document.querySelector("#lookup, #search");
          if (field && restore?.query) field.value = restore.query;
          if (restore?.free) document.querySelector("#free")?.setAttribute("aria-pressed", restore.free);
          const shelf = document.querySelector(".shelf");
          if (shelf && region) shelf.scrollLeft = offset;
          window.dispatchEvent(new CustomEvent("winding:page", { detail: { items } }));
          if (retainFilters || restore?.filters === "true")
            document.getElementById("filters")?.click();
          const focus = region ? shelf.querySelector("[aria-current]") : document.querySelector("main");
          focus.focus({ preventScroll: true });
        } catch {
          // A new release, a missing route or a failed fetch needs a real visit.
          if (!event.signal.aborted) location.reload();
        } finally {
          link?.removeAttribute("aria-busy");
        }
      },
    });
  });
})();
