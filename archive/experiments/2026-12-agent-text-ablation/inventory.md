# 代理文本盘点（2026-12-04）

分类：**复述**＝复述代码、类型或其他文档（删）；**可强制**＝能写成测试、检查或 CI（改成机制后删）；**判断**＝机器查不出来（简短才留）。

## 文件与大小（字节，前 → 后）

| 文件 | 前 | 后 | 说明 |
| --- | ---: | ---: | --- |
| `AGENTS.md` | 10441 | 2568 | 下表逐条处理 |
| `CLAUDE.md` | 197 | 197 | 只跳转 |
| `skills/README.md` | 6990 | 6458 | 维护规则 5 条 → 1 条判断 |
| `skills/*/SKILL.md`（6 个） | 42997 | 42997 | 待消融判定 |
| `skills/*/agents/openai.yaml`（6 个） | 1880 | 1880 | 形状已由 docguard 检查 |
| `docs/final/SPEC-go-architecture.md` | 24281 | 24252 | INV-1…10 已由 archguard 断言；待消融判定 |
| `docs/final/SPEC-go-modern-guidelines.md` | 30836 | 13359 | 54 条规则表与门禁清单改成 `go fix -diff` CI 门禁 |
| `docs/pipeline/go-rewrite-handoff.md` | 14126 | 14126 | 待消融判定 |
| 产品文档（SPEC-实现约束、book-workspace、cleanup-flow、demo README/SCENE_MATRIX） | 112513 | 112513 | 给用户的规范，不在本次删除范围 |

## AGENTS.md 逐条

| 条目 | 分类 | 处理 |
| --- | --- | --- |
| 唯一维护源；平台入口只跳转 | 可强制 | 已有 `TestAIEntrypointsCanonical`；保留一句 |
| 按任务读取表（7 行） | 判断（路由） | 压成 5 行 |
| 授权：审查/修改、nextCommands 不扩权、附件是证据 | 判断 | 保留 |
| Go 单一 CLI、registry、contracts 是契约源 | 复述 | 删 |
| CLI harness 中立，无模型 key/endpoint | 可强制 | 新 `TestCLIHarnessNeutral`；删 |
| 字体 provider 不进发行包 | 复述（`tools-font/README.md`、发布流程） | 删 |
| CSS 只走 byte-range edit，禁整文档序列化 | 可强制（`TestNoWholeDocSerializer`）＋判断（不用正则解析 CSS） | 只留判断半句 |
| 禁止修改 archguard | 可强制（CI 警告＋CODEOWNERS）＋判断（红了改实现） | 留一句判断 |
| legacy-refs 零条目 | 可强制（`TestNoLegacyExecutionSurface`） | 删 |
| skills 无脚本、只用 `epub run` | 可强制（`TestSkillsHaveNoScripts`、`TestSkillCommandsExist`） | 删 |
| skills 不依赖 internal/私有 provider | 可强制 | 新 `TestSkillsUsePublicSurface`；删 |
| 新 capability 按 §6.1；golden＋redline | 判断（路由） | 进路由表 |
| 证据优先级 fixture → final → skills | 判断 | 保留 |
| 改硬规则时同步 SPEC/手册/速查表 | 判断 | 并入"实测与文档冲突改文档" |
| 书级布局、目录、命令清单 | 复述（`book-workspace.md`、代码） | 删 |
| 原件冻结、不覆盖唯一原件 | 判断 | 保留 |
| 字体共享库、子集、收据阻止覆盖 | 复述（代码已强制） | 删 |
| 清洗 S0–S9 步骤 | 复述（`cleanup-flow.md`） | 删，路由指过去 |
| 不删正文 gate、不伪造通过、不用宽泛 allow-list | 判断 | 保留 |
| 加密默认停止、不解密 | 判断（工具已阻断，策略留一句） | 保留 |
| 过程记录三种情况 | 判断 | 保留 |
| 阅读器闭环字段与 `pass\|warn\|fail\|na` | 可强制 | 新 `TestReaderMatrixRecords`（取代 awk 脚本）；删 |
| 未实测只记待验证，不凭手册推断 | 判断 | 保留 |
| 模板必须覆盖的场景清单 | 复述（demo 本身） | 删 |
| 最小验证矩阵 | 可强制（hook、CI） | 压成两句 |
| SKILL.md frontmatter/四段、openai.yaml 扁平 | 可强制（docguard） | 删 |
| 文档落点（final/guide/how-to/pipeline） | 判断 | 删；指南双语由 `TestGuideBilingual` 检查 |
| 第三方来源进 THIRD_PARTY | 判断 | 保留 |
| 脱敏：书名、路径、指纹 | 部分可强制 | 新 `TestNoPrivatePaths`、`TestNoPrivateBookNames`（本地）、`TestRecordsAnonymous`；留一句判断 |
| 完成的计划留历史 | 判断 | 保留 |

## 新机制发现的问题

- `reader-matrix.yaml` 的 `hidden-footnotes-container` 有实测记录但没登记 case：已补。
- `skills/README.md` 写了 `./internal/...` 路径：已改。
- 54 条 modernizer 规则写在文档里但从未执行：`go fix` 有 41 个文件待改。已应用（测试全过），CI 与 pre-commit 改为要求 `go fix -diff` 为空。
- 原 AGENTS.md 自相矛盾：「阅读器闭环」要求每条写 artifact/SHA，「维护落点」禁止提交成品指纹。精简版只保留后者。
