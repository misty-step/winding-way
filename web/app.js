function initApp(event) {
  "use strict";

  const life = new AbortController();
  const { signal } = life;
  window.addEventListener("winding:leave", () => life.abort(), { once: true });
  const byId = (id) => document.getElementById(id);
  const make = (tag, text = "", cls = "") => {
    const el = document.createElement(tag);
    el.className = cls;
    el.textContent = text;
    return el;
  };
  const anchor = (href, title, external = false) => {
    const a = make("a", title);
    a.href = href;
    if (external) {
      a.target = "_blank";
      a.rel = "noopener noreferrer";
    }
    return a;
  };
  const artwork = {
    light:
      '<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5"/>',
    dark: '<path d="M20 15.5A9 9 0 0 1 8.5 4 9 9 0 1 0 20 15.5Z"/>',
    bookmark: '<path d="M6 4q0-1 2-1h8q2 0 2 1v17l-6-4-6 4Z"/>',
  };
  function icon(button, shape, fill = false, size = 21) {
    // All geometry is fixed here. Item names and URL fragments are never HTML.
    button.innerHTML =
      '<svg aria-hidden="true" width="' +
      size +
      '" height="' +
      size +
      '" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" fill="' +
      (fill ? "currentColor" : "none") +
      '">' +
      artwork[shape] +
      "</svg>";
  }

  const theme = byId("theme");
  const themeKey = "winding-way-theme";
  const darkMedia = matchMedia("(prefers-color-scheme: dark)");
  let themeMode = "system";
  function resolvedTheme(value = themeMode) {
    if (value === "light" || value === "dark") return value;
    return darkMedia.matches ? "dark" : "light";
  }
  function setTheme(value) {
    themeMode = value === "light" || value === "dark" ? value : "system";
    document.documentElement.dataset.mode = themeMode;
    if (!theme) return;
    const active = resolvedTheme(themeMode);
    const next = active === "dark" ? "light" : "dark";
    const description =
      (active === "dark" ? "Dark" : "Light") +
      " mode. Switch to " +
      next +
      " mode";
    theme.hidden = false;
    theme.title = "Switch to " + next + " mode";
    theme.setAttribute("aria-label", description);
    theme.setAttribute("aria-pressed", String(active === "dark"));
    icon(theme, next);
  }
  function readTheme() {
    try {
      setTheme(localStorage.getItem(themeKey));
    } catch {
      setTheme("system");
    }
  }
  readTheme();
  darkMedia.addEventListener?.("change", () => {
    if (themeMode === "system") setTheme("system");
  }, { signal });
  theme?.addEventListener("click", () => {
    const next = resolvedTheme() === "dark" ? "light" : "dark";
    const root = document.documentElement;
    root.dataset.switching = "";
    setTheme(next);
    void root.offsetHeight;
    delete root.dataset.switching;
    try {
      localStorage.setItem(themeKey, next);
    } catch {
      /* Apply to this page only. */
    }
  });

  const notice = make("div", "", "ww-notice");
  notice.setAttribute("role", "status");
  document.body.append(notice);
  let removeNotice;
  function announce(text) {
    clearTimeout(removeNotice);
    notice.textContent = text;
    notice.getAnimations?.().forEach((motion) => {
      motion.currentTime = 0;
    });
    removeNotice = setTimeout(() => {
      notice.textContent = "";
    }, 3300);
  }
  async function copy(button, text, message) {
    byId("ww-manual-copy")?.remove();
    try {
      await navigator.clipboard.writeText(text);
      announce(message);
    } catch {
      const field = make("textarea");
      field.id = "ww-manual-copy";
      field.setAttribute("aria-label", "Select and copy this text");
      field.readOnly = true;
      field.value = text;
      button.after(field);
      field.select();
      announce("Select and copy the text below the button.");
    }
  }
  for (const button of document.querySelectorAll("[data-share]")) {
    button.hidden = false;
    button.addEventListener("click", () =>
      copy(button, location.origin + location.pathname, "Link copied."),
    );
  }

  // Only public IDs are persisted or shared. Never echo arbitrary URL input.
  const uniqueIDs = (values) => [
    ...new Set(
      values.filter(
        (id) => typeof id === "string" && /^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(id),
      ),
    ),
  ];
  document.addEventListener("click", async (e) => {
    const b = e.target.closest(".copy-prompt");
    if (!b) return;
    const p = b.previousElementSibling;
    try {
      await navigator.clipboard.writeText(p.textContent);
      b.textContent = "Copied";
    } catch {
      const range = document.createRange();
      range.selectNodeContents(p);
      getSelection().removeAllRanges();
      getSelection().addRange(range);
      b.textContent = "Text selected. Copy to use it.";
    }
    setTimeout(() => (b.textContent = "Copy prompt"), 2800);
  }, { signal });
  const listKey = "winding-way-saved-v1";
  const shelf = byId("saved-guide");
  let saved = [];
  let persistent = true;
  let catalog;
  let shown = [];
  let pair = [];
  function readSaved() {
    if (!persistent) return;
    try {
      const values = JSON.parse(localStorage.getItem(listKey) || "[]");
      if (!Array.isArray(values)) throw new Error("Unreadable bookmarks");
      saved = uniqueIDs(values);
    } catch {
      persistent = false;
    }
  }
  document.addEventListener("winding:results", renderBookmarks, { signal });
  function renderBookmarks() {
    for (const count of document.querySelectorAll("[data-count]"))
      if (count.textContent !== "(" + saved.length + ")")
        count.textContent = "(" + saved.length + ")";
    for (const savedLink of document.querySelectorAll("[data-saved-link]")) {
      const node = savedLink.firstChild;
      if (node && node.nodeType === Node.TEXT_NODE) {
        node.nodeValue =
          saved.length >= 2 ? "Compare saved options " : "View saved list ";
      }
    }
    for (const button of document.querySelectorAll("[data-save]")) {
      const active = saved.includes(button.dataset.save);
      if (
        !button.hidden &&
        button.getAttribute("aria-pressed") === String(active)
      )
        continue;
      button.hidden = false;
      button.classList.add("save");
      button.dataset.itemName ??= (
        button.getAttribute("aria-label") || ""
      ).replace(/^Save\s+/i, "");
      button.title = active ? "Remove from saved" : "Save";
      button.setAttribute(
        "aria-label",
        button.title + " " + button.dataset.itemName,
      );
      button.setAttribute("aria-pressed", String(active));
      icon(button, "bookmark", active);
      if (button.hasAttribute("data-label"))
        button.append(active ? "Saved" : button.dataset.label || "Save");
    }
  }
  function update(values) {
    saved = uniqueIDs(values);
    try {
      // Never replace a list we couldn't read with this page's temporary choices.
      if (persistent) localStorage.setItem(listKey, JSON.stringify(saved));
    } catch {
      persistent = false;
    }
    refresh();
    if (!persistent)
      announce("Storage unavailable. Changes last only on this page.");
    if (!matchMedia("(prefers-reduced-motion: reduce)").matches)
      byId("saved-count")?.animate?.(
        [
          { transform: "scale(1)" },
          { transform: "scale(1.35)", color: "#ffcb82" },
          { transform: "scale(1)" },
        ],
        { duration: 320, easing: "ease-out" },
      );
  }
  document.addEventListener("click", (e) => {
    const button = e.target.closest("[data-save]");
    if (!button) return;
    readSaved();
    const id = button.dataset.save;
    const hadFocus = shelf?.contains(button);
    const index = shown.indexOf(id);
    if (saved.includes(id)) update(saved.filter((v) => v !== id));
    else update([...saved, id]);
    if (hadFocus) {
      const buttons = shelf.querySelectorAll("[data-save]");
      (
        buttons[Math.min(index, buttons.length - 1)] ||
        byId("saved-empty").querySelector("a")
      ).focus({ preventScroll: true });
    }
  }, { signal });
  function sync() {
    readSaved();
    refresh();
  }
  function refresh() {
    if (catalog) renderShelf();
    renderBookmarks();
  }
  window.addEventListener("storage", (event) => {
    if (event.key === listKey || !event.key) sync();
    if (event.key === themeKey || !event.key) readTheme();
  }, { signal });
  window.addEventListener("pageshow", (event) => {
    if (event.persisted) {
      readTheme();
      sync();
    }
  }, { signal });
  sync();
  if (!shelf) return;

  const title = byId("saved-title");
  const intro = byId("saved-intro");
  const rows = byId("saved-rows");
  const add = byId("saved-add");
  const compare = byId("saved-compare");
  const link = byId("saved-link");
  const text = byId("saved-copy");
  const isStep = (item) => !!item.time;
  const summary = (item) =>
    [
      item.location,
      item.subject,
      isStep(item) ? item.time : item.kind,
      !isStep(item) && item.access,
      item.checked && "Source checked " + item.checked,
    ]
      .filter(Boolean)
      .join(" · ");
  const first = (item) => (isStep(item) ? "Make it easier" : "Getting started");
  const last = (item) => (isStep(item) ? "Take it further" : "Check first");
  function itemText(id) {
    const item = catalog[id];
    return [
      item.name,
      summary(item),
      item.fit,
      first(item) + " — " + item.try,
      last(item) + " — " + item.caveat,
      item.prompt && "A prompt to try — " + item.prompt,
      location.origin + item.href,
      item.url,
    ]
      .filter(Boolean)
      .join("\n");
  }
  function promptBox(item, inPair = false) {
    const box = make("div", "", "prompt");
    if (!inPair) box.append(make("h3", "A prompt to try"));
    const button = make("button", "Copy prompt", "copy-prompt");
    button.setAttribute("aria-label", "Copy prompt for " + item.name);
    box.append(make("p", item.prompt), button);
    return box;
  }
  function renderRow(id) {
    const item = catalog[id];
    const article = make("article", "", "ww-item");
    const heading = make("h2");
    heading.append(anchor(item.href, item.name));
    const save = make("button");
    save.dataset.save = id;
    save.dataset.itemName = item.name;
    article.append(
      heading,
      save,
      make("p", summary(item), "ww-meta"),
      make("p", item.fit),
    );
    for (const [label, detail] of [
      [first(item), item.try],
      [last(item), item.caveat],
    ]) {
      const p = make("p");
      p.append(make("strong", label + " "), detail);
      article.append(p);
    }
    if (item.prompt) article.append(promptBox(item));
    if (item.url)
      article.append(
        anchor(
          item.url,
          isStep(item) ? "Related source" : "Visit source",
          true,
        ),
      );
    return article;
  }
  function optionHeading(id, side) {
    const item = catalog[id];
    const head = make("th");
    head.scope = "col";
    head.append(anchor(item.href, item.name));
    if (shown.length > 2) {
      const picker = make("details");
      const trigger = make("summary", "Change");
      trigger.setAttribute("aria-label", "Change " + item.name);
      picker.append(trigger);
      for (const choice of shown) {
        if (pair.includes(choice)) continue;
        const button = make("button", catalog[choice].name);
        button.addEventListener("click", () => {
          pair[side] = choice;
          renderShelf();
          rows.querySelectorAll("summary")[side].focus({ preventScroll: true });
        });
        picker.append(button);
      }
      head.append(picker);
    }
    return head;
  }
  function comparison() {
    const table = make("table", "", "ww-pair");
    const tr = table.createTHead().insertRow();
    tr.append(...pair.map(optionHeading));
    const body = table.createTBody();
    const bothSteps = pair.every((id) => isStep(catalog[id]));
    const bothResources = pair.every((id) => !isStep(catalog[id]));
    const fields = [
      ["At a glance", summary],
      [bothSteps ? "Activity" : "What fits", (item) => item.fit],
      [
        bothSteps
          ? "Make it easier"
          : bothResources
            ? "Getting started"
            : "A first move",
        (item) => item.try,
      ],
      [
        bothSteps
          ? "Take it further"
          : bothResources
            ? "Check first"
            : "What to consider",
        (item) => item.caveat,
      ],
      ...(pair.some((id) => catalog[id].prompt)
        ? [[
            "AI prompt",
            (item) => item.prompt ? promptBox(item, true) : "No starter prompt",
          ]]
        : []),
      [
        "Sources",
        (item) =>
          item.url
            ? anchor(item.url, "Visit source", true)
            : anchor(item.href, "Open guide"),
      ],
    ];
    for (const [label, value] of fields) {
      const header = make("th", label);
      header.colSpan = 2;
      body.insertRow().append(header);
      const row = body.insertRow();
      for (const id of pair) row.insertCell().append(value(catalog[id]));
    }
    return table;
  }

  let sharedIDs;
  function readShare() {
    const params = new URLSearchParams(location.hash.slice(1));
    const sharedPair = params.get("pair");
    sharedIDs = (sharedPair ?? params.get("list"))?.split(",");
    const ids = sharedPair ? uniqueIDs(sharedIDs) : [];
    pair = ids.length === 2 ? ids : [];
  }
  readShare();
  function renderShelf() {
    byId("ww-manual-copy")?.remove();
    const shared = !!sharedIDs;
    const requested = sharedIDs ?? saved;
    shown = uniqueIDs(requested).filter((id) => Object.hasOwn(catalog, id));
    if (!pair.every((id) => shown.includes(id))) pair = [];
    const comparing = pair.length === 2;
    const allSaved = shown.every((id) => saved.includes(id));
    title.textContent = comparing
      ? "Side by side"
      : shared
        ? "Shared with you"
        : "Saved for later";
    intro.textContent = comparing
      ? shown.length > 2
        ? "Choose Change under either title to try a different pairing."
        : "See what each option involves and what to try first."
      : !shown.length
        ? shared
          ? "This link has no available items. Ask for a fresh link or explore the guide."
          : "Use the bookmark beside an activity or resource to keep it here."
        : shared
          ? "Keep the ideas that fit. Your own list stays separate."
          : "Saved on this device. Share a link, copy as text, or print your choices.";
    const warnings = [];
    if (!persistent)
      warnings.push("Storage unavailable. Changes last only on this page.");
    if (
      (!shared || shown.length) &&
      requested.some((id) => !shown.includes(id))
    )
      warnings.push("Some items are no longer available.");
    byId("saved-warning").textContent = warnings.join(" ");
    byId("saved-empty").hidden = !!shown.length;
    byId("saved-actions").hidden = !shown.length && !shared;
    byId("saved-mine").hidden = !shared;
    add.hidden = !shared || allSaved || (comparing && shown.length > 2);
    compare.hidden = shown.length < 2;
    compare.className = add.hidden ? "primary" : "alt";
    compare.textContent = comparing ? "Back to list" : "Compare";
    text.hidden = link.hidden = byId("saved-print").hidden = !shown.length;
    link.textContent = comparing ? "Copy pair link" : "Copy link";
    if (comparing) rows.replaceChildren(comparison());
    else rows.replaceChildren(...shown.map(renderRow));
  }
  compare.addEventListener("click", () => {
    pair = pair.length ? [] : shown.slice(0, 2);
    refresh();
    compare.focus({ preventScroll: true });
  });
  add.addEventListener("click", () => {
    readSaved();
    update([...saved, ...shown]);
    byId("saved-mine").focus({ preventScroll: true });
  });
  link.addEventListener("click", () => {
    const fragment = pair.length ? "#pair=" + pair.join(",") : "#list=" + shown.join(",");
    copy(
      link,
      location.origin + "/saved/" + fragment,
      "Link copied.",
    );
  });
  text.addEventListener("click", () =>
    copy(
      text,
      (pair.length ? pair : shown).map(itemText).join("\n\n"),
      "Copied with source links.",
    ),
  );
  byId("saved-print").addEventListener("click", () => window.print());
  window.addEventListener("hashchange", () => {
    readShare();
    refresh();
  }, { signal });
  function loadItems(request = fetch("/items.json", { signal })) {
    intro.textContent = "Opening your list…";
    request
      .then((response) => {
        if (!response.ok) throw new Error();
        return response.json();
      })
      .then((data) => {
        if (
          !data ||
          Array.isArray(data) ||
          !Object.keys(data).length ||
          Object.values(data).some(
            (item) =>
              !item?.name ||
              !/^\/(steps|resources)\/[a-z0-9-]+\/$/.test(item.href) ||
              !item.url?.startsWith("https://"),
          )
        )
          throw new Error();
        if (signal.aborted) return;
        catalog = data;
        refresh();
      })
      .catch(() => {
        if (signal.aborted) return;
        catalog = undefined;
        byId("saved-actions").hidden = true;
        intro.textContent =
          "Couldn’t load the guide. Your saved choices are unchanged.";
        const retry = make("button", "Try again", "alt");
        retry.addEventListener("click", () => {
          retry.disabled = true;
          loadItems();
        });
        rows.replaceChildren(retry);
      });
  }
  loadItems(event?.detail?.items);
}
window.addEventListener("winding:page", initApp);
initApp();
