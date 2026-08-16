#!/usr/bin/env node
/* ZSB-I06 browser file-mode proof (issue #557 minimum proof 5).
 *
 * Opens the GENERATED index.html through a file:// URL in a real headless Chromium
 * (playwright-core resolved from the local npx cache; browsers from the local
 * ms-playwright cache; fallback executable /usr/bin/google-chrome; nothing is
 * downloaded) and demonstrates, through the page's real UI:
 *   - browse render with the frozen totals per group,
 *   - search by exact path (exact badge),
 *   - search by Function ID (exact badge),
 *   - search by heading text and by anchor (heading/anchor axis),
 *   - search by reference token (exact badge),
 *   - search over unresolved preserved facts (f02 records, ZSB-B33 subset,
 *     missing-link record),
 *   - group filter tab behaviour,
 *   - detail view rendering,
 *   - zero console errors / zero page errors,
 *   - zero non-file:// requests and only relative src/href attributes.
 *
 * Usage: node browser_file_proof.js /absolute/path/to/generated/site
 * Exit 0 = all checks pass; 1 = any failure (details printed).
 */

"use strict";

const fs = require("fs");
const path = require("path");
const { pathToFileURL } = require("url");

/* ---------- resolve playwright-core without any network access ---------- */

function resolvePlaywrightCore() {
  const candidates = [];
  if (process.env.PLAYWRIGHT_CORE) {
    candidates.push(process.env.PLAYWRIGHT_CORE);
  }
  const npxRoot = path.join(process.env.HOME || "/root", ".npm", "_npx");
  let cached = [];
  try {
    cached = fs.readdirSync(npxRoot)
      .map((d) => path.join(npxRoot, d, "node_modules", "playwright-core"))
      .filter((p) => fs.existsSync(path.join(p, "package.json")));
  } catch (e) { /* no npx cache */ }
  const withVersion = cached
    .map((p) => {
      let v = null;
      try { v = JSON.parse(fs.readFileSync(path.join(p, "package.json"), "utf8")).version; } catch (e) { /* ignore */ }
      return { p, v };
    })
    .filter((x) => x.v);
  withVersion.sort((a, b) => (a.v === "1.62.1" ? -1 : b.v === "1.62.1" ? 1 : a.p < b.p ? -1 : 1));
  withVersion.forEach((x) => candidates.push(x.p));
  for (const c of candidates) {
    try { return { mod: require(c), from: c }; } catch (e) { /* try next */ }
  }
  try { return { mod: require("playwright-core"), from: "require path" }; } catch (e) { /* fallthrough */ }
  return null;
}

/* ---------- expectations pinned to the frozen inputs ---------- */

const EXPECTED = {
  paths: 182,
  functions: 541,
  headings: 2409,
  reference_tokens: 113,
  unresolved: 172, // 171 f02 records + 1 missing link
};

const TESTS = [
  {
    name: "exact path search",
    query: "docs/README.md",
    group: "paths",
    expectRow: 'button.row[data-id="docs/README.md"]',
    expectExactBadge: true,
  },
  {
    name: "Function ID search",
    query: "C00-F01",
    group: "functions",
    expectRow: 'button.row[data-id="C00-F01"]',
    expectExactBadge: true,
  },
  {
    name: "heading text search",
    query: "文档分层",
    group: "headings",
    expectRowExists: (page) => page.locator(
      'section[data-group="headings"] button.row[data-path="docs/README.md"][data-id$="#L16:文档分层"]'
    ),
  },
  {
    name: "heading anchor search",
    query: "文档入口",
    group: "headings",
    expectRowExists: (page) => page.locator(
      'section[data-group="headings"] button.row[data-path="docs/README.md"][data-id*=":xui-文档入口"]'
    ),
  },
  {
    name: "reference token search",
    query: "wcyws/xui:issue:104",
    group: "reference_tokens",
    expectRow: 'button.row[data-id="wcyws/xui:issue:104"]',
    expectExactBadge: true,
  },
  {
    name: "unresolved f02 records search (reason)",
    query: "no_function_id_key",
    group: "unresolved",
    expectCount: 171,
    expectRow: 'button.row[data-id="f02_unresolved_records[0]"]',
  },
  {
    name: "unresolved ZSB-B33 subset search (artifact)",
    query: "ZSB-B33",
    group: "unresolved",
    expectCount: 94,
  },
  {
    name: "unresolved missing-link record search (raw target)",
    query: "../../core/REVIEW_2026-08-11_PM02_C01_F61_SQLITE_RESTRICT.md",
    group: "unresolved",
    expectCount: 1,
    expectRow: 'button.row[data-id="missing_links[0]"]',
  },
];

/* ---------- helpers ---------- */

let failures = 0;
function report(ok, label, detail) {
  console.log(`[${ok ? "PASS" : "FAIL"}] ${label}${ok || !detail ? "" : " - " + detail}`);
  if (!ok) { failures += 1; }
}

async function search(page, query) {
  await page.fill("#q", query);
  await page.dispatchEvent("#q", "input");
  await page.waitForFunction(() => document.querySelectorAll("#results section.group").length > 0);
}

async function main() {
  const siteDir = process.argv[2];
  if (!siteDir || !fs.existsSync(path.join(siteDir, "index.html"))) {
    console.error("usage: node browser_file_proof.js /absolute/path/to/generated/site");
    process.exit(1);
  }
  const url = pathToFileURL(path.resolve(siteDir, "index.html")).href;

  const resolved = resolvePlaywrightCore();
  if (!resolved) {
    console.error("FAIL could not resolve playwright-core locally (no network access allowed)");
    process.exit(1);
  }
  console.log(`[info] playwright-core from ${resolved.from}`);

  const { chromium } = resolved.mod;
  let browser;
  try {
    browser = await chromium.launch({ headless: true, args: ["--no-sandbox", "--disable-dev-shm-usage"] });
    console.log("[info] launched cached chromium");
  } catch (e) {
    browser = await chromium.launch({
      headless: true,
      executablePath: "/usr/bin/google-chrome",
      args: ["--no-sandbox", "--disable-dev-shm-usage"],
    });
    console.log("[info] launched /usr/bin/google-chrome fallback");
  }

  const page = await browser.newPage();
  const consoleErrors = [];
  const pageErrors = [];
  const nonFileRequests = [];
  page.on("console", (msg) => { if (msg.type() === "error") { consoleErrors.push(msg.text()); } });
  page.on("pageerror", (err) => { pageErrors.push(String(err)); });
  page.on("request", (req) => { if (!req.url().startsWith("file:")) { nonFileRequests.push(req.url()); } });

  try {
    await page.goto(url, { waitUntil: "load" });
    await page.waitForFunction(() => document.querySelectorAll("#results section.group").length >= 5, null, { timeout: 30000 });

    report(true, "file:// page load with all five result groups rendered",
      `url=${url}`);

    /* data presence and frozen totals via the page's own embedded data */
    const totals = await page.evaluate(() => ({
      hasData: !!window.ZSB_DATA,
      paths: window.ZSB_DATA ? window.ZSB_DATA.paths.length : -1,
      functions: window.ZSB_DATA ? window.ZSB_DATA.functions.length : -1,
      headings: window.ZSB_DATA ? window.ZSB_DATA.headings.length : -1,
      reference_tokens: window.ZSB_DATA ? window.ZSB_DATA.reference_tokens.length : -1,
      unresolved: window.ZSB_DATA ? window.ZSB_DATA.unresolved.length : -1,
    }));
    report(totals.hasData, "window.ZSB_DATA loaded from local data.js",
      JSON.stringify(totals));
    for (const key of Object.keys(EXPECTED)) {
      report(totals[key] === EXPECTED[key],
        `embedded data total ${key} == ${EXPECTED[key]} (frozen summary)`,
        `got ${totals[key]}`);
    }

    /* browse mode: initial empty-query render shows the frozen totals per group */
    for (const [group, total] of Object.entries(EXPECTED)) {
      const count = await page.getAttribute(`#results section.group[data-group="${group}"]`, "data-count");
      report(count === String(total),
        `browse mode group ${group} shows ${total} matches`,
        `data-count=${count}`);
    }

    /* provenance panel rendered with frozen digests */
    const provText = await page.evaluate(() => document.getElementById("provenance-body").textContent);
    for (const digest of [
      "f154bf0dfe872c2a35f95383398bdca7ff131f2df65dea1e4761e99141987635",
      "b003e8b88737c603d23c32f2ae693491df89adf7d6fb4972722f8d4975330204",
      "83614b54f62b871d76d999ac3bd217068b32c2d180a5f5cd34fa5a81801a73e3",
      "64499dfa7abd49c73d9ecd6303c161071d4614cb",
    ]) {
      report(provText.includes(digest), `provenance panel shows frozen value ${digest.slice(0, 12)}...`);
    }

    /* search axes through the real UI */
    for (const t of TESTS) {
      await search(page, t.query);
      const groupSel = `#results section.group[data-group="${t.group}"]`;
      const groupCount = await page.getAttribute(groupSel, "data-count");
      if (t.expectCount !== undefined) {
        report(groupCount === String(t.expectCount),
          `${t.name}: match count == ${t.expectCount}`, `data-count=${groupCount}`);
      } else {
        report(parseInt(groupCount, 10) > 0, `${t.name}: non-empty results`, `data-count=${groupCount}`);
      }
      let row = null;
      if (t.expectRow) {
        row = page.locator(`${groupSel} ${t.expectRow}`);
        const n = await row.count();
        report(n === 1, `${t.name}: expected result row present`, `rows=${n}`);
      } else if (t.expectRowExists) {
        row = t.expectRowExists(page);
        const n = await row.count();
        report(n === 1, `${t.name}: expected result row present`, `rows=${n}`);
      }
      if (row && t.expectExactBadge) {
        const badge = await row.locator("span.badge").count();
        const badgeText = badge ? await row.locator("span.badge").first().textContent() : "";
        report(badge === 1 && badgeText === "exact",
          `${t.name}: exact-match badge shown`, `badge=${badgeText || "none"}`);
      }
    }

    /* detail view: click the exact-path row, record JSON must render */
    await search(page, "docs/README.md");
    await page.click('section[data-group="paths"] button.row[data-id="docs/README.md"]');
    const detail = await page.evaluate(() => document.getElementById("detail").textContent);
    report(detail.includes('"headings"') && detail.includes("docs/README.md"),
      "detail view renders the full frozen record for the selected path");
    /* detail view for an unresolved record */
    await search(page, "no_function_id_key");
    await page.click('section[data-group="unresolved"] button.row[data-id="f02_unresolved_records[0]"]');
    const detail2 = await page.evaluate(() => document.getElementById("detail").textContent);
    report(detail2.includes("ZSB-B08") && detail2.includes("no_function_id_key"),
      "detail view renders the full frozen unresolved record");

    /* group filter tab */
    await page.click('#tabs button[data-filter="functions"]');
    await search(page, "C00-F0");
    const groupsAfter = await page.evaluate(() =>
      Array.from(document.querySelectorAll("#results section.group")).map((s) => s.getAttribute("data-group")));
    const fCount = await page.getAttribute('#results section.group[data-group="functions"]', "data-count");
    report(groupsAfter.length === 1 && groupsAfter[0] === "functions" && parseInt(fCount, 10) >= 5,
      "group filter tab restricts results to the selected axis",
      `groups=${groupsAfter.join(",")} functions=${fCount}`);
    await page.click('#tabs button[data-filter="all"]');

    /* offline audit: relative assets only, file:// requests only */
    const assetAudit = await page.evaluate(() => {
      const bad = [];
      document.querySelectorAll("[src],[href]").forEach((n) => {
        const v = n.getAttribute("src") || n.getAttribute("href");
        if (v && (/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(v) || v.startsWith("//") || v.startsWith("/"))) {
          bad.push(v);
        }
      });
      const resources = performance.getEntriesByType("resource").map((r) => r.name)
        .filter((n) => !n.startsWith("file:"));
      return { badAttrs: bad, nonFileResources: resources };
    });
    report(assetAudit.badAttrs.length === 0 && assetAudit.nonFileResources.length === 0,
      "DOM audit: only relative asset references and file:// resources",
      JSON.stringify(assetAudit));
    report(nonFileRequests.length === 0,
      "network audit: zero non-file:// requests issued by the page",
      nonFileRequests.slice(0, 3).join(" "));

    /* console + page errors */
    report(consoleErrors.length === 0, "zero console errors",
      consoleErrors.slice(0, 3).join(" | "));
    report(pageErrors.length === 0, "zero uncaught page errors",
      pageErrors.slice(0, 3).join(" | "));
  } catch (e) {
    report(false, "proof run crashed", String(e));
  } finally {
    await browser.close();
  }

  console.log("");
  console.log(`[browser-file-proof] ${failures === 0 ? "ALL CHECKS PASS" : failures + " CHECK(S) FAILED"}`);
  process.exit(failures === 0 ? 0 : 1);
}

main().catch((e) => { console.error("FAIL", e); process.exit(1); });
