# ZSB-E16 — CSS selector to literal class consumer cross-index

- Task ID: `ZSB-E16`
- Kind: css-selector-literal-class-consumer-crossindex
- Source base (read-only): `772d0bb93401e62d52b9eaa272c89b810f413de6`
- Input scope: git-tracked web/src files with extensions .css/.ts/.tsx at the source base (git ls-tree)
- Input files: 26 (1 css, 14 tsx, 11 ts)
- Input aggregate sha-256: `44984375e0421cfdd66d232d10db0333d85b2e86155f5c556d4caa53920cf941`
- Matching: exact class-name string equality between CSS class selector occurrences and literal className tokens

## Counts

| css selector rules | css class occurrences | unique css classes | className attributes | literal token instances | matched | unmatched | dynamic expressions | glued fragments | conditional branch sites |
|---|---|---|---|---|---|---|---|---|---|
| 96 | 97 | 73 | 89 | 90 | 81 | 9 | 7 | 6 | 2 |

## CSS classes with literal consumers (56)

| class | css definitions | literal consumer sites |
|---|---|---|
| `.app` | web/src/styles.css:55 (`.app`) | web/src/AppShell.tsx:29 (string_literal) |
| `.app__brand` | web/src/styles.css:73 (`.app__brand`) | web/src/AppShell.tsx:31 (string_literal) |
| `.app__main` | web/src/styles.css:107 (`.app__main`) | web/src/AppShell.tsx:50 (string_literal) |
| `.app__nav` | web/src/styles.css:80 (`.app__nav`) | web/src/AppShell.tsx:32 (string_literal) |
| `.app__nav-link--active` | web/src/styles.css:97 (`.app__nav-link--active`) | web/src/AppShell.tsx:39 (conditional_literal_branch, ternary_consequent) |
| `.app__sidebar` | web/src/styles.css:61 (`.app__sidebar`) | web/src/AppShell.tsx:30 (string_literal) |
| `.app__sidebar-footer` | web/src/styles.css:103 (`.app__sidebar-footer`) | web/src/AppShell.tsx:46 (string_literal) |
| `.config-table` | web/src/styles.css:219 (`.config-table`)<br>web/src/styles.css:229 (`.config-table th`)<br>web/src/styles.css:230 (`.config-table td`)<br>web/src/styles.css:236 (`.config-table th`)<br>web/src/styles.css:244 (`.config-table tr:last-child td`) | web/src/pages/XrayPage.tsx:88 (string_literal)<br>web/src/pages/XrayPage.tsx:113 (string_literal) |
| `.empty-state` | web/src/styles.css:487 (`.empty-state`) | web/src/components/Common.tsx:15 (string_literal) |
| `.error-block` | web/src/styles.css:426 (`.error-block`) | web/src/components/Errors.tsx:38 (string_literal) |
| `.error-block__cause` | web/src/styles.css:443 (`.error-block__cause`) | web/src/components/Errors.tsx:43 (string_literal) |
| `.error-block__detail` | web/src/styles.css:439 (`.error-block__detail`) | web/src/components/Errors.tsx:40 (string_literal) |
| `.error-block__ref` | web/src/styles.css:446 (`.error-block__ref`) | web/src/components/Errors.tsx:46 (string_literal) |
| `.error-block__title` | web/src/styles.css:435 (`.error-block__title`) | web/src/components/Errors.tsx:39 (string_literal) |
| `.error-block__underlying` | web/src/styles.css:451 (`.error-block__underlying pre`) | web/src/components/Errors.tsx:48 (string_literal) |
| `.error-list` | web/src/styles.css:458 (`.error-list ul`) | web/src/components/Errors.tsx:65 (string_literal) |
| `.kv` | web/src/styles.css:260 (`.kv`)<br>web/src/styles.css:266 (`.kv dt`) | web/src/pages/XrayPage.tsx:54 (string_literal) |
| `.link-button` | web/src/styles.css:248 (`.link-button`)<br>web/src/styles.css:254 (`.link-button:hover`) | web/src/pages/NodesPage.tsx:62 (string_literal)<br>web/src/pages/XrayPage.tsx:34 (string_literal) |
| `.log` | web/src/styles.css:395 (`.log`) | web/src/components/Logs.tsx:30 (template_static_token)<br>web/src/components/TaskCard.tsx:53 (template_static_token) |
| `.log__level` | web/src/styles.css:409 (`.log__level`)<br>web/src/styles.css:412 (`.log--info .log__level`)<br>web/src/styles.css:415 (`.log--warn .log__level`)<br>web/src/styles.css:421 (`.log--error .log__level`) | web/src/components/Logs.tsx:33 (string_literal)<br>web/src/components/TaskCard.tsx:56 (string_literal) |
| `.log__seq` | web/src/styles.css:402 (`.log__seq`) | web/src/components/Logs.tsx:31 (string_literal)<br>web/src/components/TaskCard.tsx:54 (string_literal) |
| `.log__time` | web/src/styles.css:406 (`.log__time`) | web/src/components/Logs.tsx:32 (string_literal)<br>web/src/components/TaskCard.tsx:55 (string_literal) |
| `.logs` | web/src/styles.css:383 (`.logs`) | web/src/components/Logs.tsx:28 (string_literal)<br>web/src/components/TaskCard.tsx:51 (string_literal) |
| `.mono` | web/src/styles.css:50 (`.mono`) | web/src/pages/NodesPage.tsx:52 (string_literal)<br>web/src/pages/XrayPage.tsx:58 (string_literal)<br>web/src/pages/XrayPage.tsx:100 (string_literal)<br>web/src/pages/XrayPage.tsx:124 (string_literal) |
| `.muted` | web/src/styles.css:46 (`.muted`) | web/src/components/Logs.tsx:25 (string_literal)<br>web/src/components/TaskPhases.tsx:46 (string_literal)<br>web/src/pages/PlaceholderPage.tsx:19 (string_literal)<br>web/src/pages/XrayPage.tsx:83 (string_literal)<br>web/src/pages/XrayPage.tsx:144 (string_literal) |
| `.node-table` | web/src/styles.css:218 (`.node-table`)<br>web/src/styles.css:227 (`.node-table th`)<br>web/src/styles.css:228 (`.node-table td`)<br>web/src/styles.css:235 (`.node-table th`)<br>web/src/styles.css:243 (`.node-table tr:last-child td`) | web/src/pages/NodesPage.tsx:32 (string_literal) |
| `.page` | web/src/styles.css:114 (`.page`) | web/src/pages/DashboardPage.tsx:25 (string_literal)<br>web/src/pages/NodesPage.tsx:21 (string_literal)<br>web/src/pages/NotFoundPage.tsx:10 (string_literal)<br>web/src/pages/PlaceholderPage.tsx:17 (string_literal)<br>web/src/pages/XrayPage.tsx:29 (string_literal) |
| `.page-header` | web/src/styles.css:119 (`.page-header`) | web/src/components/Common.tsx:28 (string_literal) |
| `.page-header__subtitle` | web/src/styles.css:129 (`.page-header__subtitle`) | web/src/components/Common.tsx:31 (string_literal) |
| `.page-header__title` | web/src/styles.css:125 (`.page-header__title`) | web/src/components/Common.tsx:30 (string_literal) |
| `.panel` | web/src/styles.css:135 (`.panel`) | web/src/pages/DashboardPage.tsx:46 (string_literal)<br>web/src/pages/XrayPage.tsx:47 (string_literal)<br>web/src/pages/XrayPage.tsx:76 (string_literal)<br>web/src/pages/XrayPage.tsx:139 (string_literal) |
| `.panel__head` | web/src/styles.css:144 (`.panel__head`)<br>web/src/styles.css:150 (`.panel__head h2`)<br>web/src/styles.css:154 (`.panel__head h3`) | web/src/pages/DashboardPage.tsx:47 (string_literal)<br>web/src/pages/XrayPage.tsx:48 (string_literal)<br>web/src/pages/XrayPage.tsx:77 (string_literal)<br>web/src/pages/XrayPage.tsx:140 (string_literal) |
| `.panel__link` | web/src/styles.css:158 (`.panel__link`) | web/src/pages/DashboardPage.tsx:49 (string_literal) |
| `.phase` | web/src/styles.css:282 (`.phase`) | web/src/components/TaskPhases.tsx:18 (template_static_token) |
| `.phase-list` | web/src/styles.css:274 (`.phase-list`) | web/src/components/TaskPhases.tsx:50 (string_literal) |
| `.phase__dot` | web/src/styles.css:288 (`.phase__dot`)<br>web/src/styles.css:296 (`.phase--succeeded .phase__dot`)<br>web/src/styles.css:300 (`.phase--running .phase__dot`)<br>web/src/styles.css:305 (`.phase--failed .phase__dot`)<br>web/src/styles.css:309 (`.phase--skipped .phase__dot`) | web/src/components/TaskPhases.tsx:19 (string_literal) |
| `.phase__head` | web/src/styles.css:312 (`.phase__head`) | web/src/components/TaskPhases.tsx:21 (string_literal) |
| `.phase__label` | web/src/styles.css:317 (`.phase__label`) | web/src/components/TaskPhases.tsx:22 (string_literal) |
| `.phase__message` | web/src/styles.css:333 (`.phase__message`) | web/src/components/TaskPhases.tsx:27 (string_literal) |
| `.phase__status` | web/src/styles.css:320 (`.phase__status`) | web/src/components/TaskPhases.tsx:23 (template_static_token) |
| `.phase__times` | web/src/styles.css:337 (`.phase__times`) | web/src/components/TaskPhases.tsx:29 (string_literal) |
| `.pill` | web/src/styles.css:196 (`.pill`) | web/src/AppShell.tsx:47 (string_literal)<br>web/src/components/Common.tsx:45 (template_static_token) |
| `.spinner` | web/src/styles.css:468 (`.spinner`) | web/src/components/Common.tsx:7 (string_literal) |
| `.spinner__dot` | web/src/styles.css:474 (`.spinner__dot`) | web/src/components/Common.tsx:8 (string_literal) |
| `.stat-card` | web/src/styles.css:168 (`.stat-card`) | web/src/pages/DashboardPage.tsx:13 (template_static_token) |
| `.stat-card__label` | web/src/styles.css:178 (`.stat-card__label`) | web/src/pages/DashboardPage.tsx:15 (string_literal) |
| `.stat-card__value` | web/src/styles.css:174 (`.stat-card__value`)<br>web/src/styles.css:185 (`.stat-card--good .stat-card__value`)<br>web/src/styles.css:188 (`.stat-card--warn .stat-card__value`)<br>web/src/styles.css:191 (`.stat-card--bad .stat-card__value`) | web/src/pages/DashboardPage.tsx:14 (string_literal) |
| `.stat-grid` | web/src/styles.css:163 (`.stat-grid`) | web/src/pages/DashboardPage.tsx:36 (string_literal) |
| `.task-card` | web/src/styles.css:348 (`.task-card`) | web/src/components/TaskCard.tsx:34 (string_literal) |
| `.task-card__head` | web/src/styles.css:357 (`.task-card__head`) | web/src/components/TaskCard.tsx:35 (string_literal) |
| `.task-card__kind` | web/src/styles.css:363 (`.task-card__kind`) | web/src/components/TaskCard.tsx:37 (string_literal) |
| `.task-card__logs` | web/src/styles.css:377 (`.task-card__logs summary`) | web/src/components/TaskCard.tsx:49 (string_literal) |
| `.task-card__meta` | web/src/styles.css:370 (`.task-card__meta`) | web/src/components/TaskCard.tsx:42 (string_literal) |
| `.task-card__target` | web/src/styles.css:366 (`.task-card__target`) | web/src/components/TaskCard.tsx:38 (string_literal) |
| `.task-grid` | web/src/styles.css:343 (`.task-grid`) | web/src/pages/DashboardPage.tsx:54 (string_literal) |
| `.task-phases` | web/src/styles.css:271 (`.task-phases`) | web/src/components/TaskPhases.tsx:49 (string_literal) |

## CSS classes without literal consumers (17) — separate factual list; no unused/dead labeling

| class | css definitions |
|---|---|
| `.app__nav-link` | web/src/styles.css:87 (`.app__nav-link`)<br>web/src/styles.css:92 (`.app__nav-link:hover`) |
| `.log--error` | web/src/styles.css:418 (`.log--error`)<br>web/src/styles.css:421 (`.log--error .log__level`) |
| `.log--info` | web/src/styles.css:412 (`.log--info .log__level`) |
| `.log--warn` | web/src/styles.css:415 (`.log--warn .log__level`) |
| `.phase--failed` | web/src/styles.css:305 (`.phase--failed .phase__dot`) |
| `.phase--running` | web/src/styles.css:300 (`.phase--running .phase__dot`) |
| `.phase--skipped` | web/src/styles.css:309 (`.phase--skipped .phase__dot`) |
| `.phase--succeeded` | web/src/styles.css:296 (`.phase--succeeded .phase__dot`) |
| `.phase__status--failed` | web/src/styles.css:324 (`.phase__status--failed`) |
| `.phase__status--running` | web/src/styles.css:327 (`.phase__status--running`) |
| `.phase__status--succeeded` | web/src/styles.css:330 (`.phase__status--succeeded`) |
| `.pill--bad` | web/src/styles.css:212 (`.pill--bad`) |
| `.pill--good` | web/src/styles.css:204 (`.pill--good`) |
| `.pill--warn` | web/src/styles.css:208 (`.pill--warn`) |
| `.stat-card--bad` | web/src/styles.css:191 (`.stat-card--bad .stat-card__value`) |
| `.stat-card--good` | web/src/styles.css:185 (`.stat-card--good .stat-card__value`) |
| `.stat-card--warn` | web/src/styles.css:188 (`.stat-card--warn .stat-card__value`) |

## Unmatched literal tokens (8 names / 9 instances) — separate factual list; no erroneous labeling

| token | sites |
|---|---|
| `error-block__message` | web/src/components/Errors.tsx:45 (string_literal) |
| `error-block__phase` | web/src/components/Errors.tsx:41 (string_literal) |
| `error-block__sep` | web/src/components/Errors.tsx:42 (string_literal) |
| `error-list__title` | web/src/components/Errors.tsx:66 (string_literal) |
| `log__message` | web/src/components/Logs.tsx:34 (string_literal)<br>web/src/components/TaskCard.tsx:57 (string_literal) |
| `page-header__actions` | web/src/components/Common.tsx:33 (string_literal) |
| `phase__body` | web/src/components/TaskPhases.tsx:20 (string_literal) |
| `pill--neutral` | web/src/AppShell.tsx:47 (string_literal) |

## Dynamic expressions (7) — separate factual list

| file:line:col | form | expression |
|---|---|---|
| web/src/AppShell.tsx:39:35 | template_interpolation | `isActive ? ' app__nav-link--active' : ''` |
| web/src/components/Common.tsx:45:41 | template_interpolation | `tone` |
| web/src/components/Logs.tsx:30:47 | template_interpolation | `LEVEL_CLASS[entry.level]` |
| web/src/components/TaskCard.tsx:53:58 | template_interpolation | `entry.level` |
| web/src/components/TaskPhases.tsx:18:36 | template_interpolation | `phase.status` |
| web/src/components/TaskPhases.tsx:23:60 | template_interpolation | `phase.status` |
| web/src/pages/DashboardPage.tsx:13:45 | template_interpolation | `tone` |

## Template glued fragments (6) — static chunks adjacent to interpolations; never matched

| file:line:col | fragment | adjacency |
|---|---|---|
| web/src/AppShell.tsx:39:20 | `app__nav-link` | prefix_of_interpolation |
| web/src/components/Common.tsx:45:33 | `pill--` | prefix_of_interpolation |
| web/src/components/TaskCard.tsx:53:51 | `log--` | prefix_of_interpolation |
| web/src/components/TaskPhases.tsx:18:27 | `phase--` | prefix_of_interpolation |
| web/src/components/TaskPhases.tsx:23:43 | `phase__status--` | prefix_of_interpolation |
| web/src/pages/DashboardPage.tsx:13:32 | `stat-card--` | prefix_of_interpolation |

## Conditional literal branch sites (2)

| file:line:col | branch | literal | tokens |
|---|---|---|---|
| web/src/AppShell.tsx:39:46 | ternary_consequent | ` app__nav-link--active` | 1 |
| web/src/AppShell.tsx:39:73 | ternary_alternate | `` | 0 |

## className attributes by value form

| form | count |
|---|---|
| arrow_function | 1 |
| string_literal | 82 |
| template_literal | 6 |
