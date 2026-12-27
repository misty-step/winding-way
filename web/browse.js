function initBrowse() {
  if (!document.getElementById("results")) return;
  const byId = (id) => document.getElementById(id);
  const params = new URLSearchParams(location.search);
  const groups = [...document.querySelectorAll("[data-filter]")];
  const search = byId("search");
  const toggle = byId("filters");
  const panel = byId("options");
  const results = [...byId("results").querySelectorAll(".entry")].map((el) => ({
    el,
    text: [el.dataset.subject, el.textContent].join(" ").toLowerCase(),
  }));
  const selected = new Map();
  for (const group of groups) {
    const key = group.dataset.filter;
    const buttons = [...group.querySelectorAll("button")];
    const choose = (value) => {
      for (const button of buttons) {
        const active = value === button.dataset.value;
        button.setAttribute("aria-pressed", String(active));
        if (active && value) selected.set(key, [value, button.textContent]);
      }
      if (!value) selected.delete(key);
    };
    const match = params.get(key);
    if (buttons.some((b) => b.dataset.value === match)) choose(match);
    group.addEventListener("click", (event) => {
      const b = event.target.closest("button");
      if (!b) return;
      choose(b.dataset.value);
      document.dispatchEvent(
        new CustomEvent("mercury:filter_changed", {
          detail: { axis: key, value: b.dataset.value },
        }),
      );
      update();
    });
    byId("clear").addEventListener("click", () => choose(""));
  }
  function update() {
    const words = search.value.trim().toLowerCase().split(/\s+/);
    let count = 0;
    for (const { el, text } of results) {
      let visible = words.every((w) => text.includes(w));
      for (const [key, [value]] of selected) {
        const data = el.dataset[key];
        if (key === "stage" ? !data.split(" ").includes(value) : data !== value)
          visible = false;
      }
      el.hidden = !visible;
      if (visible) count++;
    }
    const labels = [...selected.values()].map(([, label]) => label);
    byId("count").textContent = [
      count + " result" + (count === 1 ? "" : "s"),
      ...labels,
    ].join(" · ");
    byId("clear").hidden = !selected.size && !search.value;
    byId("empty").hidden = count !== 0;
    toggle.textContent = selected.size
      ? "Filters (" + selected.size + ")"
      : "Filters";
    // Only enumerated choices belong in navigation URLs. Search text stays local.
    const choices = new URLSearchParams();
    for (const [key, [value]] of selected) choices.set(key, value);
    const suffix = choices.size ? "?" + choices : "";
    for (const a of document.querySelectorAll("[data-region]")) {
      a.search = suffix;
    }
    if (location.search !== suffix)
      history.replaceState(null, "", location.pathname + suffix + location.hash);
  }
  search.addEventListener("input", update);
  toggle.addEventListener("click", () => {
    panel.hidden = !panel.hidden;
    toggle.setAttribute("aria-expanded", String(!panel.hidden));
  });
  byId("clear").addEventListener("click", () => {
    search.value = "";
    update();
    search.focus({ preventScroll: true });
  });
  byId("tools").hidden = false;
  const active = document.querySelector('nav.shelf [aria-current="page"]');
  if (active) {
    const shelf = active.parentElement;
    const left = active.getBoundingClientRect().left - shelf.getBoundingClientRect().left;
    if (left < 0) shelf.scrollLeft += left;
    else if (left + active.offsetWidth > shelf.clientWidth)
      shelf.scrollLeft += left + active.offsetWidth - shelf.clientWidth;
  }
  update();
}
window.addEventListener("winding:page", initBrowse);
initBrowse();
