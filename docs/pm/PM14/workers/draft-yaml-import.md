# #2246 正常 Xray 导入完整 Draft YAML

Owner PM14-2246，直属稳定SUPERVISOR/#1403；领域tracking #1081；唯一能力Issue https://github.com/wcyws/xui/issues/2246 。本初始任务由SUP依据当前完整spec/provider比较确定，PM在首区间原位冻结，不将旧#2243/2239的区间、运行额度或accepted会话延用。

## 完整目标与本Role用户要求摘要

管理员在正常Xray明确当前已保存Node，选择完整Draft YAML文件，看到中央和本地编辑替换影响，Cancel零提交，明确导入保存完整Document，正常回读/同DB-key新Controller-browser重开后继续原编辑、Save和完整Compile。现#2243已交YAML下载与#2239 JSON导入分别复用，当前YAML读取尚未接入。

直接复用是最高优先：原C27-F06一次WithTx/GetTx→target.Version+1→C10-F03→SaveTx/readback、原HTTP/Common/REST lossless和DraftEditor action/acceptView必须优先采用，不另造SQL/validator/缓存/配置来源或通用解析框架。普通技术先完整Reference自主择优；关键业务改变或业务删除须沿PM→SUP说明，不自行决定。SUP不管理/读取/验收W，后续Worker只归PM；本段没有Worker。

源文件只提供Document，目标由当前path明确；目标当前Version+1、原CreatedAt/LastApplied保持、本次DB UpdatedAt。缺目标不初始化；不merge/默认填充，不复制源Node/身份/Binding/A-B/history，不自动Compile/Push/Task。原基础schema可保存而暂不可Compile；null/presence/typed大整数及RawMessage完整值保持，原JSON输入/错误/无query/单值1MiB等现行为不能因新格式悄悄改变。格式选择和读取技术在本次冻结明确，可作必要题内适配，但不得使用JS Number/通用float往返损失原导出能表达的值，不新加未要求的协议/Core/Binding限制。

## assigned、单写与首工作区间

capi自有HOME/CODEX_HOME/认证，gpt-6.1-sol/max、never/full，独立持久nonfork/native no-parent、无helper。assigned `/work/xui/.worktrees/pm14-draft-yaml-import-2246`；唯一branch `codex/pm14-draft-yaml-import-2246`，产品基线26f1aa8b0eb8ad399a123936170bd86a2310c1ad，启动seed另见原create request。默认Sol/max适合既有provider充分、单一格式读取/集成的明确有限判断。

```json
{
  "scope": "新唯一PM14-2246直属稳定SUPERVISOR，负责完整正常Xray Draft YAML导入能力；本首区间只完整读取适用spec及真实provider/consumer/Reference，冻结完整合同、精确未来代码/材料/文档/catalog候选路径，以及一次最不确定YAML读取到原typed Import/真实自有SQLite的接口结果。只写本题Task、PM14 README/REFERENCE_NOTES本题与自有.local，不建W/Reviewer，不产品实施/正常运行/PR/merge或远端。",
  "end_condition": "第一份完整冻结及最不确定真实接口的成功或首具体反证/依赖结果形成后，以checkpoint交直属SUP并给出已证未证、必要差异/精确允许路径与最小正常证明建议；本处理turn留具体三依据和下一接续点，由SUP独核并明确同能力下一有限段或安排唯一同任务接续。首区间不自动展开产品实现/创建W/正常Controller-browser proof或第二能力。",
  "review_triggers": "关键业务或业务删除；owner/单写/权限/暂停或已accepted重复；YAML/JSON/typed语义、精度或真实provider反证；需要新生产路径资源、读取旧私有oracle或明显扩材料/验证；原请求unknown/上下文负担或判断不可靠。立即沿PM到SUP报告，只停受影响步骤，按DELIVERY三具体依据有界接续或优先交接，不按时长或压缩机械换任。"
}
```

当前写入allowlist仅：本文件、`docs/pm/PM14/README.md` 本题current/索引、`docs/pm/PM14/REFERENCE_NOTES.md` 本题完整来源、assigned `.local/draft-yaml-import/`（含最小接口调用、普通自有输入/预先期望、来源/结果及Go缓存）。Git合同发布只本唯一分支；不得checkout共享根、改其它旧树或创建另一个替代工作区。没有产品/go.mod/go.sum/shared current/catalog写权、无W/Reviewer/产品PR/merge、无正常Controller/browser run、无SSH/VM/NAS或清理。未来精确路径由checkpoint提出，SUP按完整链判断授权。

## 唯一启动与完整必要来源

从assigned `docs/README.md` → USER_REQUIREMENTS → DELIVERY适用全文 → routes/PM_INDEX → 本PM README本题/已交JSON-YAML边界。首次通信/创建/管理/等待/close等按CODEX_ROLE_WORKFLOW动作取完整适用章节，发布前GITHUB。STATUS只本题限制和保全，不递归旧handoff、全部PM或已accepted验收历史。

完整读PRODUCT产品定义/P0功能/高级配置与用户身份/中心保存与节点应用及本题独立traffic状态；ARCH总体、依赖方向、单一配置生成路径中2239/2243完整语义单元；catalog完整C27-F06/C10-F03/C01-F02/F21/F22及C02-F01/C29-F04本题完整语义与API import单元，按catalog导航核CSV/MD字段和实际owner，不能用搜索命中代正文。

原合同 `docs/pm/PM14/workers/draft-json-import.md` 的完整目标/输入/metadata/nullable/provider/HTTP/正常页面/最小材料和PM证明单元，`docs/pm/PM17/workers/c10-f03-replace-draft.md` 完整适用合同。#2239/#2243证明仅按未变版本复用；旧任务的已耗次数和私有输入不变成本题权限/预期。

真实provider完整源：`internal/controller/backup/draft_import.go`、`draft_export.go`/`draft_export_yaml.go`（新输入可由当前F05生成）；`internal/controller/drafts/{types,document,replace,patch,preview}.go`及其实际typed依赖；`internal/controller/store/drafts/{repository,get,save}.go`的完整编码/读写和原transactor。HTTP `recovery/draft_import.go`、common/decode.go及app/controller.go与httpapi/router.go本题装配完整单位。consumer `web/src/features/xray/DraftImport.tsx`、`web/src/pages/XrayPage.tsx`完整DraftWorkspace/ApiDraftEditor/DraftEditor及实际后续控件入口；ApiClient/types/restApiClient的完整import/draftRequest/目标校验、nullable消费者及原错误/来源隔离。新格式应落原typed源，不新造UI/DB模型。

SUP选择及fresh比较：`/work/xui/.local/supervisor-independent-capability-20261106/sup4062-capability-decision.md`，首原生request/result同根pm2246-*。完整来源不得只读本摘要。

## 最不确定接口、Reference和最小完成证据

先完整定向读REFERENCE及实际成熟源码；已有Xray fixed5ca6f4b7d4dc20a881d4330e498892697627ec0c / fresh1c8bf4067b881e5f21442882013d0617e4d5dc6d 的DecodeYAMLConfig/LoadYAMLConfig相同，ghodss/yaml fixed=current d8423dcdf3440d0a5baffc6f90a11e4128545620。SUP只读源码核YAML→Go值→JSON→typed路径，没有执行或证明raw数值保真。公开源在SUP `sup4060-successor-native/reference/`，仅此来源组可取；不要展开旧PM.local。当前yaml.v3 v3.0.1已在产品，定向比较适用成熟路径后选择；保source/license与必要差异，不能把读参考当免用现provider，也不能盲采用造成精度/字符串损失的路径。

本首段只运行自有local最小接口：事前写自己的完整普通literal输入与期望，实际YAML读取→现typed JSON解码→原ImportNodeDraft/真实新SQLite→完整回读。以当前已交F05能给出的完整YAML/现JSON持久语义为必要参考；输入及预期不从候选输出回造。覆盖本次关键typed整数/raw数字/string/null/presence及目标metadata规则，用最少足够案例，不新建全产品实验室。原件包含命令、source/版本、完整结果/限制、实际provider调用和状态差量。首失败或差异准确保留并checkpoint，不自动扩大反复试验/修改期望。接口成立不等于UI或完整产品已实现。

首完整checkpoint还须给：完整冻结的正常用户行为、格式选择/HTTP/错误与JSON兼容、全调用消费、精确未来代码/测试材料/文档/catalog字段allowlist、真实运行条件/最小W可运行材料，以及PM派前独立不同完整输入和亲验安排。后续正常证明需真实嵌入SPA YAML文件取消/确认/保存→同DB-key新PID/browser回读→原编辑Save/完整Compile和独立状态保全；优先复用公开JSON import材料结构，普通输入自造，原生polling用本地隔离避免SSH，无需VM/NAS。当前仅冻结安排，不执行正常流程。

PM只以status/checkpoint报告，不以delivered冒全能力完成。首报告确认实际环境/seed/本任三区间与native persistent/no-parent；首完整checkpoint报告已证/未证/首反证、准确源和路径、三具体续任或交接依据，随后等SUP明确下一有限段，不因checkpoint发出自动产品实施。消息箱只用role-mailbox，直属稳定Role为SUPERVISOR；本PM标识PM14-2246，初始SUP绑定01a1b85a-4814-7523-a786-feea0ad99b73，不私发旧thread。

## 保全、文档与接续

旧PM/W/三个Reviewer均accepted，不唤醒或读其未提交；原PM私有504/input/expected/DB/key/oracle及脚本不读改跑。新public P2 master可读不跑，本题不需要读；#2232/mask暂停，禁止重试/改名/seam.py绕行。全部旧新树refs/cache/失败/private seals和消息原址保全，custody不授清理。共享根clean detached26f1aa8、localmain e0b017ee、旧2237ref d1496d10不动。

本Task/PM14 current/Reference原位整理，精确版本在原#2246/tracking#1081交付；跨owner事实或未来共享文档由SUP授权后同唯一产品PR更新，不先写未来accepted/merge。首次合同/接口结果到界交SUP，SUP负责在处理turn独核并实际有界接续或唯一同任务交接；持续能力目标不以单接口结束。
