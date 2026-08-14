/* ZSB-F04 explorer.js — hand-written query/render logic for the offline
 * code-symbol explorer. No framework, no build step, no network: every query
 * is a factual lookup over window.ZSB_F04_DATA (generated verbatim from the
 * accepted ZSB-C01 / ZSB-C02 / ZSB-C03 artifacts). Nothing is inferred.
 *
 * The file is a classic script (works over file://) and also exports its pure
 * query/render functions via CommonJS so the same functions can be exercised
 * headlessly in node (see zcode_docs/tools/ZSB-F04/verify.mjs).
 */
(function (global) {
  'use strict';

  function norm(value) {
    return String(value === null || value === undefined ? '' : value).toLowerCase();
  }

  function contains(haystack, needle) {
    return norm(haystack).indexOf(norm(needle)) !== -1;
  }

  function escapeHtml(value) {
    return String(value === null || value === undefined ? '' : value)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function shortPkg(packagePath) {
    var parts = String(packagePath).split('/');
    return parts[parts.length - 1] || packagePath;
  }

  /* ------------------------------------------------------------------ *
   * Class 1 — Go declaration/reference facts (input ZSB-C01)            *
   * ------------------------------------------------------------------ */

  function goOrder(a, b) {
    return (
      (a.package_path + '\0' + (a.receiver || '') + '\0' + a.name + '\0' + a.kind)
        < (b.package_path + '\0' + (b.receiver || '') + '\0' + b.name + '\0' + b.kind)
        ? -1 : 1
    );
  }

  function goSearch(data, query, kind) {
    var q = String(query || '').trim();
    var out = [];
    var symbols = data.goSymbols;
    for (var i = 0; i < symbols.length; i++) {
      var s = symbols[i];
      if (kind && kind !== 'all' && s.kind !== kind) continue;
      if (q) {
        var hay = s.package_path + ' ' +
          (s.receiver ? s.receiver + '.' : '') + s.name + ' ' +
          s.declaration_file;
        if (!contains(hay, q)) continue;
      }
      out.push(s);
    }
    out.sort(goOrder);
    return out;
  }

  function goLookup(data, packagePath, receiver, name, kind) {
    var symbols = data.goSymbols;
    var recv = receiver || '';
    for (var i = 0; i < symbols.length; i++) {
      var s = symbols[i];
      if (
        s.package_path === packagePath &&
        (s.receiver || '') === recv &&
        s.name === name &&
        s.kind === kind
      ) {
        return s;
      }
    }
    return null;
  }

  function goReferenceCount(symbol) {
    return symbol ? symbol.reference_count : 0;
  }

  function renderGoTable(rows) {
    var html = '<table class="facts"><thead><tr>' +
      '<th>Symbol</th><th>Kind</th><th>Declared at</th><th>Refs</th></tr></thead><tbody>';
    for (var i = 0; i < rows.length; i++) {
      var s = rows[i];
      var label = (s.receiver ? escapeHtml(s.receiver) + '.' : '') +
        escapeHtml(s.name);
      html += '<tr class="go-symbol"><td>' + label + '</td>' +
        '<td>' + escapeHtml(s.kind) + '</td>' +
        '<td class="path">' + escapeHtml(s.declaration_file) + ':' +
        escapeHtml(s.declaration_line) + '</td>' +
        '<td class="num">' + escapeHtml(s.reference_count) + '</td></tr>';
      html += '<tr class="go-sites"><td colspan="4"><details><summary>' +
        escapeHtml(s.reference_count) + ' reference site' +
        (s.reference_count === 1 ? '' : 's') + '</summary><div class="sites">';
      for (var j = 0; j < s.reference_sites.length; j++) {
        var site = s.reference_sites[j];
        html += '<div class="site">' + escapeHtml(site.file) + ':' +
          escapeHtml(site.line) + ':' +
          escapeHtml(site.column) + ' <span class="how">' +
          escapeHtml(site.how) + '</span></div>';
      }
      html += '</div></details></td></tr>';
    }
    html += '</tbody></table>';
    return html;
  }

  /* ------------------------------------------------------------------ *
   * Class 2 — TypeScript export/consumer facts (input ZSB-C03)          *
   * ------------------------------------------------------------------ */

  function tsOrder(a, b) {
    return (a.module + '\0' + a.name + '\0' + a.kind) <
           (b.module + '\0' + b.name + '\0' + b.kind) ? -1 : 1;
  }

  function tsSearch(data, query, kind) {
    var q = String(query || '').trim();
    var out = [];
    var exports = data.tsExports;
    for (var i = 0; i < exports.length; i++) {
      var e = exports[i];
      if (kind && kind !== 'all' && e.kind !== kind) continue;
      if (q) {
        var hay = e.module + ' ' + e.name + ' ' + e.kind + ' ' +
          e.canonical_module + ' ' + e.canonical_name;
        if (!contains(hay, q)) continue;
      }
      out.push(e);
    }
    out.sort(tsOrder);
    return out;
  }

  function tsLookup(data, module, name, kind) {
    var exports = data.tsExports;
    for (var i = 0; i < exports.length; i++) {
      var e = exports[i];
      if (e.module === module && e.name === name && e.kind === kind) return e;
    }
    return null;
  }

  function tsConsumerCount(exportRecord) {
    return exportRecord ? exportRecord.consumers.length : 0;
  }

  function renderTsTable(rows) {
    var html = '<table class="facts"><thead><tr>' +
      '<th>Export</th><th>Kind</th><th>Module</th><th>Line</th><th>Consumers</th></tr></thead><tbody>';
    for (var i = 0; i < rows.length; i++) {
      var e = rows[i];
      html += '<tr class="ts-export"><td>' + escapeHtml(e.name) + '</td>' +
        '<td>' + escapeHtml(e.kind) + '</td>' +
        '<td class="path">' + escapeHtml(e.module) + '</td>' +
        '<td class="num">' + escapeHtml(e.line) + '</td>' +
        '<td class="num">' + escapeHtml(e.consumers.length) + '</td></tr>';
      html += '<tr class="ts-consumers"><td colspan="5"><details><summary>' +
        escapeHtml(e.consumers.length) + ' consumer' +
        (e.consumers.length === 1 ? '' : 's') +
        ' (canonical ' + escapeHtml(e.canonical_key) + ')</summary><div class="sites">';
      for (var j = 0; j < e.consumers.length; j++) {
        var c = e.consumers[j];
        html += '<div class="site">' + escapeHtml(c.module) + ':' +
          escapeHtml(c.line) + ':' + escapeHtml(c.column) + ' as ' +
          escapeHtml(c.name) + ' <span class="how">' + escapeHtml(c.usage) +
          (c.type_only ? ' (type_only)' : '') + '</span></div>';
      }
      html += '</div></details></td></tr>';
    }
    html += '</tbody></table>';
    return html;
  }

  /* ------------------------------------------------------------------ *
   * Class 3 — interface satisfaction facts (input ZSB-C02)              *
   * ------------------------------------------------------------------ */

  function ifaceOrder(a, b) {
    return (
      a.interface.package + '\0' + a.interface.name + '\0' +
      a.type.package + '\0' + a.type.name
    ) < (
      b.interface.package + '\0' + b.interface.name + '\0' +
      b.type.package + '\0' + b.type.name
    ) ? -1 : 1;
  }

  function ifaceSearch(data, query, form) {
    var q = String(query || '').trim();
    var out = [];
    var records = data.interfaceSatisfaction;
    for (var i = 0; i < records.length; i++) {
      var r = records[i];
      if (form && form !== 'all' && r.form !== form) continue;
      if (q) {
        var hay = r.interface.package + ' ' + r.interface.name + ' ' +
          r.interface.file + ' ' + r.type.package + ' ' + r.type.name + ' ' +
          r.type.kind + ' ' + r.type.file;
        if (!contains(hay, q)) continue;
      }
      out.push(r);
    }
    out.sort(ifaceOrder);
    return out;
  }

  function ifaceLookup(data, packagePath, interfaceName) {
    var records = data.interfaceSatisfaction;
    var out = [];
    for (var i = 0; i < records.length; i++) {
      var r = records[i];
      if (r.interface.package === packagePath && r.interface.name === interfaceName) {
        out.push(r);
      }
    }
    out.sort(ifaceOrder);
    return out;
  }

  function ifacePairCount(records) {
    return records ? records.length : 0;
  }

  function renderIfaceTable(rows) {
    var html = '<table class="facts"><thead><tr>' +
      '<th>Interface</th><th>Type</th><th>Form</th><th>Declared at</th><th>Methods</th></tr></thead><tbody>';
    for (var i = 0; i < rows.length; i++) {
      var r = rows[i];
      html += '<tr class="iface-record">' +
        '<td>' + escapeHtml(r.interface.name) +
        ' <span class="pkg">' + escapeHtml(shortPkg(r.interface.package)) + '</span></td>' +
        '<td>' + escapeHtml(r.type.name) + ' <span class="pkg">' +
        escapeHtml(r.type.kind) + '</span></td>' +
        '<td>' + escapeHtml(r.form) + (r.test_only ? ' <span class="how">test_only</span>' : '') + '</td>' +
        '<td class="path">' + escapeHtml(r.type.file) + ':' + escapeHtml(r.type.line) + '</td>' +
        '<td class="num">' + escapeHtml(r.required.length) + '</td></tr>';
      html += '<tr class="iface-methods"><td colspan="5"><details><summary>' +
        escapeHtml(r.required.length) + ' required method' +
        (r.required.length === 1 ? '' : 's') + '</summary><div class="sites">';
      for (var j = 0; j < r.required.length; j++) {
        var m = r.required[j];
        html += '<div class="site"><span class="how">' + escapeHtml(m.name) +
          '</span> ' + escapeHtml(m.signature) + '</div>';
      }
      html += '</div></details></td></tr>';
    }
    html += '</tbody></table>';
    return html;
  }

  var api = {
    contains: contains,
    goSearch: goSearch,
    goLookup: goLookup,
    goReferenceCount: goReferenceCount,
    renderGoTable: renderGoTable,
    tsSearch: tsSearch,
    tsLookup: tsLookup,
    tsConsumerCount: tsConsumerCount,
    renderTsTable: renderTsTable,
    ifaceSearch: ifaceSearch,
    ifaceLookup: ifaceLookup,
    ifacePairCount: ifacePairCount,
    renderIfaceTable: renderIfaceTable
  };

  global.ZSB_F04_EXPLORER = api;
  if (typeof module !== 'undefined' && module.exports) {
    module.exports = api;
  }

  /* ------------------------------------------------------------------ *
   * Page wiring (browser only; skipped when loaded in node)             *
   * ------------------------------------------------------------------ */

  function initPage() {
    var data = global.ZSB_F04_DATA;
    if (!data) return;
    var root = document.getElementById('zsb-f04-root');
    if (!root) return;

    var tabs = {
      go: {
        label: 'Go declarations & references',
        kindField: 'kind',
        kindOptions: Object.keys(data.meta.counts.go_declarations_by_kind).sort(),
        search: function (q, k) { return goSearch(data, q, k); },
        render: renderGoTable,
        unit: 'declaration'
      },
      ts: {
        label: 'TS exports & consumers',
        kindField: 'kind',
        kindOptions: Object.keys(data.meta.counts.ts_exports_by_kind).sort(),
        search: function (q, k) { return tsSearch(data, q, k); },
        render: renderTsTable,
        unit: 'export'
      },
      iface: {
        label: 'Interface satisfaction',
        kindField: 'form',
        kindOptions: Object.keys(data.meta.counts.interface_satisfaction_forms).sort(),
        search: function (q, k) { return ifaceSearch(data, q, k); },
        render: renderIfaceTable,
        unit: 'record'
      }
    };

    var current = 'go';
    var limit = 300;

    var tabBar = document.getElementById('tabs');
    var queryInput = document.getElementById('query');
    var kindSelect = document.getElementById('kind-select');
    var countLine = document.getElementById('count-line');
    var results = document.getElementById('results');

    function fillKindOptions(tab) {
      var conf = tabs[tab];
      kindSelect.innerHTML = '';
      var all = document.createElement('option');
      all.value = 'all';
      all.textContent = 'all ' + conf.kindField + 's';
      kindSelect.appendChild(all);
      for (var i = 0; i < conf.kindOptions.length; i++) {
        var opt = document.createElement('option');
        opt.value = conf.kindOptions[i];
        opt.textContent = conf.kindOptions[i];
        kindSelect.appendChild(opt);
      }
      kindSelect.value = 'all';
    }

    function refresh() {
      var conf = tabs[current];
      var rows = conf.search(queryInput.value, kindSelect.value);
      var shown = rows.length < limit ? rows.length : limit;
      results.innerHTML = conf.render(rows.slice(0, shown));
      countLine.textContent = rows.length + ' ' + conf.unit +
        (rows.length === 1 ? '' : 's') + ' matched' +
        (shown < rows.length ? ' (showing first ' + shown + ')' : '') +
        ' of ' + conf.search('', 'all').length + ' total';
    }

    function selectTab(tab) {
      current = tab;
      var buttons = tabBar.querySelectorAll('button');
      for (var i = 0; i < buttons.length; i++) {
        buttons[i].className = buttons[i].getAttribute('data-tab') === tab
          ? 'tab active' : 'tab';
      }
      queryInput.value = '';
      fillKindOptions(tab);
      refresh();
    }

    tabBar.addEventListener('click', function (event) {
      var target = event.target;
      if (target && target.getAttribute && target.getAttribute('data-tab')) {
        selectTab(target.getAttribute('data-tab'));
      }
    });
    queryInput.addEventListener('input', refresh);
    kindSelect.addEventListener('change', refresh);
    document.getElementById('clear').addEventListener('click', function () {
      queryInput.value = '';
      kindSelect.value = 'all';
      refresh();
    });

    renderProvenance(data);
    selectTab('go');
  }

  function renderProvenance(data) {
    var footer = document.getElementById('provenance');
    if (!footer) return;
    var meta = data.meta;
    var html = '<details open><summary>Provenance (generated data manifest)</summary>' +
      '<dl class="prov">' +
      '<dt>Task</dt><dd>' + escapeHtml(meta.task_id) + '</dd>' +
      '<dt>Source base (inputs)</dt><dd><code>' + escapeHtml(meta.source_base_commit) + '</code></dd>' +
      '<dt>Mailbox base</dt><dd><code>' + escapeHtml(meta.mailbox_base_commit) + '</code></dd></dl>' +
      '<table class="facts prov-table"><thead><tr><th>Input artifact</th><th>Repo path</th><th>sha256</th></tr></thead><tbody>';
    for (var i = 0; i < meta.inputs.length; i++) {
      var input = meta.inputs[i];
      html += '<tr><td>' + escapeHtml(input.artifact) + '</td>' +
        '<td class="path">' + escapeHtml(input.path) + '</td>' +
        '<td class="hash">' + escapeHtml(input.sha256) + '</td></tr>';
    }
    html += '</tbody></table>';
    html += '<p class="counts">' +
      escapeHtml(meta.counts.go_declarations) + ' Go declarations / ' +
      escapeHtml(meta.counts.go_reference_sites) + ' reference sites; ' +
      escapeHtml(meta.counts.ts_exports) + ' TS exports / ' +
      escapeHtml(meta.counts.ts_consumer_sites) + ' consumer sites; ' +
      escapeHtml(meta.counts.interface_satisfaction_records) +
      ' interface satisfaction records.</p>';
    html += '<p class="note">' + escapeHtml(meta.notes[0]) + '</p>';
    html += '</details>';
    footer.innerHTML = html;
  }

  if (typeof document !== 'undefined' && document.getElementById) {
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', initPage);
    } else {
      initPage();
    }
  }
})(typeof window !== 'undefined' ? window : globalThis);
