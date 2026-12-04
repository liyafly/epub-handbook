# SPEC-Go 现代编程指南（Go 1.27）

> 本文件是 Go 实现的编程风格与 API 选择指南，不取代架构、安全、契约或用户授权。

## §0 优先级与适用边界

现代化的目的，是让新代码更清楚、更容易验证、更少分配；不是为了把所有旧写法批量替换一遍。发生冲突时按以下顺序裁决，序号越小优先级越高：

1. 用户对正文、元数据、文件结构和输出的明确授权，以及 DRM、路径和输入安全边界。
2. [`SPEC-go-architecture.md`](SPEC-go-architecture.md) 的依赖方向、十条不变式、单次落盘、`archguard` 和任务模板。尤其是字节透传、禁止整文档序列化、红线闭包和报告 schema。
3. EPUB 正文不变 gate、`text` / `metadata` / `spine` / `anchors` / `cover` / `drm` 红线，以及 lossless byte-range edit 约束。
4. `contracts/` 与 `contracts/schemas/` 的机器契约和已有 JSON/退出码行为。对外 wire 行为优先于内部类型的漂亮写法。
5. 本文件的现代 Go 规则和工程建议。

因此，某条现代规则若会改变 EPUB 字节、文本哈希、资源顺序、JSON 信封、字段存在性、错误/退出码或公开 API，必须暂停机械改写；记录理由，补 golden、schema、红线或兼容性测试后再决定。架构守卫失败时改实现，不改 `internal/archguard/`。


## §1 机器门禁

上游 [JetBrains/go-modern-guidelines](https://github.com/JetBrains/go-modern-guidelines) 中有 modernizer 的规则由 `go fix` 执行：CI 与 pre-commit 要求 `go fix -diff ./...` 为空，有差异就运行 `go fix` 后提交。没有 modernizer 的条件规则（如 `generic_methods`）按下文 §4–§6 判断，不批量改旧代码。

## §4 JSON、API 与 wire compatibility 边界

本项目的 JSON 不是内部日志，而是 agent、CLI、测试、契约和未来 GUI 之间的机器接口；EPUB 中的 OPF、XHTML、CSS 和 ZIP entry 字节同样是 wire 数据。下列边界独立于风格表，优先级高于 `json_v2`、`json_omitzero`、`stdlib_uuid`、`http_servemux_patterns` 和 `generic_methods` 的便利性。

### 4.1 `encoding/json` 与 `encoding/json/v2`

- 当前已有 `encoding/json` 的 producer/consumer（包括 `cmd/epub`、`internal/pipeline`、`internal/report`、契约读取和测试）保持不变，除非任务明确授权迁移。一个能编译的 import 替换仍可能改变 wire 行为。
- 新 JSON 代码在目标 toolchain 确实提供 v2 且契约允许时，才评估 `encoding/json/v2`。v2 会拒绝非法 UTF-8 和重复对象名，nil slice/map 默认编码为空数组/对象，并对无效 JSON 相关 Go 类型更严格；这些都可能让旧消费者、输入 fixture 或 golden 发生变化。
- 显式迁移必须先盘点 producer、consumer、schema、退出码和 fixture；先以 v1 兼容选项（上游建议的 `jsonv1.DefaultOptionsV1()`）保持旧 wire 形状，再逐项移除或覆盖选项。后写的选项优先，但每一项都要说明原因。
- 迁移 gate 至少包含：既有输出的逐字节 golden、旧输入的接受/拒绝矩阵、schema 校验、无效 UTF-8/重复 key/nil 容器样本、报告退出码和 CLI 调用方检查；必要时提供双读/双写过渡期。没有这些证据不得把 v1 全仓替换为 v2。
- `internal/report` 仍是对外 JSON 的唯一构造处；正式输出遵守 `contracts/schemas/v2/envelope.schema.json`，迁移期的 v1/legacy 形状按架构 SPEC 保留，不在 capability 内私自发明信封。

### 4.2 `json_omitzero` 与 tag 语义

`omitempty` 与 `omitzero` 不是同义词。`false`、`0`、零 struct、零 time 是否省略，会影响字段是否存在；空字符串、空 slice/map 是否省略，又是另一种 JSON 语义。新增或修改 tag 前先写出“零值、空值、缺失”的契约表，再更新 schema、序列化 golden 和反序列化兼容测试。禁止全仓正则替换 `omitempty`。

### 4.3 UUID

标准库 UUID 规则只针对新代码的依赖和实现选择，不授权更换既有 UUID 库、生成算法或格式。迁移时必须锁定：解析可接受的文本形式、生成版本、`urn:uuid:` 前缀、大小写/连字符、JSON 编码、OPF `dc:identifier` 和任何报告字段。用真实 OPF/XHTML fixture 与 JSON golden 验证；正文、元数据和 entry 字节差异仍受 redline gate 约束。

### 4.4 Generic methods

`generic_methods` 可能改变类型的方法集、方法表达式、接口满足关系、导出 API 和调用点。只有当操作确实属于 receiver 且目标 Go toolchain 编译确认时才采用；包级 helper 若可用于多个不相关类型则保留。迁移公共 API 时先加调用点编译测试和 API/golden 记录，不能因为“更现代”就改变 capability 契约或跨包依赖方向。

### 4.5 `net/http.ServeMux`

method-aware pattern、命名 wildcard 和 `PathValue` 会改变路由匹配、冲突优先级、方法限制、尾斜杠处理和参数提取。它只适用于新 handler 或获得明确迁移授权的 handler。迁移前后用表格覆盖 HTTP method × path × expected status × wildcard values，并测试未匹配路径和错误 envelope；不要把路由升级混入 EPUB capability 的无关重构。

### 4.6 JSON/EPUB golden 的分层

内部结构可采用现代集合/错误/字符串 API，只要不改变可观察结果；一旦结果进入下列边界，必须 golden：

- `contracts/schemas/v1` / `v2` 的字段、tag、缺失与 null/empty 差异；
- report 的 `schemaVersion`、`status`、`facts`、`findings`、`events`、`nextCommands` 与退出码；
- OPF metadata、spine、nav/NCX、anchors、cover、DRM 标记、XHTML/CSS byte ranges；
- UUID、URL、外部工具输出和 HTTP 路由结果。

map 和并发结果不得凭迭代时序进入输出。需要稳定列表时先明确排序键并使用 `slices.Sorted` 或等价的确定性排序；“JSON 恰好能解析”不能代替字节级或 schema 级兼容证据。

## §5 本项目 Go 工程规则

### 5.1 Context 必须贯穿

- 对外命令、pipeline、capability、扫描大文件和外部 provider 的可取消入口，统一把 `context.Context` 作为第一个参数；与架构模板一致使用 `Run(ctx context.Context, b *book.Book, p Params)`。
- 调用链把同一个 context 继续向下传递；不要在库代码中用 `context.Background()` 或 `TODO()` 覆盖调用者的取消、deadline 和 cause，也不要把 context 存进长期结构体。
- 在 stage 边界、ZIP entry 读取/扫描循环、网络或 provider 调用前后检查 `ctx.Err()`；取消应停止后续 stage，且不能留下半成品 EPUB 或误报成功报告。
- 测试中需要绑定测试生命周期时用 `t.Context()`；需要区分取消原因时再使用 `WithCancelCause` / `WithTimeoutCause`，不要把 context error 当作唯一业务错误。

### 5.2 外部进程边界

所有外部进程只能由 `internal/extern` 负责，capability 不得 import `os/exec`。每次调用：

- 使用 `exec.CommandContext(ctx, path, args...)`，参数逐项传入，不拼 shell 命令；尊重取消和 deadline。
- 对 stdout、stderr、输入文件和进程运行时间设上限，避免 `io.ReadAll` 把无界 provider 输出读入内存；工具缺失返回明确 `ErrToolMissing`，由调用方决定跳过或失败。
- 校验 executable 路径、工作目录和输入路径；不要把用户提供的 EPUB 路径拼进 shell 或日志中的可执行文本。
- provider 失败要带上工具名、stage 和可诊断摘要并用 `%w` 包装根因；不因第三方进程异常 panic，也不把未验证输出写入最终 EPUB。

### 5.3 Deterministic outputs

重复输入、相同参数和相同 provider 版本应产生可比较的报告和尽可能稳定的 EPUB：

- 不直接依赖 map、并发完成次序、文件系统遍历顺序、当前时间或随机 UUID 生成报告字段、manifest/spine 顺序或 golden 内容。
- 从 map 产生列表时显式排序；并发任务收集后按稳定 key 汇总。排序如果影响原输入的有意义顺序，先把“保留输入顺序”写成契约，而不是盲目排序。
- 时间、临时路径、随机值只在契约明确要求时产生，并在测试中注入 clock/ID source 或从比较中剥离；不得污染正文不变 gate。
- ZIP 透传、压缩方法、entry 顺序和元数据的变化必须符合 `SPEC-go-architecture.md` 的字节透传规则；“看起来一样”不等于允许改写。

### 5.4 Bounded I/O 与 lossless 编辑

- 用户提供的 ZIP entry、路径、XML/CSS 片段、provider stdout/stderr 都是不可信输入。对 entry 数量、单个 entry 大小、解压膨胀量、路径长度和累计内存设置边界，采用分块或带上限 reader；超限返回可判断错误。
- `internal/scan/*` 只扫描并产出 `[]editset.Edit{Offset, Length, Replacement}`，不构造整文档 DOM 往返，不导出 `Marshal` / `Serialize` / `Render` 等整文档输出。
- 未命中的 entry 使用 `zip.Writer.Copy`/raw 透传；不要为了套用现代 API 先解压、重序列化、重排或改变实体、命名空间、DOCTYPE、空白和编码。
- 解析失败、短读、越界 offset、编辑冲突和不可信路径都返回错误；先校验再创建 `Edit`，禁止靠 panic 表示用户输入无效。

### 5.5 事务写盘与单次输出

- 单输出 capability 的一次 pipeline 运行只写一次最终 EPUB；`split` 等契约明确声明的多输出 capability 必须先在内存中完成全部投影与逐产物验证，再把整组产物作为一个目录事务提交。中间 stage 只传递 `book.Book`、editset 和 report，不暴露半成品。
- 由 `internal/zipfs` 建立同目录临时输出，成功完成并校验后再原子 rename 到明确 output path；失败时关闭并清理临时文件，不能让调用者看到伪成功或半成品。临时文件不是可被下一个 stage 消费的中间 EPUB。
- 不在输入原件上写入，不把用户唯一底本当作输出；输出路径必须经过参数校验且不能无意覆盖输入。
- 只有架构许可的磁盘边界（`internal/zipfs`、`internal/extern`）写文件；report 和 capability 不自行 `os.Create`/`os.WriteFile`。
- 写盘前后记录输入/输出 SHA-256、entry 透传/编辑事实和错误状态；报告成功只在 rename 与必要 redline/schema 检查完成后返回。

### 5.6 Error wrapping、退出码与 panic 边界

- 每一层给错误加上下文（capability、stage、entry/path、操作），保留根因：`fmt.Errorf("read %s: %w", name, err)`。调用者用 `errors.Is` 判断 sentinel，用 `errors.AsType` 或 `errors.As` 判断类型。
- 多个相互独立的错误可用 `errors.Join`，但对外 findings 必须稳定排序、明确 level/id，并遵守统一 envelope。
- 用户输入、损坏 ZIP、非法 XML/CSS/JSON、缺文件、超限和 provider 输出都走返回 error；不要 `panic`。只对不可恢复的程序员不变量使用极窄的初始化断言，并且不得成为用户输入路径。
- 退出码保持架构契约：0 为无 error finding 的成功，1 为失败或 error finding，2 为 `approval-required`，3 为用法错误。现代 error API 不得静默改变这些含义。

### 5.7 测试、fuzz 与 benchmark

- 新行为以表驱动单测、最小 fixture 和 golden 覆盖；对 JSON/CLI 用精确字节和 schema 双重断言，对 EPUB 用文本块哈希、redline、entry CRC/压缩属性和必要的人工 diff 证据。
- 对 ZIP 路径穿越、entry 截断/膨胀、XHTML/CSS 边界、UTF-8、JSON 重复 key/nil 容器、offset edit 冲突和取消路径添加 fuzz；fuzz target 必须有时间/内存边界，不把任意输入写到仓库或覆盖原件。
- 性能敏感路径使用 benchmark；主循环用 `b.Loop()`，fixture 构造不计入被测区段，记录分配和大 EPUB 的 bounded I/O 行为。
- 并发代码覆盖取消、错误汇总、只运行一次和 race；输出测试连续运行两次并比较稳定字段，避免偶然通过。

## §6 常见裁决与禁止的机械重构

### 6.1 可以直接采用的情形

代码正在编辑、目标版本满足、只影响内部实现且语义不变时，通常直接采用 `any`、`range_over_int`、`strings.Cut`、`slices.Contains`、`maps.Clone`、类型化 atomics、`errors.Is`、`time.Since` 等清晰替代。仍须跑格式、测试和 archguard。

### 6.2 必须先做兼容性审阅的情形

下列操作不能以 modernize analyzer 或全局替换完成：

- `encoding/json` → `encoding/json/v2`；任何 `omitempty` → `omitzero`；
- 更换 UUID 实现或格式；
- 迁移 `ServeMux` pattern；
- 把包级泛型 helper 变成 generic method；
- 改变 `slices.Reverse`、`Sort`、`Compact`、map iterator 造成的顺序或原地突变；
- 把 `time.Tick`、`sync.Once`、错误聚合或 context cause 引入长生命周期/取消敏感路径；
- 为了“更现代”而重排 EPUB、重新压缩 ZIP、重写 JSON 字段或触碰 capability API。

遇到这些情况，先 `explain` 相关 ID，写迁移计划和 golden，再局部实施；若没有授权或证据，保持原实现并记录跳过理由。

验证命令见 `hooks/pre-commit.epub-handbook` 与 `.github/workflows/archguard.yml`。
