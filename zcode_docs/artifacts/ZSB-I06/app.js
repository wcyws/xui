/* ZSB-I06 offline browser app logic.
 * Deterministic, dependency-free, file://-only: no fetch, no XHR, no network APIs.
 * All data comes from the local data.js assignment to window.ZSB_DATA.
 */
(function () {
  "use strict";

  var CAP = 200; // deterministic render cap per group

  var GROUPS = [
    { key: "paths", label: "Paths" },
    { key: "functions", label: "Functions" },
    { key: "headings", label: "Headings" },
    { key: "reference_tokens", label: "Reference tokens" },
    { key: "unresolved", label: "Unresolved" }
  ];

  function el(tag, cls, text) {
    var n = document.createElement(tag);
    if (cls) { n.className = cls; }
    if (text !== undefined && text !== null) { n.textContent = String(text); }
    return n;
  }

  function lower(s) { return String(s == null ? "" : s).toLowerCase(); }

  /* ---------- index construction (deterministic sorts) ---------- */

  function buildIndices(data) {
    var paths = data.paths.map(function (p) {
      return {
        axis: "paths",
        id: p.path,
        path: p.path,
        match: lower(p.path),
        record: p.record,
        meta: countsLabel(p.counts) + "record counts: " + JSON.stringify(p.counts)
      };
    });

    var functions = data.functions.map(function (f) {
      var docPaths = Object.keys(f.record.mention_lines).length;
      return {
        axis: "functions",
        id: f.function_id,
        match: lower(f.function_id),
        record: f.record,
        meta: "doc mentions: " + f.doc_mention_count +
          " | source-comment mentions: " + f.source_comment_mention_count +
          " | docs mentioning: " + docPaths +
          " | PM worker docs: " + (f.pm_worker_docs ? f.pm_worker_docs.length : 0)
      };
    });

    var headings = [];
    data.headings.forEach(function (h) {
      headings.push({
        axis: "headings",
        id: h.path + "#L" + h.line + ":" + h.anchor,
        path: h.path,
        match: lower(h.text + " " + h.anchor + " " + h.path),
        exactValues: [lower(h.text), lower(h.anchor)],
        record: h,
        meta: h.path + " | line " + h.line + " | level " + h.level
      });
    });

    var tokens = data.reference_tokens.map(function (t) {
      return {
        axis: "reference_tokens",
        id: t.token,
        match: lower(t.token + " " + t.kind + " " + (t.repository || "")),
        record: t,
        meta: "kind: " + t.kind + " | mentions: " + t.mention_count +
          (t.repository ? " | repository: " + t.repository : " | repository: (none)")
      };
    });

    var unresolved = data.unresolved.map(function (u) {
      var bits = ["source: " + u.source];
      if (u.reason) { bits.push("reason: " + u.reason); }
      if (u.artifact) { bits.push("artifact: " + u.artifact); }
      if (u.task) { bits.push("task: " + u.task); }
      return {
        axis: "unresolved",
        id: u.source + "[" + u.index + "]",
        match: lower([u.reason, u.artifact, u.task, u.key, JSON.stringify(u.record)].join(" ")),
        record: u,
        meta: bits.join(" | ")
      };
    });

    var idx = {};
    idx.paths = paths;
    idx.functions = functions;
    idx.headings = headings;
    idx.reference_tokens = tokens;
    idx.unresolved = unresolved;
    return idx;
  }

  function countsLabel(c) {
    var parts = [];
    [
      ["headings", "headings"], ["function_mentions", "function mentions"],
      ["links_out", "links out"], ["references", "references"],
      ["tables", "tables"], ["fenced_code_blocks", "fenced blocks"],
      ["inline_code_spans", "inline code spans"]
    ].forEach(function (pair) {
      if (c[pair[0]]) { parts.push(c[pair[0]] + " " + pair[1]); }
    });
    return parts.length ? parts.join(" | ") + " || " : "";
  }

  /* ---------- search ---------- */

  function searchGroup(items, query) {
    var q = lower(query);
    if (!q) { return items.slice(); }
    var out = [];
    for (var i = 0; i < items.length; i++) {
      if (items[i].match.indexOf(q) !== -1) { out.push(items[i]); }
    }
    return out;
  }

  function isExact(item, query) {
    var q = String(query);
    if (item.id === q) { return true; }
    if (item.exactValues) {
      for (var i = 0; i < item.exactValues.length; i++) {
        if (item.exactValues[i] === lower(q)) { return true; }
      }
    }
    return false;
  }

  /* ---------- rendering ---------- */

  function renderProvenance(data) {
    var host = document.getElementById("provenance-body");
    if (!host) { return; }
    var grid = el("div", "prov-grid");

    var inBlock = el("div", "prov-block");
    inBlock.appendChild(el("h3", null, "Frozen inputs (verified by SHA-256 before generation)"));
    var ul = el("ul");
    data.provenance.inputs.forEach(function (inp) {
      var li = el("li");
      li.appendChild(el("span", "mono", inp.path));
      li.appendChild(el("div", "hash", inp.role));
      li.appendChild(el("div", "hash", "sha256: " + inp.sha256));
      ul.appendChild(li);
    });
    inBlock.appendChild(ul);
    grid.appendChild(inBlock);

    var metaBlock = el("div", "prov-block");
    metaBlock.appendChild(el("h3", null, "Frozen base commits and upstream generator"));
    var mul = el("ul");
    [
      ["task", data.provenance.task_id],
      ["source base commit", data.provenance.source_base_commit],
      ["mailbox base commit", data.provenance.mailbox_base_commit],
      ["upstream generator", data.provenance.generator_upstream],
      ["upstream determinism note", data.provenance.determinism_note]
    ].forEach(function (pair) {
      var li = el("li");
      li.appendChild(el("span", null, pair[0] + ": "));
      li.appendChild(el("span", "hash", pair[1]));
      mul.appendChild(li);
    });
    metaBlock.appendChild(mul);
    grid.appendChild(metaBlock);

    var joinBlock = el("div", "prov-block");
    joinBlock.appendChild(el("h3", null, "Join rules recorded in frozen inputs"));
    var jul = el("ul");
    data.provenance.join_rules.forEach(function (r) { jul.appendChild(el("li", null, r)); });
    joinBlock.appendChild(jul);
    grid.appendChild(joinBlock);

    var countBlock = el("div", "prov-block");
    countBlock.appendChild(el("h3", null, "Counts as recorded in frozen summary input"));
    var chips = el("div", "counts");
    Object.keys(data.provenance.index_counts).sort().forEach(function (k) {
      var v = data.provenance.index_counts[k];
      var chip = el("span", "chip");
      if (typeof v === "object") {
        var sub = [];
        Object.keys(v).sort().forEach(function (sk) { sub.push(sk + "=" + v[sk]); });
        chip.textContent = k + ": " + sub.join(", ");
      } else {
        chip.textContent = k + ": " + v;
      }
      chips.appendChild(chip);
    });
    Object.keys(data.provenance.unresolved_counts).sort().forEach(function (k) {
      chips.appendChild(el("span", "chip", "unresolved." + k + ": " + data.provenance.unresolved_counts[k]));
    });
    countBlock.appendChild(chips);
    countBlock.appendChild(el("h3", null, "Repo assets recorded in frozen index (listed as data only)"));
    var aul = el("ul");
    data.repo_assets.forEach(function (a) {
      aul.appendChild(el("li", null, a.path + " | " + a.format + " | " + a.bytes + " bytes | sha256 " + a.sha256));
    });
    countBlock.appendChild(aul);
    grid.appendChild(countBlock);

    host.appendChild(grid);
  }

  function renderRow(item, query) {
    var li = el("li");
    var btn = el("button", "row");
    btn.type = "button";
    btn.setAttribute("data-axis", item.axis);
    btn.setAttribute("data-id", item.id);
    if (item.path) { btn.setAttribute("data-path", item.path); }
    if (query && isExact(item, query)) {
      btn.appendChild(el("span", "badge", "exact"));
    }
    var idSpan = el("span", "id", item.id);
    btn.appendChild(idSpan);
    btn.appendChild(el("div", "meta", item.meta));
    btn.addEventListener("click", function () { showDetail(item); });
    li.appendChild(btn);
    return li;
  }

  function renderGroup(container, key, label, items, query) {
    var section = el("section", "group");
    section.setAttribute("data-group", key);
    section.setAttribute("data-count", String(items.length));
    section.setAttribute("data-shown", String(Math.min(items.length, CAP)));
    var h = el("h3", null, label + " (" + items.length + " match" + (items.length === 1 ? "" : "es") + ")");
    section.appendChild(h);
    if (!items.length) {
      section.appendChild(el("p", "group-empty", "no matches in this group"));
    } else {
      var ul = el("ul", "row-list");
      items.slice(0, CAP).forEach(function (item) { ul.appendChild(renderRow(item, query)); });
      section.appendChild(ul);
      if (items.length > CAP) {
        section.appendChild(el("p", "truncated", "showing first " + CAP + " of " + items.length + " matches (deterministic order); refine the query to narrow"));
      }
    }
    container.appendChild(section);
  }

  function renderResults(indices, query, filter) {
    var container = document.getElementById("results");
    if (!container) { return; }
    while (container.firstChild) { container.removeChild(container.firstChild); }

    var any = false;
    GROUPS.forEach(function (g) {
      if (filter !== "all" && filter !== g.key) { return; }
      var items = searchGroup(indices[g.key], query);
      renderGroup(container, g.key, g.label, items, query);
      if (items.length) { any = true; }
    });

    if (!any) {
      container.appendChild(el("p", "group-empty", "No matches for this query and filter."));
    }
  }

  function showDetail(item) {
    var host = document.getElementById("detail");
    if (!host) { return; }
    while (host.firstChild) { host.removeChild(host.firstChild); }
    host.appendChild(el("h3", null, item.id));
    host.appendChild(el("p", "hint", "axis: " + item.axis + " — record exactly as stored in the frozen input:"));
    var pre = el("pre", null, JSON.stringify(item.record, null, 2));
    host.appendChild(pre);
  }

  /* ---------- boot ---------- */

  function boot() {
    var data = window.ZSB_DATA;
    if (!data) {
      var r = document.getElementById("results");
      if (r) { r.appendChild(el("p", "group-empty", "data.js failed to load (window.ZSB_DATA missing).")); }
      return;
    }
    renderProvenance(data);
    var indices = buildIndices(data);

    var input = document.getElementById("q");
    var tabs = document.getElementById("tabs");
    var clear = document.getElementById("clear");
    var filter = "all";

    function refresh() {
      renderResults(indices, input.value, filter);
    }

    if (input) {
      input.addEventListener("input", refresh);
    }
    if (clear) {
      clear.addEventListener("click", function () {
        if (input) { input.value = ""; }
        refresh();
        if (input) { input.focus(); }
      });
    }
    if (tabs) {
      var buttons = tabs.querySelectorAll("button[data-filter]");
      Array.prototype.forEach.call(buttons, function (b) {
        b.addEventListener("click", function () {
          Array.prototype.forEach.call(buttons, function (x) { x.classList.remove("active"); });
          b.classList.add("active");
          filter = b.getAttribute("data-filter") || "all";
          refresh();
        });
      });
    }

    refresh();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})();
