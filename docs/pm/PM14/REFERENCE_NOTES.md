# PM14 Reference 采用依据

## #2246 完整 Draft YAML 读取与原 Import

实际产品基线`26f1aa8b0eb8ad399a123936170bd86a2310c1ad`、首assigned seed `020072c8fb12e514fc1ca68366995baf0be95d98`为原首接口/首集成读取来源；下表及历史结果按固定版本复用。当前d5fc/5f3→PM6672/e7ef同23blob，唯一PM14-2246已按4094新result真实换绑01a1ba1e、直属稳定SUP01a1ba15，creator三区间未变，当前权限见[Task](workers/draft-yaml-import.md#当前本任区间唯一同任务继任与公开结果只读复核)。本任亲核原JSON nullable/最小独验完整单元、现保存TemplateView和Clients独立Binding/GET来源及公开八参runner接口；原31集成/43来源/一次normal与925业务比较已审复用，不第三复审raw25/925。六源字段仅解码、Document进目标Version+1，raw25例外只属旧c8，本actual不继承；私有r1/r2/177/DB-key/W author不读，未启动产品或改材料。

| 实际适用源码/版本 | 采用 | 必要差异与证据边界 |
|---|---|---|
| Xray fixed `5ca6f4b7d4dc20a881d4330e498892697627ec0c` / SUP fresh `1c8bf4067b881e5f21442882013d0617e4d5dc6d` 的完整`DecodeYAMLConfig/LoadYAMLConfig`，公开`xray-fresh-loader.go` SHA256 `a7fb75832f37012a73b5d32107a6794eec99ac5c4be1a50be11ba3871e1bc394` | YAML→JSON→已有typed decoder方向，接回XUI原typed源 | SUP公开comparison两单位同文，本PM完整读当前公开源并核hash，未另做fresh远端查询；不移植Core Build/宽松JSON注释reader或无界ReadAll |
| ghodss fixed=current `d8423dcdf3440d0a5baffc6f90a11e4128545620` 完整`YAMLToJSON/yamlToJSON/convertToJSONableObject`，`ghodss-yaml.go` SHA256 `cbb466a0ddb307f4baa34ca4d9d880a623d8104fe23cb23984f3b7d591c716c9` | 复用其先转换、再JSON标签解码的边界判断 | 泛型Go numeric resolver/JSON重编码不能覆盖当前F05所有raw字面数值；不采用其generic转换/reflect字符串coercion或加新依赖。本任仅源码判断，未运行ghodss“反证”或复制旧七差异输入 |
| 现产品`gopkg.in/yaml.v3 v3.0.1` / `f6f7691b1fdeb513f56608cd2c32c51f8194bf51`，完整Node、Decoder.Decode/Node.Decode、parser.node、unmarshal Node分支、scalar/mapping/sequence/merge与resolve | 直接调用成熟Node读取/容器/duplicate/merge；`map[string]yaml.Node`/`[]yaml.Node`保Value而非generic数值 | 现F05数值Tag/原值可保：JSON数字用json.Number，非JSON YAML数字拼写作最小精确文字/big.Int转换，不经float。库隐式YAML标量及原JSON typed/omitempty保留；alias不能表示JSON的循环返回读取错。首local三案只证原范围；本段新reader F05/native/alias/duplicate/null与JSON-YAML HTTP focused已通过，本次公开normal原比较已通过，条件UI分支及PM独验仍未验 |
| XUI完整`backup/draft_import.go`、`drafts.ReplaceDraft`、`storedrafts.GetTx/SaveTx`与原transactor；原F05 JSON/YAML完整输出 | 首接口实际调用原F05→真实文件→新读取候选→原typed/F06→F03/SaveTx/新GetTx；同一个自有新SQLite | 首接口时只读候选是local代码；本段产品reader已按固定W提交接原handler，Import/F03/SaveTx生产源码保持；不重写SQL/validator/事务，fixture初始化/时间applied固定与业务事务分开。完整源/实际SQL/回调和全部六字段取Task原件 |
| XUI原DraftImport/XrayPage/REST/API完整import/draftRequest与五nullable消费；公开JSON import完整README/setup/run | 本段已采用原File/确认/begin/acceptView/lossless/late/Basic/Save/Compile和成熟公开normal材料结构 | 本段题内适配仅明确YAML format/HTTP头/读取及外部文件/数值判断，已接通；JSON默认/错误/查询与nullable既有只读语义保留，原YAML文件不交JS JSON parser。sup4072首集成与sup4079原normal段均已结束；sup4079当时授原W以原五公开seal/同固定产品在唯一新root一次normal；原PM r2封存/真实最小Compiler前置保留，本段不PM私有normal/重封/再最小调用，原W一次公开normal已实跑passed/complete，原PM已亲审File六字段/两全14/五版本/29表与退出，本任据SUP4090的25原件追加已作完整独立原值比较；条件UI分支、PM独验和产品终验仍分列，source/focused不冒这些未执行范围 |

许可保持现依赖的Apache-2.0及libyaml port MIT；yaml.v3原LICENSE/NOTICE已完整读取并在自有 `.local/draft-yaml-import/reference/`保原文本/hash，不升级/改go.mod/go.sum或共享Reference checkout/manifest。Xray/ghodss只用于架构比较，未复制其业务源码；原XUI页面的3x-ui固定2730e4d/GNU GPL v3标注与已有许可正文保持。精确原source/module文件hash、完整来源单位、未运行范围见本题 `reference/source-metadata.json` 和 `read-evidence/source-units.json`。

本首一次接口的新ordinary literal/完整期望预先0400封存，原F05自己新source三案生成实际YAML，再入原Import/真实新SQLite，独立full-value核对通过：typed大int/uint64、超Go raw整数/decimal/±4000 exponent、quoted数字/bool/null/date/NEL/Unicode与nullable/presence及目标metadata全部按原预期；不是用候选输出制造expected。原F05/Import/GetTx各调用状态、五行/三表完整状态差量、argv/退出/本地file-proxy缓存范围和首成功根见Task。只有首接口证据，未HTTP/SPA/同DB新Controller-browser/14字段Compile/正常A-B证明，也未建Worker；到界只checkpoint交SUP。

上一SUP指令 `sup4063-pm2246-integrated-checkpoint-20261108` 曾授权首完整集成有限段；PM先定向完整读取真实Compiler/FrozenCompilation/buildInput/BuildNodeIR/CompileNode并以自己不同normal封存取得最小可Compile依据，再派唯一正式W。五份不同normal文件已事前0400封存；首primary实际可Compile且返回完整14字段，但事前投影漏原Freedom streamSettings.sockopt，完整比较exit1。原r1 seal/失败保留，r1批次nullable/restore未调用，r1完整前置未成立，该段未派W；后续r2结果见下文。最小调用不等于正常Controller/browser证明；新normal私有input/expected/DB/key/oracle不供W或SUP读取，只交seal元证据和结果摘要。

实际原Compiler/FrozenCompilation→buildInput/当前Binding-Client→BuildNodeIR→CompileNode/原14字段HTTP映射取Task首反证；正常Controller的原Relay Service只读零行原装配也采用。`compiler/outbounds.go:188`原renderOutboundStreamSettings对Freedom等返回RenderSockopt（SHA256 e9785870dbc7b2e50eb377ca01db55e62e4264b180abc985ce430e47a3c8c564），这是被本PM事前预期遗漏的既有产品输出，不能据首接口可保存或源码摘要推完整Compile预期已核。只读原件定位没有修改expected/重跑provider或采用新第三方代码/依赖。

本次 `sup4067-pm2246-r2-compiler-once-20261108` 只授权原PM按当前完整Freedom→CloneSockopt→CompileOutbounds→renderOutboundStreamSettings→RenderSockopt/NormalizeSockopt/HappyEyeballs与CompileNode最终config/json源链，为原两个Freedom补事前遗漏；20 JSON成员无omitempty、slice/null及存在HappyEyeballs的默认要逐字段源据，不能用r1actual或运行renderer/Compiler生成期望。r1所有原件保留；r2其它四文件字节/expected其它成员/原断言不变，r2只上述有限补项已封存，其余四文件字节/expected原成员与数字词元不变；一次新根三阶段原8调用/原严格比较及两次14字段通过，r1仍失败、原件未改。此窄段不派W/产品/8公开材料/normal，首结果checkpoint到界交SUP另定接续。

本段完整20成员/源行、12补入子树/240成员/264键的准确有限指针与hash见Task r2结果，来自r1事前literal与当前原源，没有用actual/reader/Compiler造expected。原Patch恢复入口交baseDrafts，先GetOrCreate读tx、再Save在写tx直调writeDraft；不会产生Draft.SaveTx observer事件。补充摘要误假设该事件而exit1已保，原严比较/结果未改，恢复内部两callback-only事务/SQL细节边界如实记录，不加观测或第二批次。最小接口不证明normal/产品接线；到界只checkpoint交SUP另定有限段。

上一首集成段（已结束，历史）的授权来自`sup4072-pm2246-product-integration-01`：原PM亲自继续至唯一正式W完整15代码/8材料、必要focused/typecheck/标准build与8文档/三catalog的首集成checkpoint；r2窄段已结束，当时不是重跑最小批次或修改PM expected。当时稳定SUP actual01a1b909；该段三区间/原PM三依据与完整用户链见Task已结束首集成单元。原54源hash未变，既有读取按版本复用，W必须完整阅读公开适用源码并记录实际调用/适配；不得读取PM private seal/oracle或旧accepted私料。当时normal Controller-browser、终验/PR/merge、W accepted/PM delivered均待后续明确区间。

该首集成段W14-2247完整提交`5f3dfb02094f2fda7117f8770a57cdd2925e2943`已由原PM亲审15代码/8材料/完整真实命令与源码hash，在原branch集成`6672d715e1ef270ecbcc7156ecdb60da1820aaa3`，23blob相等。yaml.v3成熟Node/container/duplicate/merge直接调用，必要数值拼写仅原文本/json.Number/big.Int适配→原json.Unmarshal；原Import/F03/SaveTx/105routes/nullable consumer、其它JSON Content-Type/error行为及lossless/acceptView/Abort-ABA保持。8材料完整外部输入、五0400普通literal seal、恢复edited tag、两完整14/20Sockopt和全29表比较已静态亲审，必要Go/REST/component/typecheck/标准build原件通过且与固定源码一致，当时setup未执行、normal未运行。PM原r1/r2及补充摘要失败不改；当时只首集成checkpoint，W未accepted，产品正常证明/终验/PR-merge/PM delivered和下一段由SUP明确。

原W一次公开normal与旧c8原25JSON/925业务比较相符按固定版复用；W IndexError/LosslessNumber200-JS200、两File CDP request2-response2缓存、旧PM全15落DB误断言、c8 edited_texts KeyError/诊断Number描述符primitive类型exit1、r1/r2/SaveTx/focused/static全部失败保原件，不称全审查绿或重跑。13适用保存词元/两source-only draft_version、源metadata只解码与独立Binding保留均已审。原JSON122/243明确Conditional Templates可用focused补完整null分支；固定component83–90已有default未选/__none__、三required禁用、required→free/type需重读target，不能冒所有source/target切换组合已运行。正常条件UI仍未观察：Templates必须选真实saved TemplateView，当前setup无template准备、runner未选Current template；Clients必须原Binding.InboundIDs继续引用而saved inbounds缺失，公开input已有两target Binding/nullable null，原normal未开Clients，可在PM同次nullable只读补，PM私有前提未读。bc7cf728 runner84/143实际只读full_responses.edited/restored，原r2公开长阶段键只说明接口待核，不能推断未读private缺alias；下一先SUP给原五seal精确path-SHA/metadata及本actor只读范围、PM新有限静态核，再由原W经PM按真缺口最小修材料读取/只读观察，写权及PM一次normal需分别恢复。原expected/产品行为不改，不新input/expected/第三最小批次/第二修正run/PRmerge/accept/PM delivered。当前只四current/原Issue全文发布回读及首安全checkpoint；W delivered非accepted/quota1used1不唤醒补绑定，SUP决定下一有限段，optional nullable Compile/DOM/SQL-WAL/Node等限制不新增必跑。

## #2243 已保存 Draft YAML

XUI产品读取基线 `d3d4fc041c8fd3a0d9004fbd2a6179ab68cf3ce5`，assigned seed `e23d0e0ba1473ec2e83b1351c9a7f3fd0013ec00`；完整行为/权限/未验/后续材料取 [原 Task 完整冻结](workers/draft-yaml-export.md)。按 REFERENCES/manifest 的本题路由实际读原 F05/存储/完整 typed/raw JSON 单元、原 HTTP/REST/页面与既有有效 JSON 导出 Reference记录；旧 accepted input/expected/DB/key 不读，共享 Reference checkout/pin 不改。

最高优先直接复用 `backup.DraftExportService.ExportNodeDraft`→原同库 WithTx/GetTx→`encoding/json.Marshal(fullDraft)`，不重写 SQL/validator/投影。完整 Draft 的 JSON-only tags、嵌入 flatten、XHTTPRange custom JSON、transport/security大小写及 RawMessage/raw_patch决定转换输入必须是这个完整 JSON，不能用默认 yaml.Marshal(Draft) 改形状。现 DraftExport/REST/同来源单调 key/原 Blob下载已实读，保既有 3x-ui `2730e4d...`/单元/GPL注释，来源与旧 fixed/fresh对比取下方 #2237有效记录；没有本任新实测3x-ui latest的声明。

| 实际完整 source 单元 | 固定/fresh实际结果 | 本题采用/必要差异 |
|---|---|---|
| Xray `infra/conf/serial/loader.go` 的 DecodeYAMLConfig/LoadYAMLConfig | [固定5ca6f4b7](https://github.com/XTLS/Xray-core/blob/5ca6f4b7d4dc20a881d4330e498892697627ec0c/infra/conf/serial/loader.go) 与本次 upstream HEAD [1c8bf406](https://github.com/XTLS/Xray-core/blob/1c8bf4067b881e5f21442882013d0617e4d5dc6d/infra/conf/serial/loader.go) 同文，read→ghodss.YAMLToJSON→typed JSON→Build | 核参考格式转换方向；这是 Core 输入，未证明 XUI Draft/YAML输出，不移植Core reader/Builder |
| ghodss yaml.go JSONToYAML/YAMLToJSON 及实际 v2 numeric resolve/emit 路径 | fixed/current HEAD均 [d8423dc](https://github.com/ghodss/yaml/blob/d8423dcdf3440d0a5baffc6f90a11e4128545620/yaml.go)，两源 SHA256 `cbb466a0ddb307f4baa34ca4d9d880a623d8104fe23cb23984f3b7d591c716c9`；实际调用版 `v1.0.1-0.20220118164431-d8423dcdf344`/yaml.v2 v2.4.0 | generic Go值重编码可保 int64/uint64，但部分 raw >64bit/decimal/underflow变float64；一次同SQLite来源rich七处实际差异，不能直接采用 |
| [go-yaml/yaml v3.0.1](https://github.com/go-yaml/yaml/tree/f6f7691b1fdeb513f56608cd2c32c51f8194bf51) decode.go parser.node / decoder.unmarshal，encode.go encoder.node，resolve.go resolve | 原包 `gopkg.in/yaml.v3 v3.0.1` tag实核 `f6f7691b1fdeb513f56608cd2c32c51f8194bf51`；fresh stable `go.yaml.in/yaml/v3 v3.0.6` tag peeled [5a62aba6](https://github.com/yaml/go-yaml/tree/5a62aba63b773192cd10ab954e21e143d7b00c7a)，四完整单位同文 | 当前采用其Node direct emit，JSON输入由stdlib Token/UseNumber解码；不取resolver Go数值重编码，保现direct require/两个校验和和固定成熟版本，无升级 |
| goccy JSONToYAML 完整单位与 AST numeric 类型 | 本次HEAD [edee2f91](https://github.com/goccy/go-yaml/blob/edee2f91616c6d73112a13e7c0dbde72ce938877/yaml.go)；JSONToYAML仍先Unmarshal generic值再Marshal，AST Float.Value为float64 | source未提供更短保精度路径，不增加这套依赖；只核source，未做其real-interface pass/fail声明 |
| [RFC9512 media registration](https://www.rfc-editor.org/rfc/rfc9512.html#section-2.1) | application/yaml；.yaml优先，无必需/可选参数 | 新YAML附件用application/yaml/xui-node-draft.yaml，旧JSON MIME/filename保持；不使用未注册旧alias |

首接口曾采用yaml.v3 Node parser保scalar.Value并对数值/full saved源三案验证，但它不是完整JSON string reader；首正式P1与真实三反例后，产品改为Go1.27.1 encoding/json.Token/UseNumber直接构建Node。JSON reader解slash/有效UTF16 pair并保合法NEL，string/key Tag!!str+DoubleQuotedStyle；fixed encoder.node直接emit Value，quoted writer将NEL发为`\N`。Number.String仅复制字面文本，原block/numericTag适配覆盖超uint64整数和超float范围exponent，无Go/JS float往返/字段投影/范围拒绝/新框架。libyaml MIT、其它Apache-2.0及原GPL标注保持。

本次实际upstream查询在 2026-11-07；gopkg固定包和fresh stable相关单位比对见 assigned `.local/draft-yaml-export/reference/{source-metadata.json,version-tags.jsonl,module-versions.json,go-yaml-fixed-latest-unit-diff.json,xray-yaml-fixed-latest.json}`及完整source/module cache。yaml/go-yaml master HEAD `2008d62a...`不是本题选择版；只比较实际必要stable单位，不称整个库/所有版本行为等价。Generic序列化依赖的精准pin/依据记录在本题，不扩共享manifest/catalog。

### 一次真实接口与独立读回

唯一batch原 SQLite Draft migrations/Repository fixture准备后 query_only=1，原 F05 四次WithTx/GetTx（三成功+一missing）。run前本人新公开literal hash `83bbbc25d02e2bffcaa739cf778d0b524dd41c314156313f2426f6ac741eddad`；每份原JSON送ghodss和候选Node输出。本次调用程序是本人隔离local代码，没有产品变化或正常Controller/browser执行。

独立采用 [ruamel.yaml 0.19.1](https://yaml.dev/doc/ruamel.yaml/) 的实际 `YAML.compose`/`Composer.compose_scalar_node`/ScalarNode单元：compose representation tree保 event.value，不构造Pythonfloat；YAML1.2 pure解析后Python int/Decimal逐值对照预先literal metadata/raw与完整保存SQL六列。PyPI官方wheelSHA256 `27592957fedf6e0b62f281e96effd28043345e0e66001f97683aa9a40c667c93`已核、本人隔离环境安装；不以ghodss roundtrip或产品同库decoder作为独立数值oracle。

| case | 原JSON / 候选YAML bytes | 独立语义结果 |
|---|---:|---|
| rich | 7424 / 11295 | 完整sixfields/全typed/inactive arms/int64-uint64/raw整数与长decimal/±4000exponent/null/string/重复列表，差异0 |
| absent | 340 / 379 | raw false/null、[]/空metadata，差异0 |
| present-null | 414 / 453 | raw true/null、inbounds null与outbounds []，差异0 |

ghodss rich七处反证包括 `0.31415926535897932384626433832795028841971693993751`→`0.3141592653589793`、raw超64bit integer近似、`1e-4000`→0；其两空态通过，不能据此缩减原完整源合同。候选三案全部通过；原missing保not_found/sql.ErrNoRows/零bytes。SQL完整行/schema/total_changes12→12与DBhash前后一致，隔离build/probe/comparison均exit0，root go.mod/go.sum未变。

原件入口 `.local/draft-yaml-export/interface-01/{receipt.json,semantic-comparison.json,sql-before.json,sql-after.json,*.source.json,*.ghodss.yaml,*.node.yaml,probe.sqlite}` 和 `probe/{main.go,verify.py,input.literal.json,interface-01-command.json,build-receipt.json,*stdout.txt,*stderr.txt}`；所有原负例与源hash保留，公开普通接口输入不是未来PM独验私料。

本次只证最不确定转换与原SQLite接口（Draft migrations/journal_mode=delete），未证新HTTP/REST/UI/正常WAL全root/保编辑/同DB-key新PID-profile。Task下一段材料直接复用已核公开原JSON export的完整准备/Save→原download/四文本/实际原HTTP字节与公开 accepted JSON import材料的namespace/process/ports/CDP/只读全schema-table-row-BLOB单元；不复用旧私有fixture、导入/Compile/mask链或旧正常现场。Future normal材料新增独立YAML比较、真实未提交Basic tag和JSON/YAML两个原附件，PM派前不同输入封存后独立亲验。本首接口不冒整能力已交。 3994已交稳定SUP并经完整核验获同任务有限实现/一次正常结果授权；本段固定选型/来源/七处反证不重跑或共享升级，真实产品适配和正常材料由唯一新W交付，PM派前不同私有输入封存后首集成独验。首次正常产品结果已由本人派前不同输入完成，见下方当前结果；此句前段为首接口的准确限制，不由接口pass推出产品通过。

### 当前产品适配、P1/P2 focused与normal2边界

固定yaml.v3 v3.0.1 direct require及原go.sum保持。原F05一次同库完整JSON后，实际新draftYAMLJSONNode用stdlib Token/UseNumber消费完整pair/list，解码string/key后明确!!str/DoubleQuotedStyle，number仅Number.String沿scalar.Value和原Tag适配，bool/null明确定型；P2只在现draftYAMLNode Mapping按decoded key.Value保首次键位置、后项替换整个value节点，Sequence不去重；DocumentNode由原Encoder emit。原F05/provider/HTTP/REST Blob/两按钮保持，原typed decoder unknown/omitempty/any-float固有限制未修，新增入口不缩合法string范围。

首Reviewer P1来源为RawMessage/Marshal/appendCompact保slash/pair escape、typed/raw literalNEL，而YAML input scanner缺slash分支/拒surrogate codepoint/把NEL认作换行。完整Go1.27.1 Token/UseNumber/convertNumber/unquoteBytes和固定Node/marshalDoc/node/quoted emitter直接来源已核，fixed/fresh stable完整flow scalar同文；当前实际模块文件与固定Reference完全同文，不因P1升级。公开原source-unit/hash索引在`.local/draft-yaml-export/p1-review-proposal/`，当前实际来源和W源码/preseal在`p1-repair-01/`。

PM15:56:11Z先成文新public三literal/完整六字段-EmptyDocument typed expected/metadata，再一批真实SQLite/Save/F05修前：slash/pair/NEL完整fixture均error/nil。NEL source折叠推导未冒实际变值；原summary期待differences的首断言失败、原collector/verifier与三错误均保留，不重跑/改expected。原W首两Go修正/三真实回归/原三包focused exit0后PM首集成，同一薄actual API driver一批修后，独立复用pure ruamel0.19.1 YAML1.2 compose→int/Decimal：三例完整语义差异0、JSONbytes同修前逐byte保持。各批6/6一次读、query_only1/changes12→12，实际5schema/3tables全row/BLOB/hash所有窗口相同；未套旧normal63/28。完整原件/准确原值与命令入口取Task及`.local/draft-yaml-export/p1-repair-01/`，不是normal证明。

原PM首次派前不同输入生产build/正常Save/两下载/保编辑/全DB/reopen及原W public一次PASS仅对原输入/原产品版本成立；两个Go blob改变后不能外推新产品正常。原W初始setup日志覆写缺口和两材料source/syntax修正事实保留；PM原首次正常核新原日志分开保存。首repaired checkpoint当时normal2/正式复审/产品accept/merge须明确下一范围，后来SUP4026只授权下述一次新正常证明；不唤醒旧accepted、不YAML导入/Core配置/Compile-Push/SSH/VM/NAS/helper。原首接口、七处精度反证与固定/fresh pin来源按原版保留，不以focused宣称整个库/全部输入通过。

原PM新独立完整typed input/expected/metadata/state规则/key于2026-11-07T17:13:32Z封存（46静态struct核对），只来自完整固定声明和新manual literal，不读旧私料/Wpublic/focused/candidate输出。5298产品/六材料逐blob不变，唯一原productionbuild与setup编译exit0，17:25:23–17:25:32Z一次正常Save/双附件/保四文本及真实未提交form/同DB-key新PID-profile无Save重开 **PASS**。pure ruamel0.19.1 YAML1.2 int/Decimal对完整六字段/Document/typed/raw/null/presence/列表及metadata差异0；211实际F05数值token逐字保持，完整mapping次序保持。JSON27355/YAML43312 bytes与原HTTP/实际file相等，各自重开同bytes，REST原Blob源码不变。

真实normal2 F05 bytes中的slash/pair escape均0：正常lossless/Save已经归一化，92项slash和4项nonBMP解码值保持；literalNEL UTF8实际28项并完整读回，YAML引用writer保持其语义。故正常证明不冒escaped slash/代理scanner触发抵达，原三真实SQLite/F05 focused触发/修后结果按版复用；不扩Unicode矩阵、不改合法字符串或原typed any-float固有限制。

真实63schema/28表/31行/1BLOB全快照及4个下载窗口DB/WAL/SHM/key/config只读bytes/stat均保持，只有一次Save变原三列。setup/Save WAL/关闭checkpoint与只读重开空WAL/SHM的物理变化、setup期一次非稳定WAL读取均原址保留并与下载窗口分开说明。四主PID exit0/不存在、初末0listener、同fresh only-lo namespace/host保持有据；既存sshd ns-link权限读取缺口通过定向只读net/dev确认在测试隔离外，未用root读/SSH。附加prebuild检查误把venv解析为系统Python的首失败与旧生成物额外副本未执行事实保留，正确venv0.19.1已核，实际productionbuild仍仅一次成功；未重跑旧tests或normal。

公开版本/hash/时点/规则/控制结果取PM自有`normal2-interval/`及原Task/Issue，504件新私有原件seal由原PM独自保管，值/DB/key/oracle脚本不交SUP/W/Reviewer。附加原件分析import原verify.py产生材料目录中一个未跟踪Python bytecode缓存，生成位置未事前重定向到自有忽略根；首clean-tree推送前检查失败（未push）、原cache/副本与首失败保留、不提交、不清理，六材料源和产品blob不变，准确限制交SUP，不冒whole tree clean。实际fixed5298正常PASS仅对该次新输入成立，normal2交回当时最后可审head仅四current文档同产品blob；P2当前取下方首修正focused，不改标其为repaired Go head正常PASS。以上为normal2交回当时边界；sup4054已明确授本任最终产品/W验收与原PR正常merge收口。原PM按完整目标/直接源、原normal2及首P1/P2和fixedac5d完整R3两轴0发现独立验收产品合格，原W已accepted/native archivecomplete；无新增实现/build/test/run/normal3/二修，实际合并/PM-SUP交付验收事实取原Issue和本Task。

### 首P2：重复成员的现有JSON消费与一次focused

原HTTP DraftImportHandler/common.DecodeJSON→Import/Replace/SaveTx/Get/F05确实保留RawMessage重复成员；实际`drafts/preview.go`的decodeRawPatch使用Decoder.UseNumber→Decode(any)，Go1.27.1 decode.go/objectInterface对相同解码string key赋最后完整value。故最短适配仅现Mapping局部value-slot索引，保首次key位置、整值替换而非RFC7396合并，不排序/casefold/Unicode归一；null/presence/数组重复与number.String、原quoted string/Tag/encoder保持。固定yaml.v3默认mapping uniqueKeys与独立pure-compose值检查是本题可消费依据，不泛称所有JSON/YAML parser策略相同，不改原导入/F05或限制raw范围；原source-only Reviewer方向经本次before才成为实际反证。

4040两新public File及完整manual预期先行成文，原HTTP import各一次后封存同一个关闭master（20:50:41.067514Z，24件hash，DB63a678d1…）。fixed12c同产品一次before API成功JSON441/699、YAML492/873 bytes，但普通consumer报k及k/obj/nullable重复、独立唯一键值检查拒绝。原W only-Mapping16行/两HTTP import-SQL-F05回归与唯一三包focused exit0首交回，PMff-only集成其34c796cb；同一未改driver用actual API构建后一次after（21:05:56.775–21:05:56.790Z），普通consumer无duplicate error，pure ruamel0.19.1 YAML1.2 compose→int/Decimal对完整six fields/Document/manual最后整值差异0，2/7赢得number lexeme原文及number-string type保持。JSON与before/master逐byte相同、YAML479/778；每批4/4单读、query_only1/changes0→0，实际5schema/3table/2drafts0revisions3migrations/0BLOB每call全状态与DBbytes/hash相同。setup和基准读取计数另列，普通Go解码数值不用作精度oracle，before失败的partial scalar计数不冒完整YAML值比较。

原source与完整两个public literals取`p2-duplicate-proposal-4037/`的4040索引，实际新source-preseal/首W提交/命令stdout-stderr-exit/单master前置/两batch及完整语义与零写原件取PM自有`p2-repair-01/`与Task；原W公开提交原件保其assigned新local。原P1/rich/null/absence/cause/count回归在这唯一三包内保留，不重复旧probe/normal。非重复Node/Style/Tag/encoder、Sequence及HTTP/REST/Blob/UI/source未变，故本有限首小改未要求normal3；旧normal2只属5298/原输入，其211token/63schema28表/20ms无SQLcounter/slashpair0-NEL28/private504及旧setup缺口/辅助失败/越根cache/所有原件保持。七doc仅题内单元、catalog仅C27-F05.state_contract一句镜像，首P2 checkpoint当时交稳定SUP接续；随后完整fixedac5d R3判断确认P2闭合、两轴0可操作发现。原PM结合原normal2/首focused和未变接线独立产品验收合格，原W已accepted并原native archivecomplete；唯一PR正常合并与PM能力交付/SUP验收取原Issue。三accepted Reviewer不重启，R3三ignored.serena配置和全部原件保留；本任只是事实文档/生命周期，不把按版证明升级成新head新运行。

## #2239 正常 Xray 导入 Draft JSON

读取基线为 XUI `77920df46a3ae5a2730a12ed17dee6cd30d08940`，行为与证明边界取 [原任务首冻结](workers/draft-json-import.md)。本题没有打开旧 accepted 私有 input/expected/DB/key，原 #2237 文档只作为已交六字段 typed格式及限制来源。

原首冻结实际只读 shared checkout 的固定 `2730e4d071ae7d05225d44930463fccfa89b630e`，其当次fresh upstream HEAD独立实核 `e535df03745c5ad003ae48e812024eb5fdc2124d`；原 git show/raw HTTP文件、SHA和完整单位在 assigned `.local/draft-json-import/reference/`。3951继任核六个fixed/fresh单位与文件hash均未变后复用原结论，没有再次查上游HEAD或重跑provider，不将该版本称本次新实测latest。错误的旧 XrayPage lookup stderr/404保持；正确源为 `frontend/src/pages/xray/XrayPage.tsx`，共享pin和旧私料不改。

| 完整实际单元 | fixed/fresh 实核 | 直接采用及差异 |
|---|---|---|
| OutboundsTab `mutate` 195–205/197–207 与 `importOutbounds` 300–323/302–325 | 两单元相同；JSON parse/clone、识别数组或outbounds、append本地列表、关弹窗 | 采用选择内容/确认后影响当前编辑的交互分离；XUI调用原 F03完整Document替换并持久化，raw File直接发HTTP，数值不进JS Number、不移植append |
| XrayPage `onSaveAll` 194–217 | 相同；校验 JSON、clone/balancer loopback整理，再saveAll | 采用显式用户提交才保存的边界；实际沿XUI DraftEditor begin/finish/acceptView，不搬 Reference balancer healing/循环检查 |
| useXraySetting `saveMut` 248–264/253–269、`saveAll` 286–288/291–293 | 相同；捕获发出内容，backend成功才标保存/失效查询 | 直接复用现XUI发送→实际保存返回→原文本/表单失效链，保 current Node/API remount guard；不复制第二份 saved template state |
| backend `SaveXraySetting` 27–44/57–77 及现有必要调用 | fresh只多 RewriteDNSOutboundQTypeZero；原有unwrap→CheckXrayConfig→stats/DNS路由注入→saveSetting | 采用显式保存与原错误传播原则；实际调用XUI原WithTx/GetTx/F03/SaveTx，保完整typed状态，不添加wrapper修复、默认路由或Core前置校验 |

完整单位 hash/equality取 `reference/units.json` 与 `unit-*.diff`：前五相同，Save不同。文件整份不同不等于适用单元改变；原实际读取/本任版本复核与新消费核查分别记录，不把SUP旧summary冒称本任独立实测。

原源码复用顺序已落实到一次可运行provider材料：F03原schema→单次writer.Save；`templates/copy_inbound.go` 的 Save→SaveTx adapter；原F21 GetTx/F22 SaveTx/事务读回。本次唯一W首实现已沿正常Xray原source-taggedNode/递增key/四文本/active/formsEditKey、REST raw File/common error/lossless response与standard JSON/common adapter接线；PM原22产品同版完整审查已核，875bb01e材料兼容终包已首集成，PM原一次独立正常proof已passed，完整值/状态与未验取Task首结果。原provider新SQLite仅证明metadata/全typed/数值/重开，未运行产品或Core；null兼容来自现Go slice/F22 typed范围，Reference数组append不构成拒绝该范围的依据。

3950纠偏的普通技术直接采用本库既有 `ClientsPage` 的 `view?.draft.document.inbounds ?? []` 只读呈现方式，结合两Copy/Relay/Hostname完整实际选择条件与Templates已有连续可选链；新增精确路径仅RelayPanel、HostnameBindingEditor、TemplatesPage三个文件，源筛选已null安全处保持。完整消费行为/原位签名与最小证明以 [任务对应章节](workers/draft-json-import.md#nullable-直接消费与最小呈现选择) 为唯一合同，原逐单元行位/hash及冻结边界取 `.local/draft-json-import/pm3951-successor/consumer-basis.json`。3955完整修正已审，SUP3957精确权限保持，3966原段保留，SUP3980原材料/首proof段已交清，当前按SUP3986同版产品收口；唯一W首实现含五消费者最小只读适配及focused结果报告，PM首集成并用原seal亲跑一次正常独立proof已passed，不复跑旧accepted矩阵。

代码直接调用现XUI符号，必要UI小片段遵循现文件的来源标注。XUI既有recovery/DraftExport已记录3x-ui fixed SHA/单元/GNU GPL v3；复用这些既有片段时保相关标注，GPL正文仍取 `internal/contracts/trafficpolicy/LICENSE.3x-ui`。首冻结阶段没有产品代码拷贝；本次W首实现沿原provider/页面链，完整来源与最终提交随唯一W首完整包核验，产品与Worker正式验收由PM独立判断，实际结果取原#2239/#2240及终包，不将W passed自动当accepted。

原W终包145bfe9e及第一新接口正常passed已交回，PM完整新runner/README和未变版setup/provider/consumer审查复用上述来源。3979静态反证是setup额外private_key-only guard与公开合法Go CredentialKind及原封存不兼容；原记录/九件seal与proof=0保留。SUP3980已明确同PM/同W有限接续原材料兼容及纯中心无SSH准备，静态/语法/setup build验证后由PM首集成和原一次独立正常proof；不授第二W正常run。完整必要实际源码显示标准root立即启用polling，原config无停用开关，auth resolver合法支持password/private_key，password经原net.Dialer再SSH handshake；本机既有Linux独立网络namespace可用。最小材料准备优先用这个本地运行环境隔离，保持fixture/原key/正常启动与产品路径，不改变固定Reference/provider合同；原W875bb01e终包仅setup/run/README三文件完成此最小兼容，完整diff与静态/空namespace准备及原文件保全已审，PM首集成0b545a1d五材料与终包逐byte一致。PM在48bb6c4e自构建首集成与原一次正常独立proof已passed/proof=1，完整File/raw/typed、同DB-key新PID/profile、原Basic/Save/14字段Compile/null实际消费者及65 schema/29表45行BLOB保全均核；四进程退出，SUP3980首结果已以checkpoint3986交回，SUP3986授权同版唯一产品PR/最终review/正常合并及验收收口；不将本地fixture冒Node应用，原seal/固定来源及全部成功失败保全。

## #2237 已保存 Draft JSON

首冻结依据为 XUI `8b9eeb65df5a626f7d281a61e3d593fd7a84f110`，唯一任务为 [draft-json-export](workers/draft-json-export.md)。本节只记录本能力，未读取旧 accepted 验收 input/key/oracle。

固定共享 checkout `/work/xui/reference_projects/MHSanaei__3x-ui` 的实际完整 HEAD 为 `2730e4d071ae7d05225d44930463fccfa89b630e`。本任只读 `git show`，未切换或修改共享 checkout。实际 `git ls-remote https://github.com/MHSanaei/3x-ui.git HEAD` 得到 fresh `e535df03745c5ad003ae48e812024eb5fdc2124d`，exit 0，与 SUP 给定 fresh 相同。三个 SUP 副本又与该 SHA 的 upstream raw HTTP 200 原字节逐一核 SHA256，相同。

| 实际单元 | 固定与 fresh 比较 | 本题采用与必要差异 |
|---|---|---|
| `frontend/src/pages/xray/outbounds/OutboundsTab.tsx` 的 `exportOutbounds` | 单元相同，先 `JSON.stringify(outbounds,null,2)`，打开本地导出内容 | 其来源是当前未保存局部列表。本题来源是已持久完整 typed Draft，且必须保大整数，故不移植这条 stringify/local-export 业务链 |
| `frontend/src/utils/index.ts` 的 `FileManager.downloadTextFile` | ObjectURL/隐藏 anchor/click/revoke/remove 相同；固定默认 MIME 为 text/plain，fresh 改为 application/octet-stream 并说明 Android 的 .txt 行为 | 采用附件下载机制。本题已有响应 Blob，不再从 JS JSON/string 新建 Blob；HTTP 明确 application/json 与 .json 附件名，无需新 FileManager |
| `internal/web/controller/server.go` 的 `getDb` | 单元相同，设置 application/octet-stream 与 attachment 文件名后写附件字节 | 采用既有附件头模式。本题不是整个 SQLite 包，改为 JSON 字节；不移植 DB backup、重启或 import 业务 |

SUP 元信息记录上述三单元相对旧 fresh `b54325dcc9d1dd640d5d11482e0a121c698c54a3` 未变；本任独立核的是固定与当前 fresh，未把该旧比较冒充本任实测。

本题实现优先直接调用 XUI：`storedrafts.Repository.GetTx`、原 `storecore.Transactor.WithTx`、已有 `drafts.TxRunner/DraftReader`、`encoding/json`；不从 Reference 重写存储或配置生成器。前端复用 `restApiClient.backupController/backupNode` 的 fetch/error/response.blob 与 `ControllerRecoveryPanel/NodeRecoveryPanel` 的原 Blob→ObjectURL→anchor 下载片段，以及已有 `useSystemNodes` 的 source-tagged list 和页面 source/key 隔离。恢复/Task/upload/确认等无关支线不复制。

XUI 的 `httpapi/recovery/controller.go`、`node.go` 及 recovery panels 已保留 3x-ui 固定 SHA、单元和 GNU GPL v3 来源。本题实际 `httpapi/recovery/draft.go`、`web/src/features/xray/DraftExport.tsx` 已保留所复用 XUI 附件片段的固定 SHA/单元/GPL 来源，PM 已读实际源码与对应 Reference 单元；已有 GPL 文本取 `internal/contracts/trafficpolicy/LICENSE.3x-ui`。实现沿原 XUI provider/Blob 链，没有移植局部未保存列表 stringify、DB backup 或 import，也没有新增许可体系。正常关键路径证明与源码来源审查分别取本题任务及原 Issue。

全部本任原件在 assigned `.local/draft-json-export/reference/`：`metadata.json` 含各 argv/exit/固定及 fresh SHA/原文件 SHA256/HTTP 状态和 copy equality；`ls-remote.stdout.txt` 保原远端输出，`fixed-*`/`fresh-*`/`upstream-fresh-*` 保三组完整源码，`units.json` 与 `*.unit.diff` 保精确单元及实际差异。它们是本题 public 首冻结材料，不是未来 PM 独立验收私料。共享 Reference 保持原址。
