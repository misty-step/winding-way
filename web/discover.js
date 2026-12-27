function initDiscover() {
  "use strict";
  if (!document.getElementById("choices")) return;
  const life = new AbortController();
  const { signal } = life;
  window.addEventListener("winding:leave", () => life.abort(), { once: true });
  const $ = (id) => document.getElementById(id);
  const search = $("lookup"),
    list = $("choices"),
    free = $("free"),
    more = $("other-topics");
  const topics = [...document.querySelectorAll("[data-topic]")],
    locations = [...document.querySelectorAll("[data-local]")];
  const records = [...list.children].map((row) => {
    const d = row.dataset;
    const label = row.querySelector(".rname").textContent;
    const tags = topics
      .filter((t) => t.dataset.ids.split(" ").includes(d.key))
      .map(
        (t) =>
          t.textContent +
          " " +
          (t.dataset.topic === "baby" ? "newborn infant first books" : ""),
      )
      .join(" ");
    return {
      row,
      key: d.key,
      title: label.toLowerCase(),
      text: [
        label,
        tags,
        d.region,
        d.subject,
        d.kind,
        d.access,
        d.key,
        row.querySelector(".fit").textContent,
        row.querySelector(".place")?.textContent,
        row.querySelector(".prompt")?.textContent,
      ]
        .join(" ")
        .replaceAll("-", " ")
        .toLowerCase(),
    };
  });
  const reduced = matchMedia("(prefers-reduced-motion:reduce)");
  function reveal(el, i = 0) {
    if (reduced.matches || !el.animate) return;
    el.getAnimations().forEach((a) => a.cancel());
    el.animate(
      [
        { opacity: 0.58, transform: "translateY(6px)" },
        { opacity: 1, transform: "none" },
      ],
      {
        duration: 195,
        delay: i * 15,
        fill: "backwards",
        easing: "cubic-bezier(.2,.78,.2,1)",
      },
    );
  }
  function expand(open) {
    if (more.getAttribute("aria-expanded") === String(open)) return;
    more.parentElement.classList.toggle("expanded", open);
    more.setAttribute("aria-expanded", open);
    more.textContent = open ? "Fewer topics" : "More topics";
    if (open && matchMedia("(max-width:870px)").matches)
      topics.slice(5).forEach((t, i) => reveal(t, i));
  }
  more.onclick = () => {
    const panel = more.parentElement;
    const height = panel.offsetHeight;
    expand(more.getAttribute("aria-expanded") !== "true");
    if (!reduced.matches && panel.animate) {
      panel.getAnimations().forEach((a) => a.cancel());
      panel.animate(
        [
          { height: height + "px", overflow: "clip" },
          { height: panel.offsetHeight + "px", overflow: "clip" },
        ],
        { duration: 220, easing: "ease-out" },
      );
    }
  };
  const on = (btn, active) => btn.setAttribute("aria-pressed", active);
  const matchesQuery = (r, words) =>
    words.every((w) => (w === "ai" ? /\bai\b/.test(r.text) : r.text.includes(w)));
  let region = "sacramento",
    current = topics[0];
  function scopeLabel() {
    if (current.dataset.topic === "places")
      return (
        locations.find((b) => b.dataset.local === region)?.textContent ||
        current.textContent
      );
    return current.textContent;
  }
  function refresh(animate = true) {
    const q = search.value.trim().toLowerCase().replaceAll("-", " ");
    const words = q ? q.split(/\s+/) : [];
    const onlyFree = free.getAttribute("aria-pressed") === "true";
    const d = current.dataset,
      nearby = d.topic === "places",
      scoped = d.topic !== "all";
    const order = d.ids.trim().split(/\s+/);
    const scope = scopeLabel();
    topics.forEach((b) => on(b, b === current));
    locations.forEach((b) => on(b, b.dataset.local === region));

    document.querySelector(".locations").hidden = !nearby;
    $("collection-title").textContent = d.title;
    $("intro").textContent = d.intro;
    search.setAttribute(
      "aria-label",
      scoped ? "Search in " + scope : "Search all resources",
    );
    $("library-filters").search = onlyFree ? "?access=Free" : "";
    $("clear-search").hidden = !search.value;
    $("reset").hidden = !q && !onlyFree;
    $("reset").textContent =
      q && onlyFree ? "Clear filters" : q ? "Clear search" : "Show all prices";
    $("more").hidden = !!q || !scoped;

    const matchesAccess = (r) => !onlyFree || r.row.dataset.access === "Free";
    const inScope = (r) =>
      nearby ? r.row.dataset.region === region : !scoped || order.includes(r.key);

    const rows = records.filter((r) => {
      if (!matchesAccess(r) || !inScope(r)) return false;
      return !q || matchesQuery(r, words);
    });
    const allMatches =
      q && scoped
        ? records.filter((r) => matchesAccess(r) && matchesQuery(r, words)).length
        : rows.length;

    if (q)
      rows.sort(
        (a, b) =>
          Number(b.title.includes(q)) - Number(a.title.includes(q)) ||
          (scoped && !nearby ? order.indexOf(a.key) - order.indexOf(b.key) : 0),
      );
    else if (scoped && !nearby)
      rows.sort((a, b) => order.indexOf(a.key) - order.indexOf(b.key));
    for (const detail of list.querySelectorAll("details[open]")) {
      detail.open = false;
      updateLabel(detail);
    }
    list.replaceChildren(...rows.map((r) => r.row));
    document.dispatchEvent(new Event("winding:results"));

    const matchWord = rows.length === 1 ? "match" : "matches";
    $("result-count").textContent = q
      ? scoped
        ? `${rows.length} ${matchWord} in ${scope}`
        : `${rows.length} ${matchWord} across all resources`
      : rows.length + (rows.length === 1 ? " resource" : " resources");

    const searchAll = $("search-all");
    const empty = !rows.length;
    if (q && scoped && !(empty && allMatches > 0)) {
      searchAll.hidden = false;
      searchAll.textContent =
        allMatches > rows.length
          ? `Search all resources (${allMatches})`
          : "Search all resources";
    } else {
      searchAll.hidden = true;
    }

    $("no-results").hidden = !empty;
    if (empty) {
      const widen = $("widen-search");
      const resetAll = $("reset-all");
      if (q && scoped) {
        $("no-results-title").textContent = `No matches in ${scope}`;
        if (allMatches > 0) {
          $("no-results-text").textContent =
            `${allMatches} ${allMatches === 1 ? "resource matches" : "resources match"} across all collections.`;
          widen.hidden = false;
          widen.textContent = `Search all resources (${allMatches})`;
          resetAll.textContent = onlyFree ? "Clear filters" : "Clear search";
        } else {
          $("no-results-text").textContent = onlyFree
            ? "No free resources match across any collection. Try clearing filters or another term."
            : "Try another name, skill or place.";
          widen.hidden = true;
          resetAll.textContent = "Show all resources";
        }
      } else {
        $("no-results-title").textContent = "No matches yet";
        $("no-results-text").textContent = onlyFree
          ? "No free resources match here. Try clearing filters or browsing all resources."
          : "Try another name or browse all resources.";
        widen.hidden = true;
        resetAll.textContent = "Show all resources";
      }
    }

    if (animate) reveal($("collection-title"));
    if (animate) rows.slice(0, 5).forEach((r, i) => reveal(r.row, i));
  }
  function select(btn, scroll = false) {
    current = btn;
    expand(topics.indexOf(btn) > 4);
    const hash =
      "#" +
      btn.dataset.topic +
      (btn.dataset.topic === "places" ? "/" + region : "");
    if (location.hash !== hash) {
      history.pushState(null, "", hash);
      lastHash = location.hash;
    }
    refresh();
    const heading = $("collection-title");
    const bounds = heading.getBoundingClientRect();
    const results = list.childElementCount ? list : $("no-results");
    if (scroll || bounds.top < 90 || results.getBoundingClientRect().top >= innerHeight) {
      heading.scrollIntoView({
        block: "start",
        behavior: reduced.matches ? "instant" : "smooth",
      });
    }
  }
  let lastHash = location.hash;
  function loadTopic(animate = false) {
    lastHash = location.hash;
    const [topic, place] = location.hash.slice(1).split("/");
    current = topics.find((t) => t.dataset.topic === topic) || topics[0];
    if (locations.some((b) => b.dataset.local === place)) region = place;
    expand(topics.indexOf(current) > 4);
    refresh(animate);
  }
  // Reset Discover cleanly from a topic hash or filter instead of trapping the reader.
  for (const navHome of document.querySelectorAll('.top a[href="/"]')) {
    navHome.addEventListener("click", (e) => {
      if (e.metaKey || e.ctrlKey || e.altKey || e.shiftKey) return;
      const needsReset =
        location.hash !== "" ||
        current !== topics[0] ||
        search.value !== "" ||
        free.getAttribute("aria-pressed") === "true";
      e.preventDefault();
      if (needsReset) {
        current = topics[0];
        search.value = "";
        on(free, false);
        expand(false);
        if (location.hash) {
          history.pushState(null, "", location.pathname + location.search);
          lastHash = "";
        }
        refresh(true);
      }
      if (scrollY > 0) {
        window.scrollTo({
          top: 0,
          behavior: reduced.matches ? "instant" : "smooth",
        });
      }
      if (!needsReset) {
        navHome.classList.add("reselected");
        setTimeout(() => navHome.classList.remove("reselected"), 240);
      }
      if (e.detail === 0 || (!needsReset && matchMedia("(pointer:fine)").matches))
        search.focus({ preventScroll: true });
    });
  }
  topics.forEach((btn) => (btn.onclick = () => select(btn)));
  locations.forEach(
    (btn) =>
      (btn.onclick = () => {
        region = btn.dataset.local;
        select(current);
      }),
  );
  $("more").onclick = () => select(topics.at(-1), true);
  $("search-all").onclick = () => select(topics.at(-1));
  $("widen-search").onclick = () => select(topics.at(-1));
  $("reset-all").onclick = () => {
    const stayInScope = !$("widen-search").hidden;
    on(free, false);
    search.value = "";
    if (stayInScope) refresh();
    else select(topics.at(-1), true);
  };
  free.onclick = () => {
    on(free, free.getAttribute("aria-pressed") !== "true");
    refresh();
  };
  $("reset").onclick = () => {
    on(free, false);
    search.value = "";
    refresh();
  };
  $("clear-search").onclick = () => {
    search.value = "";
    refresh();
    search.focus();
  };
  search.oninput = () => refresh(false);
  search.onkeydown = (e) => {
    if (e.key === "Enter") list.querySelector("summary")?.focus();
  };
  function updateLabel(detail) {
    const label = detail.querySelector(".decision");
    label.firstChild.nodeValue = detail.open
      ? "Close details"
      : detail.querySelector(".prompt")
        ? "Details & AI prompt"
        : "See details";
  }
  list.addEventListener(
    "toggle",
    (e) => {
      if (e.target.tagName === "DETAILS") updateLabel(e.target);
    },
    true,
  );
  function onRouteChange() {
    if (location.pathname !== "/" || location.hash === lastHash) return;
    loadTopic(true);
  }
  window.addEventListener("hashchange", onRouteChange, { signal });
  window.addEventListener("popstate", onRouteChange, { signal });
  loadTopic();
}
window.addEventListener("winding:page", initDiscover);
initDiscover();
