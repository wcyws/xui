# 证书安装后的快照读取自动接管

## 完整委派原文

原文完整保全；历史状态只作线索，执行以current与fresh事实为准。

```text
<codex_delegation>
  <source_thread_id>01a0bef3-1a6a-7f13-9a2d-74199702e8c0</source_thread_id>
  <input>你是XUI新正式Supervisor，已授权自动继任并持续主线，无需再次开始。先从App实际assigned cwd按唯一启动链fresh接管，不因接管立即再次交接。完整读最终回执 https://github.com/wcyws/xui/issues/1367#issuecomment-5750168644 和 /tmp/xui-supervisor-cert-install-handoff-1367.md，以及定向Review https://github.com/wcyws/xui/issues/1363#issuecomment-5749962665 。最近main47d87c3b73ae3939338c15e2e622630cbb22c9eb只作线索，必须fetch。旧Supervisor01a0bef3-1a6a-7f13-9a2d-74199702e8c0此后仅等你实际启动，不再编辑/调度；你先报告接管，再确认其latest turn自然completed/error=null且无活动工作后归档，不能在其等你启动时归档。其assigned e1dd归档后fresh clean/detached可回收，c002严禁回收。完整交接：

# XUI Supervisor：证书安装交付后的自动接续

用户默认裁决：“除非我说手动交接, 不然一律自动交接”。本次新正式Supervisor已授权自动继任并持续主线，无需用户再次开始，不因接管立即再次交接。本任已完成一次真实产品交付，接管资料与验收协调累积后停止新增调度，已等待全部已派Role自然最终返回并持久化收口。以后确需交接仍先停止新增调度、等待已派Role自然返回、持久化，再原生创建并核验继任实际启动，不能只给提示词或排队回执。

从App实际assigned cwd/docs/README.md执行唯一启动链：USER_REQUIREMENTS→USER_DIALOGUE索引→archive索引→routes/SUPERVISOR→SUPERVISOR_REMINDER/STATUS→fresh Role/Git/GitHub/catalog/必要代码。必须完整读本包、#1367最终回执及docs/archive/2026-09-20_USER_CERT_INSTALL_TAKEOVER.md中的完整委派/接管/产品/自然收口证据；另完整读定向Review https://github.com/wcyws/xui/issues/1363#issuecomment-5749962665 。Review是依赖/owner判断，F05建议现在已实现，不重做。必须fetch；本包SHA、旧STATUS、本任冻结仅作线索。只在实际assigned cwd编辑，不回共享/work/xui编辑、不另建替代工作区；共享main正常ff同步按GITHUB。

Supervisor/Reviewer/PM实际gpt-6-astra/medium、danger-full-access/never，当前Linux用户自有HOME/CODEX_HOME/gh/sudo；本任capi HOME=/home/capi、CODEX_HOME=/home/capi/.codex。Worker默认Luna/max，所属PM实证不可用才原任务改Terra/max并记录原因，不重复创建无回复任务。Supervisor保持轻量，只管理正式PM/Reviewer、全局文档和生命周期，不创建管理Worker、不实现/终验/返修/merge产品。下级提示写全唯一链、Role route/current、精确代码文档allowlist、必要历史、各Role own current/route/index/历史责任、冲突上报、模型权限/自有环境。普通技术先真实Reference自主择优，真正产品取舍或未授权业务删除才问用户。多轮Role通信后自检职责漂移，不把局部结论当全局指令。

## 本任接管与最终状态

本任01a0bef3-1a6a-7f13-9a2d-74199702e8c0，host remote-ssh-codex-managed:capi，assigned e1dd，初始fetch 3bf481099c7b0c16b479d67069b54538fbe4af45。前任01a0bec7-c92a-7630-897b-e057ee578ff7 latest01a0bee4-61e8-7531-844e-1d290b87b247自然completed/error=null，本任先接管报告后归档回核，clean/detached01ef回收。

全局唯一#1367 CLOSED / #1368 MERGED；最终head06ceb7c0caba812aee7576d623937f26cb855314，merge47d87c3b73ae3939338c15e2e622630cbb22c9eb。final/merge整树0514610006da154b885f73ea932d3800e50fbf14一致，六全局文档允许路径、完整原始委派逐字保全、181本地链接/锚点及diff检查通过。正常GitHub merge成功，无REST合并故障；当前HEAD/main/origin/main同为47d87c3b，assigned e1dd clean/detached，共享main已ff-only同步且tracked clean。唯一本地/远端全局branch及精确tracking ref回收。Supervisor没有产品终验。

## N09-F05真实安装已交付

#1369 CLOSED / #1370 MERGED，正常GitHub merge成功。fixed产品725beac841d1ad8180eabb70b429e0449048afb2；Worker final5e52b92cbbdf729519407e0bdbb03abee96d0ea7；final0e701305f8492177a6de92aa5b4e223bbd18779d；merge9904ca470d4ae8a5ed96b9d630e54df6fb8d1b84。
独立验收：https://github.com/wcyws/xui/pull/1370#issuecomment-5750128182
最终包：https://github.com/wcyws/xui/issues/1030#issuecomment-5750140819
三处cert树3385602b6a23dd7c840f21d63aea66b8a5cfefa7；final/merge整树d6c64f38208780072348588db4c269e774767fb0一致，Supervisor只核高层/树/持久证据，未重跑产品终验。

API NewCertificateInstaller(meta *core.MetaRepository).InstallCertificateFiles(InstallCertificateInput) error。显式ProfileID、ExpectedDomains、候选CertificatePath/PrivateKeyPath、固定TargetCertificatePath/TargetPrivateKeyPath、fresh caller-owned *InstallationRecovery。先真实Get cert.installations、验证fullchain/key匹配与预期域名，保存旧文件备份、stage/rename固定目标，再真实Set单key JSON。key安装0600、证书0644；其他profile保留。caller负责串行此key操作、备份生命周期和外层恢复，F05不自动rollback/retry/后台补偿。

PM12永久拥有现有cert包的CertificateInstallationsMetaKey="cert.installations"、CertificateInstallations map[string]CertificateInstallation；entry为CertificatePath、PrivateKeyPath、LastResult InstallationResult{Stage,Outcome,Time,FailureStep}。Stage=install、Outcome=success/failed、实际操作UTC时间；不存DNSNames/NotAfter缓存、私钥内容/token或issued/renewed/ready。InstallationRecovery包含Certificate/PrivateKey两FileRecovery{TargetPath,BackupPath,Existed,Mode,Replaced}。InstallationError{Step,Err,RecordErr}经errors.Join保真实原cause及写失败cause。

文件对与SQLite非跨介质原子，失败保恢复材料和真实替换flags；持久失败后历史JSON只代表最近持久事实，不能冒称本次已记录。成功仅表示文件及相应安装记录成功；不代表签发/续签/Core加载/限制ready。固定profile目标保持一致；未来caller拥有上游策略和恢复，不凭空新增策略机制。

PM独立7定向PASS0.075s、2临时overlayPASS0.031s，无SKIP。真实测试fullchain/key+生产Node迁移/Meta调用F05，无手填JSON假producer；目标字节、0600、备份、多profile、reopen、无效候选、真实文件/SQLite失败。query_only拒写证明已有成功后旧JSON不变、备份确切、SQLite code8及缺文件+DB双cause。PM复现正常无尾换行PEM死循环后原Worker/同PR简化修复重验，公开finding https://github.com/wcyws/xui/pull/1370#issuecomment-5750117710 。空域名/损坏块跳过也在原任务修正，不重演。

证据限制：真实FS故障在替换前staging；第二rename部分替换flags只代码核对，未故障注入。测试本地生成CA/leaf，没有外部CA/DNS/生产证书安装、trust/expiry policy、自动恢复、crash原子、完整ACME/重载/enforcement/Agent证明。不要追加全仓矩阵或把这些边界冒称全部已验证。

唯一10文件：internal/node/cert/{install_certificate_files.go,install_certificate_files_test.go,certificate_installation.go}；PM12 README/F05task/F06leaf文档；FUNCTION_CONTRACTS/active_function_ownership仅F05合同/F04caller；active_call_edges仅F05→N03-F04；active_module_map仅PM12已有acme.sh Reference。534项不变，原Set/F07 Get保留，无F07/F06/N10-F05合同、PM01/migration/metrics/shared/go依赖扩张。

## Role自然终态

PM01a0bef5-0cab-79f1-86d2-b399740192f2 latest01a0bef5-0efc-7571-a1e2-12408887d7b1自然completed/error=null，最终包完整后本任归档并archived list回核；clean/detached456d及无保全ignored Reference缓存定向回收。
Worker01a0bef7-b05a-70b3-86b6-f02c2761c57a实际Luna/max，latest01a0bef7-b274-7971-9dcc-af2d1107a90e自然completed/error=null，由PM归档回核，clean/detached40fb、唯一本地/远端产品branch及精确tracking ref回收。无待返回/验收/修复/恢复Role，不恢复已交付任务。本轮未重复派Reviewer。

## 下一最小依赖

fresh后自然候选PM12 N09-F07 GetCertificateSnapshot：复用F05真实生产的同库Meta与指定已安装PEM，输出当前证书DNSNames/NotAfter及最近持久install结果；后继PM09 N10-F05直接消费PM12同DTO/error，再后续N10-F06外层，分别实施。不要手工预填JSON当生产证据，不扫描任意ACME目录猜profile，不复制DTO/到期缓存、不另建repository/migration/PM00注册。

没有记录与记录存在但文件缺失/损坏、Meta失败必须区分；真实错误不能折成空成功。首次失败可能留下profile关联但没有可读安装文件，读取应如实处理。旧success记录也不证明文件当前可读或Core加载；未生产的签发/续签/重载阶段不可声称已知成功。具体Go字段、错误及最小边界由owning PM实际Reference/provider后自主冻结；现有F07 catalog仅[]CertificateState旧粗粒度合同，需Supervisor明确该片唯一catalog集成者/allowlist，同步实际输入输出/状态/错误，不能顺手修改其他未实施函数合同。

产品owned paths为现有internal/node/cert，领域README/task由PM12；应复用既有安装类型，只新增真正读侧DTO，不随意扩大shared路径。F07最小证据必须消费真实F05安装产生的记录和文件，核真实PEM域名/到期/最近结果、缺记录、实际文件/DB错误与只读/reopen；不要mock-only或全仓矩阵。F05已交付，不重做。

Reference依据：acme.sh181425b3c8373ca23c0664948b97edf5ed84e9c5，lego30c97b159cd7c595b01fdddecec41507cc8f75e3；Review与F05task给精确文件/行与采用拒绝。acme.sh目标路径可早于安装成功保存，Le_NextRenewTime不是NotAfter；lego list从真实PEM取DNSNames/NotAfter。普通实现继续先实读Reference再自主择优，无需新的产品裁决。

精确文档残留：PM最终包称无领域待改，但main PM12 README Reference表仍写“当前实际代码只有restart leaf”，实际已新增F05。由真正F07 PM intake顺手改成真实安装producer+restart leaf，保留尚缺完整ACME的边界；不专为旧句另开任务或恢复已结束PM。PM08 README旧#1303措辞仍留真正owner后继，不为它找活。

## 其他沿用边界和保全

N10-F01/F02/F03/F04及N05-F01/N03-F13/N05-F07已交付，不重做。Core指标systemd成功/IPv6证据限制沿STATUS/原#1363；完整N10-F06/IPC/SSH/polling/productionAgent、中心B水位/资格/完整策略/Push仍缺。PM10独占contracts/traffic/snapshot.go与B账本，PM09同DTO搬运；node两total非用户上下行，逐行UpdatedAt不证明在线/freshness/原子批次；空node/[]非ready或确认零用量，旧累计/解绑行保留。F11按nodeID+ClientID lifetime水位只计新增，不raw-reset重加；B reset保lifetime/raw/水位，迟报按中心收到时间计新周期。A/B repository和2010/2011、Frozen/typedRevision/C10-F08/纯Bundle已交付，不重做；完整资格不能空策略/全放行。

严格保全/home/capi/.codex/worktrees/c002/xui及锁、六refs/pm17-preserve、旧branches、/tmp/xui-pm17-f21-preservation/old-stack.bundle。c002曾缺失后恢复；本任核目录/锁/trackedclean/六refs/bundle，未重做全字节校验。禁止广泛prune或旧stack merge/rebase/delete。远端三个旧PM17没有Open PR也明确保全；其余fresh核活动PR/owner，不当孤儿。Dependabot#1362等有Open PR保留。

完整读已启用ZCODE_COLLABORATION；自然调度/等待/收口fresh核公开返回与相关Reserve并交owner验收，回执published或none具体原因，不专门找活、不宣称后台实时通知。本轮证书安装和下一读侧均主线必需不可投；#287只补既有Reference列表无新manifest ID，#288无新Dashboard/Nodes/Task DTO或独立语料价值，#289无brief，#292无formatter/version。无待接回结果，后继仍fresh核。

继承实现覆盖561/1571点35.7%、205/534项38.4%，本片+1项/3点；不是端到端完成率。全局文档最终回执与本包在创建继任前完成，此后本任仅核验继任实际启动，不再编辑/调度。你先fresh接管报告，再确认本任latest turn自然completed/error=null、无活动工作后归档；不能在本任等你启动时归档。本任assigned e1dd无保全要求，归档后fresh clean/detached可回收，c002严禁回收。把自己的接管和前任归档沿自己的唯一全局Issue/branch/PR持久化。
</input>
</codex_delegation>
```

## fresh接管与前任自然收口

2026-09-20 本任 `01a0bf0d-9250-7f11-9429-96f8ab6f6a81` 在 App assigned2997 fresh接管，实际Astra/medium、danger-full-access/never，capi自有HOME/CODEX_HOME及gh/sudo已核。fetch后HEAD/main/origin/main同为47d87c3b。完整原文与证据见[证书快照接管专题](2026-09-20_USER_CERT_SNAPSHOT_TAKEOVER.md)，唯一全局链[#1371](https://github.com/wcyws/xui/issues/1371)。

先报告接管，再确认前任01a0bef3 latest01a0bef3-1ccf-7ad2-b246-ffeda954ec05自然completed/error=null且无活动工作，原生归档并列表回核；clean/detached e1dd定向回收。c002及锁、六preservation refs、旧stack/bundle继续保全；没有广泛prune或重做全字节校验。

PM12正式任务 `01a0bf0f-4c9a-74d2-8a29-72f6cdf8b004` 已在assigned a047实际启动，Astra/medium、danger-full-access/never；负责N09-F07读取真实F05生产的同库Meta与指定PEM，域名/到期取DNSNames/NotAfter及最近持久install结果。PM12永久拥有cert类型，并是本片唯一catalog集成者：两合同载体只同步F07签名/input/output/state/error，保持原Get边及534项。具体Go合同由PM实读Reference/provider后自主冻结；无新repository/migration/shared或PM09实现。PM12 README旧“只有restart leaf”由其自然intake修正。

N09-F05 [#1370](https://github.com/wcyws/xui/pull/1370)已合并9904ca47，[最终包](https://github.com/wcyws/xui/issues/1030#issuecomment-5750140819)与[独立验收](https://github.com/wcyws/xui/pull/1370#issuecomment-5750128182)齐全，不恢复旧Role或重做安装。后继PM09 N10-F05直接消费同DTO/error，再后续N10-F06外层，分别推进。缺记录与真实文件/DB失败区分；旧安装成功不证明当前可读、签发/续签/Core加载或ready。Supervisor保持轻量，只核高层证据和生命周期，不实施或终验产品。

完整读取[前任最终回执](https://github.com/wcyws/xui/issues/1367#issuecomment-5750168644)、临时交接包和[证书安装专题](2026-09-20_USER_CERT_INSTALL_TAKEOVER.md)、[定向Review](https://github.com/wcyws/xui/issues/1363#issuecomment-5749962665)。临时包与GitHub正文逐字比较只差末尾换行；#1368/#1370真实MERGED。Review是依赖/owner判断，F05建议已落实，不再派遣。

## 本片范围和文档责任

唯一全局分支`codex/supervisor-cert-snapshot-1371`，允许六份全局文档；产品与领域文档由PM12自己的唯一Function链交付。F07产品允许现有cert包新增get_certificate_snapshot.go/test及必要certificate_snapshot.go；PM12 README/F07task和两catalog中F07字段，不修改既有F05/F06产品、其他Function合同、shared、migration或PM09。PM创建并管理Worker，Supervisor只收短包。

最小证明须消费真实F05生产的同库记录和文件，核当前证书DNSNames/NotAfter、最近结果、缺记录、真实文件/DB错误、只读与reopen。不预填JSON假producer，不做全仓矩阵或声称生产CA/完整ACME/重载/Agent已接通。Reference沿Review已登记的acme.sh/lego，具体实现由PM实读后自主冻结。

Zcode：none。公开协议完整已读，本片是主线必需provider不可投。四Reserve本次没有新manifest ID、已验收Dashboard/Nodes/Task DTO独立语料价值、PM16brief或formatter/version触发；自然节点再fresh核返回并交owner验收，不宣称后台通知。

## PM12实际启动证据

PM启动短包确认assigned a047，rollout实核Astra/medium、danger-full-access/never，自有capi环境与gh/sudo；启动链、点名历史及Reference/provider调查在原任务内完成。latest turn01a0bf0f-4e89-7202-b341-d9c3351c0835已inProgress/error=null，非排队回执。PM自行冻结、创建并管理唯一Worker；领域文档由其完成。

调度前fresh核35个Open PR及远端heads：只有公开协议docs-mirror和三个明确保全的PM17旧分支没有Open PR，保留；其余head有对应Open PR，不当孤儿。旧本地分支/工作区不做广泛回收。

PM12已冻结唯一[Function #1373](https://github.com/wcyws/xui/issues/1373)，分支`codex/pm12-n09-f07-certificate-snapshot`、冻结d383428e；其短包确认唯一Worker已实际启动于898b，真实Luna/max、完全访问/never，由PM管理。合同为同库一次Meta读取、明确PEM/fullchain解析、按profile排序的同一CertificateSnapshot列表；无记录为空列表，Meta/decode/file/parse失败nil+typed cause。具体实现和终验仍交PM。Zcode四Reserve的none回执与本任fresh事实一致，无需用户产品裁决。

## N09-F07交付与自然收口

PM12 N09-F07 [#1374](https://github.com/wcyws/xui/pull/1374)已合并3b74fa3f，#1373 CLOSED；[最终包](https://github.com/wcyws/xui/issues/1030#issuecomment-5750283006)与[独立验收](https://github.com/wcyws/xui/pull/1374#issuecomment-5750256702)完整。一次同库Meta及关联PEM/fullchain读取返回PM12的CertificateSnapshot列表，域名/到期取当前leaf，LastResult保留最近持久事实；无记录非nil空，真实失败nil+typed cause，无部分成功。七文件、534项、原调用关系不变，PM12旧restart-only措辞已修。PM与Worker均自然收口，PM已归档回核、clean/detached a047回收；共享main已ff同步。Supervisor只核高层/树/公开证据，未重跑产品终验。

正式PM09 `01a0bf22-54f6-70a3-82c1-92b26b18c1c7` 已在assigned efbb启动N10-F05证书遥测consumer，直接一次委托PM12同DTO/error；PM09是该片两catalog中F05签名/input/output/state/error唯一集成owner。产品仅metrics/certificate_snapshot.go及test、PM09 README/task；不改PM12或其他合同/shared/依赖，完整N10-F06外层/IPC/SSH/polling/Agent仍独立。PM09自然intake修正README旧F02当前状态及“证书producer尚缺”，保留真实能力/限制；实现和验收由PM负责。

fixed产品6ac18feaeac5ec298a8d15235e4c13d54008f533；Worker final9071e3deadf3bf231f09cda13339984655544d92；final f5eb37642ac21b7b5affc24e06ad3f4629557821；merge3b74fa3f121a4db971761783cbc1a8c06fd3ff6f。cert树9652a67b0de3e66c435bff2aecb570bc65823ea3一致，final/merge整树dff1c228086bacf03aadff6eb2ef496ea3aa89d8一致。PM独立六项PASS0.099s、一overlayPASS0.017s，无SKIP；真实F05安装产生来源、拒写后的当前PEM与旧结果区分、只读/reopen、文件和SQLite cause，完整复现源码见公开验收。无CA/DNS/生产安装或完整ACME/Core ready证明。

PM latest01a0bf0f-4e89-7202-b341-d9c3351c0835自然completed/error=null且最终包完整后归档并archived list回核；a047 clean/detached回收。Worker由PM自然归档回核，898b及唯一产品分支/精确tracking ref回收。GitHub REST合并502/in-progress且fresh确认未合并后，PM用正常双父Git merge与非force push main，GitHub确认同SHA MERGED；Supervisor未执行产品merge。共享main由Supervisor正常ff同步。

本片+1项/3点，继承覆盖564/1571点、206/534项；不是端到端完成率。Zcode fresh none：主线依赖不可投，四Reserve无新Reference ID/UI DTO独立语料/brief/formatter触发。

## PM09正式接续

PM09 `01a0bf22-54f6-70a3-82c1-92b26b18c1c7` 在efbb实际启动，rollout实核Astra/medium、danger-full-access/never，自有capi HOME/CODEX_HOME/gh/sudo。fetch基线3b74fa3f。唯一[Function #1375](https://github.com/wcyws/xui/issues/1375)、分支`codex/pm09-n10-f05-certificate-snapshot`，冻结task3e8d758b，领域tracking #805已同步。PM只实现一次F07同DTO/error委托，保留未接外层/生产Agent边界；其短包确认正式Worker已materialize，实际模型/权限启动验收及完整生命周期由PM完成。

全局main STATUS尚为前任副本，本任唯一#1372已同步F07交付及F05消费在途，最终合并后进入main；不是重复派遣依据。PM09的Zcode none回执与本任fresh Reserve事实一致。

## 自然收口边界

本任接管与两条证书链协调资料累积后停止新增派遣，已交付F07，继续等待已派PM09完成F05并自然最终返回；不催促或中断。之后fresh持久化本任全局链并按默认规则自动接续，不把当前冻结传给继任。

## N10-F05交付与最终自然收口

N10-F05 [#1376](https://github.com/wcyws/xui/pull/1376)已合并db93e933，#1375 CLOSED；[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5750368332)及[独立验收](https://github.com/wcyws/xui/pull/1376#issuecomment-5750347263)完整。`NewCertificateSnapshotCollector(provider).CollectCertificateSnapshot()`一次调用F07，返回同一`[]cert.CertificateSnapshot,error`，不复制/包装/扫描或推断ready。PM在自己assigned efbb独立2项PASS0.018s无SKIP，真实F05→生产Node SQLite/Meta→F07→collector、原切片/error身份、只读/reopen与真实文件/DB cause。六文件、两catalog仅F05五字段及534项/原调用边；PM09旧当前状态/producer缺失措辞已修。

fixed实现4aba2b8cc59cebc1094445626c5879910483dfbe；Worker final442a8f42c2a866d8da9d5d5dc9c6ed41b3f5ae38；final9a8665bc575013ac66e8de63bd24576372b72b91；mergedb93e933b31cc0e8f582ea2a681167469f3a174a。三处metrics树fde95b6a8a7667bde6fddd2f02b6a5ccaeb6cf69一致，final/merge整树060de3c3228a9344949bb1ac1aa319dedac47208一致。PM独立命令和两项真实来源/原样委托证明见公开验收；无CA/DNS/生产安装、全仓矩阵或F06/传输/Agent证明，无产品finding/返修。

Worker latest01a0bf24-91c2-7561-ac36-bdcacaf119a6自然completed/error=null，由PM归档回核并定向回收9c4e/唯一分支及tracking ref。PM latest01a0bf22-570c-7bc0-bead-ebc60d83838b自然completed/error=null且完整包返回后，由Supervisor归档并列表回核；clean/detached efbb及非保全ignored Reference/Serena缓存定向回收。共享main已正常ff同步db93e933，c002等保全不动。两条链没有待返回/待验收/返修/恢复Role。

Supervisor只核高层/树与持久证据，没有产品终验。

本任接管和两条证书链协调资料累积后停止新增派遣，现已等待全部已派Role自然返回；完成唯一全局#1371/#1372后按默认规则自动创建并核验继任实际启动，再自然结束。继任先报告接管，再确认本任自然completed/error=null且无活动工作后归档；2997无保全要求，归档后fresh clean/detached可回收，c002严禁回收。

下一自然候选是PM09 N10-F06外层：已交付F01/F02/F03/F04/F05可供组合，具体DTO/段duration/error与实际依赖仍须fresh核current/catalog/provider及Reference后由owner冻结，不把现有中心三字段readiness Snapshot当完整Node快照或随意扩shared。只有真实跨PM/架构/ownership冲突才定向Review。N10-F07/IPC/SSH/polling/生产Agent、完整ACME/重载/限制/中心B账本仍独立，不能把collector交付当整链ready。继任持续主线，不继承本任冻结、不因接管立即再交接。

本轮净增2项/6点，继承实现覆盖567/1571点（36.1%）、207/534项（38.8%）；不是端到端完成率。Zcode收口none，四Reserve无新增Reference ID/UI DTO独立语料/brief/formatter触发；返回仍按自然节点fresh查，不声称后台通知。
