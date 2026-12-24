// Site search (P5.3): loads search-index.json on the first keystroke,
// matches every query token as a substring (all must match), counts title
// hits threefold and lists the top 20 with an excerpt. "/" focuses the field.
(() => {
  const input = document.getElementById("search-input");
  const list = document.getElementById("search-results");
  const count = document.getElementById("search-count");
  const empty = document.getElementById("search-empty");
  if (!input || !list) return;
  const root = new URL("../../", document.currentScript.src); // static/js/ -> site root
  let loading = null;

  const load = () => (loading ||= fetch(new URL("search-index.json", root))
    .then((r) => r.json())
    .then((docs) => docs.map((d) => ({ ...d, lt: d.t.toLowerCase(), lr: [d.b, (d.g || []).join(" "), d.x].join(" ").toLowerCase() }))));
  const hits = (text, tok) => text.split(tok).length - 1;
  const esc = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

  function score(d, tokens) {
    let s = 0;
    for (const tok of tokens) {
      const n = 3 * hits(d.lt, tok) + hits(d.lr, tok);
      if (!n) return 0;
      s += n;
    }
    return s;
  }

  function excerpt(d, tokens) {
    const lx = d.x.toLowerCase();
    const found = tokens.map((t) => lx.indexOf(t)).filter((i) => i >= 0);
    if (!found.length) return d.b || d.x.slice(0, 160);
    const at = Math.min(...found);
    let a = Math.max(0, at - 60), b = Math.min(d.x.length, at + 140);
    if (a > 0) a = d.x.indexOf(" ", a) + 1;
    if (b < d.x.length && d.x.lastIndexOf(" ", b) > at) b = d.x.lastIndexOf(" ", b);
    return (a > 0 ? "… " : "") + d.x.slice(a, b) + (b < d.x.length ? " …" : "");
  }

  function mark(el, text, tokens) {
    text.split(new RegExp("(" + tokens.map(esc).join("|") + ")", "giu")).forEach((part, i) => {
      if (i % 2 === 0) return el.append(part);
      const m = document.createElement("mark");
      m.textContent = part;
      el.append(m);
    });
  }

  function render(docs) {
    const q = input.value.trim();
    const tokens = q.toLowerCase().split(/\s+/).filter(Boolean);
    history.replaceState(null, "", q ? "?q=" + encodeURIComponent(q) : location.pathname);
    list.textContent = "";
    const top = tokens.length ? docs.map((d) => [score(d, tokens), d]).filter(([s]) => s > 0).sort((x, y) => y[0] - x[0]).slice(0, 20) : [];
    for (const [, d] of top) {
      const li = document.createElement("li");
      li.className = "note-item";
      li.dataset.type = d.k;
      li.dataset.status = d.s;
      li.innerHTML = '<a class="item-title"></a><p class="item-blurb"></p><p class="item-meta"><span class="item-type"></span><span class="item-status"></span></p>';
      const st = li.querySelector(".item-status");
      st.textContent = st.title = d.s;
      const a = li.querySelector(".item-title");
      a.textContent = d.t;
      a.href = new URL(d.u.replace(/^\//, ""), root);
      mark(li.querySelector(".item-blurb"), excerpt(d, tokens), tokens);
      li.querySelector(".item-type").textContent = d.k;
      list.append(li);
    }
    count.textContent = tokens.length ? top.length : "";
    empty.hidden = !tokens.length || top.length > 0;
  }

  const run = () => load().then(render);
  input.addEventListener("input", run);
  input.form.addEventListener("submit", (e) => { e.preventDefault(); run(); });
  document.addEventListener("keydown", (e) => {
    const el = document.activeElement;
    if (e.key !== "/" || e.ctrlKey || e.metaKey || e.altKey || /^(INPUT|TEXTAREA|SELECT)$/.test(el.tagName) || el.isContentEditable) return;
    e.preventDefault();
    input.focus();
    input.select();
  });
  const q = new URLSearchParams(location.search).get("q");
  if (q) { input.value = q; run(); }
})();
