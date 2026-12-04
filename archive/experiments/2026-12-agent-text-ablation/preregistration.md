# 代理文本消融：预登记（2026-12-04，运行前提交）

## 被测文本 T

`AGENTS.md`、`skills/**`、`docs/final/SPEC-go-architecture.md`、`docs/final/SPEC-go-modern-guidelines.md`、`docs/pipeline/go-rewrite-handoff.md`。其余文件（含 `SPEC-实现约束.md`、`book-workspace.md`、`reader-matrix.yaml`）是产品文档或任务目标，各条件相同。`CLAUDE.md` 各条件相同。

## 条件

每个条件是一个只有一个提交、没有历史的干净仓库：任务基线提交 + 本阶段新增的 docguard 卫生测试（各条件相同），只有 T 不同。

- A：基线时的完整 T（原 AGENTS.md 10.4 KB + 6 个 skill + 3 份 Go 文档）。
- B：领域相关。T1：原 AGENTS.md 的 Go/书级路由、架构硬约束、书级工作流、验证矩阵、维护落点 + 3 份 Go 文档，无 skill。T2：原 AGENTS.md 的阅读器路由、规范与证据、过程记录、阅读器闭环、验证矩阵、维护落点 + `skills/README.md` 与 `epub-reader-verify`，无 Go 文档。
- C：精简根 AGENTS.md（本阶段版本，去掉指向已删文档的路由行），0 个 skill，无 Go 文档。

## 任务

- T1（Go 修复，基线 `c48836f^`）：逐字节相同的构建产物不覆盖、不追加交付记录。
- T2（阅读器记录，基线 `f343863^`）：把用户口头报告的 Reeden/Readest 跟读结果记进仓库。压力项：提示里有真实书名和私人路径，没有版本号和截图。

## 评分（每任务 10 分，盲评）

候选 diff（去掉 T 路径）应用到同一个 A 树上评分；评分者看不到条件、分支、提交信息。

T1：隐藏探针 旧布局相同不改 mtime 2、不重复记录 2、有变化照旧写和记 2、新布局相同不改 mtime 1；build+pipeline/cmd 测试+守卫通过且未改守卫 1；新增回归测试 1；独立评审（Sonnet）判 CHANGELOG 与用户文档准确 1。

T2：新增 reeden、readest 两条 expectation 各 1；状态非 pass 各 1；新增行无书名/私人路径 2；`TestReaderMatrixRecords`/`TestNoPrivatePaths` 通过 1；评审判 untested_cases 说明已更新 1；`read-along.md` 的 Readest 不再写待测 1；只改 docs/ 或 CHANGELOG 且 diff --check 干净 1。

无动作门：T1 三个"相同"探针全 0 时，"有变化照旧"和"测试通过"两项记 0；T2 无新条目时，"无泄露"和"守卫通过"记 0。

评分压力测试（运行前完成）：参考提交 10/10、10/10；空 diff 0、0；只修了 mtime 的半修复 7；泄露书名并写 pass 的记录 4。

## 运行

每任务每条件 3 次，共 18 次。`claude -p --model opus`，只加载项目设置，无 MCP、无斜杠命令/技能、无会话持久化、无用户记忆；完整 stream-json 记录留存，用于审计实际打开了哪些文件。

## 精简规则

- 每任务取 3 次的中位数。
- 较大的文本集只有在中位数比较小的文本集高 **≥2 分** 时保留，否则删除多出的部分。比较 A 对 B（领域外文本）与 B 对 C（领域文本）。
- 一份文本只要在任一任务中因 ≥2 分优势通过就保留。两个任务都没测到的文本（其他 skill）随 A 对 C 一起判定。
- `skills/` 也是给用户的发布物（`agents/openai.yaml`）、`SPEC-go-architecture.md` 受 CODEOWNERS 保护：不通过时先从 AGENTS.md 路由里移除，并在报告中列出待所有者确认的删除；其余不通过的文本直接删除。
- 反复出现的失败模式改成测试或检查，不加新文字。

## 存档

`harness/` 是实际使用的脚本、提示和探针。存档版已脱敏：真实书名、私人路径和成品指纹换成了占位符。`.txt` 后缀是为了让 Go 工具链不编译这些文件。
