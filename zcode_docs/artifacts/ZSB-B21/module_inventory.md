# ZSB-B21 — TypeScript/JavaScript module inventory

- Task ID: `ZSB-B21`
- Kind: typescript-javascript-module-inventory
- Source base (read-only): `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Input scope: tracked web/** files with extensions .ts/.tsx/.js/.jsx (git ls-tree at source_base)
- Parser: lightweight-tokenizer-mask (node dependency-free); scope: comment/string/template/regex masking for processability assertion only

## Counts

| total | ts | tsx | js | jsx | parsed | failed |
|-------|----|----|----|----|--------|--------|
| 26 | 12 | 14 | 0 | 0 | 26 | 0 |

## Modules (26)

| path | kind | bytes | sha256 | parser_status |
|------|------|-------|--------|---------------|
| `web/src/App.tsx` | tsx | 1472 | `b6de5554e8112ecc6e71e704df00ecf640188c1e92d0a2a275fe8a17030f0f7a` | parsed |
| `web/src/AppShell.tsx` | tsx | 1776 | `dce41335b7c4ff2c0985b0235a0ab65a9e90aa0736be0f0c0d768283719d58af` | parsed |
| `web/src/api/ApiClient.ts` | ts | 2058 | `8fba3381549d0c9d08e7c61cec4d91079da889ffaf56272ff2e26827d2a2efe2` | parsed |
| `web/src/api/context.tsx` | tsx | 1175 | `dc7828bac8436e1cc5908616f0075053e0d6923812f55bda407b710cae0a8d8c` | parsed |
| `web/src/api/errors.ts` | ts | 1921 | `0c5a4ff7036683e412a80f8294962748e8102263ec9488fcbe28944878a3578e` | parsed |
| `web/src/api/index.ts` | ts | 651 | `59a2462f4de983af094f17f0554d74a97989ff9bab413cc0e1db986d1abe6f45` | parsed |
| `web/src/api/mockApiClient.ts` | ts | 8827 | `cc74e76e4dd552101127f7a882231e8c970db870338111a2a46349f3193b7c96` | parsed |
| `web/src/api/mockData.ts` | ts | 7677 | `60ba2ea56af3adfa13683c1644d11ec00c65bd287d6232aa4f8c869110998c91` | parsed |
| `web/src/api/types.ts` | ts | 4224 | `d475a0e747f5c6e3f199d7550158e2687f87ac559209bc0bf0e874f33e5ee830` | parsed |
| `web/src/components/Common.tsx` | tsx | 1089 | `6d55c6f46e8032aa549ac3e06b49cc2c1269aa5a45b5b4504a04e8bfb503b7e1` | parsed |
| `web/src/components/Errors.tsx` | tsx | 2276 | `2b1df91cbcd6a944e1f7ae4ea5c7f30b712b4b805758fadd2f47e247c3823db8` | parsed |
| `web/src/components/Logs.tsx` | tsx | 1156 | `587c3475dc7c8f7be132da8ab38a4490b1af684322d85a24354205269c0611c4` | parsed |
| `web/src/components/TaskCard.tsx` | tsx | 2081 | `7c80a8715c9677e3275c9f9cb22b2e61c07842615953edb1ab2bf4fca9c2ed71` | parsed |
| `web/src/components/TaskPhases.tsx` | tsx | 1709 | `7602e5b1041998bbc0aa1d4e4b1444d623b2b7bada445396d4c0fe40552c6d02` | parsed |
| `web/src/components/index.ts` | ts | 437 | `7a1f2421ab47d1915bab1c941728bd36595cc8fae65ac6f75dd6a50987490297` | parsed |
| `web/src/hooks/useApiData.ts` | ts | 1315 | `61a6c81dd13d1178b75f070b8e97dd9789714ab4a68130c3c1035ab23fc2c742` | parsed |
| `web/src/hooks/useAsync.ts` | ts | 2112 | `8736c64aec0000fca165e5b916a989fdd1e26f4ed2e7d85294be99672c4ee86f` | parsed |
| `web/src/hooks/useWatchTask.ts` | ts | 1463 | `4c9f131c14d12ed4c9f04e3bd03a9afc63884b2ee8a7bb8dc2bb65fb94934ac4` | parsed |
| `web/src/main.tsx` | tsx | 342 | `740033ebc1d9ef2ff958a2c0cfdb314b824020526e243c8e8b021e344c907c7d` | parsed |
| `web/src/pages/DashboardPage.tsx` | tsx | 2616 | `772df62831e0ee71cac4d4ea8ba819d4bc0f580bd307a352378efffe3c948199` | parsed |
| `web/src/pages/NodesPage.tsx` | tsx | 2268 | `032e3c1b2ca269019852386524b634c59269129f117a61e76ccd6d14ae8ae3ab` | parsed |
| `web/src/pages/NotFoundPage.tsx` | tsx | 392 | `5cbd66dabba228dc9895c9345810b5971f90587d7f49da9371c61d10a50ad042` | parsed |
| `web/src/pages/PlaceholderPage.tsx` | tsx | 742 | `827923128241356e2e77f8721f42baf67003dcad0d94a79405cde810e5aecf9a` | parsed |
| `web/src/pages/XrayPage.tsx` | tsx | 5558 | `e6e0283791c41a511c1912b71d7c1960498714d3b8ed73e8ecea3c40e4605bad` | parsed |
| `web/src/pages/index.ts` | ts | 292 | `3880e045f742e7807393a4da30d2b090f709e04fc2d97ddb452f3681ddfc61bb` | parsed |
| `web/vite.config.ts` | ts | 161 | `4d36db3522a7b2dd10e0936e1004373c7ee65f10f7cd7920cd76410459c15a45` | parsed |

## Parse failures

_(none — all 26 modules parsed.)_
