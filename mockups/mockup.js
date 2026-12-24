/* Mockup-only helper (P3). NOT part of the design and not for P4.
 * - picks the stylesheet: ?v=a|b|c, else the last choice, else a
 * - keeps ?v= on internal links, keys 1/2/3 switch the variant
 * - shows a small A/B/C switcher (hidden with ?shot=1 for screenshots)
 * - links marked data-mock show a short "not in the mockup" toast
 */
(function () {
  var SHEETS = { a: "css/a-terminal.css", b: "css/b-garden.css", c: "css/c-paper.css" };
  var NAMES = { a: "A terminal", b: "B garden", c: "C paper" };
  var params = new URLSearchParams(location.search);
  var v = params.get("v");
  if (!SHEETS[v]) { try { v = localStorage.getItem("mock-v"); } catch (e) { v = null; } }
  if (!SHEETS[v]) v = "a";
  var shot = params.has("shot");

  function apply(next) {
    v = next;
    var link = document.getElementById("theme");
    if (link) link.setAttribute("href", SHEETS[v]);
    try { localStorage.setItem("mock-v", v); } catch (e) {}
    params.set("v", v);
    history.replaceState(null, "", location.pathname + "?" + params.toString() + location.hash);
    document.querySelectorAll("a[href*='.html']").forEach(function (a) {
      a.setAttribute("href", a.getAttribute("href").split("?")[0] + "?v=" + v);
    });
    document.querySelectorAll("[data-mock-v]").forEach(function (b) {
      var on = b.getAttribute("data-mock-v") === v;
      b.style.background = on ? "#111" : "transparent";
      b.style.color = on ? "#fff" : "#111";
    });
  }

  // runs before <body> is parsed: swap the sheet before first paint
  var early = document.getElementById("theme");
  if (early) early.setAttribute("href", SHEETS[v]);

  var toastTimer;
  function toast(msg) {
    var t = document.getElementById("mock-toast");
    if (!t) {
      t = document.createElement("div");
      t.id = "mock-toast";
      t.style.cssText = "position:fixed;left:50%;bottom:4.5rem;transform:translateX(-50%);" +
        "background:#111;color:#fff;font:13px/1.4 system-ui,sans-serif;padding:.5rem .8rem;" +
        "border-radius:6px;box-shadow:0 2px 10px rgba(0,0,0,.3);z-index:1000;transition:opacity .2s";
      document.body.appendChild(t);
    }
    t.textContent = msg;
    t.style.opacity = "1";
    clearTimeout(toastTimer);
    toastTimer = setTimeout(function () { t.style.opacity = "0"; }, 1600);
  }

  document.addEventListener("DOMContentLoaded", function () {
    if (!shot) {
      var bar = document.createElement("div");
      bar.setAttribute("aria-label", "mockup variant");
      bar.style.cssText = "position:fixed;right:12px;bottom:12px;z-index:999;display:flex;gap:2px;" +
        "padding:3px;background:#f4f4f4;border:1px solid #bbb;border-radius:8px;" +
        "box-shadow:0 2px 10px rgba(0,0,0,.25);font:600 12px/1 system-ui,sans-serif";
      ["a", "b", "c"].forEach(function (k, i) {
        var b = document.createElement("button");
        b.type = "button";
        b.textContent = NAMES[k];
        b.title = "key " + (i + 1);
        b.setAttribute("data-mock-v", k);
        b.style.cssText = "border:0;border-radius:6px;padding:7px 9px;cursor:pointer;font:inherit";
        b.addEventListener("click", function () { apply(k); });
        bar.appendChild(b);
      });
      document.body.appendChild(bar);
    }
    document.addEventListener("click", function (ev) {
      var a = ev.target.closest && ev.target.closest("a[data-mock]");
      if (!a) return;
      ev.preventDefault();
      toast("not in the mockup: only home, essays, notes and one essay exist");
    });
    document.addEventListener("keydown", function (ev) {
      var t = ev.target;
      if ((t.closest && t.closest("input,textarea")) || ev.metaKey || ev.ctrlKey || ev.altKey) return;
      var k = { "1": "a", "2": "b", "3": "c" }[ev.key];
      if (k) apply(k);
    });
    apply(v);
  });
})();
