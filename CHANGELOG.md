# Changelog

## Unreleased

### Changed

- 阅读器定位：通用版要在 Apple Books、Kindle、Reeden、Readest 上正常显示；多看只适配弹注和全屏图，书信配方的多看无横线变体改为按书可选。
- `epub book new` / `reader-layer` 生成的 `reader.css` 注释不再说禁止 `@media amzn-kf8`（SPEC §5.6.1 只管文白对照），改为提示只差几行的 Kindle 样式可直接写在通用 CSS 里。指南补一条：某页在某个阅读器上差别太大时，把它的样式拆成小文件，变体整份替换这个小文件，不复制大样式表。

## v0.6.0 - 2026-12-15

从零做书（`epub book new --title/--author`、`add-chapter`、起始书封面与版权页）、有声同步（EPUB3 Media Overlays，`epub book transcribe` 与 `mediaOverlay` 变体）、变体覆盖层与按变体改元数据、epub-font 子集缓存、OPF 元数据与导航审计、四个新配方、构建时的 Kindle 检查，以及整本固定版式的规则、检查与 demo。新增配方与固定版式都还没有阅读器实测；有声同步只有 Reeden、Readest 的用户观察（缺版本与截图）。见 `docs/final/reader-matrix.yaml` 的 `untested_cases`。

### Breaking

- 删除 `epub.typography.optimize`（契约、`cli.json` 参数、`internal/caps/typography`、流水线注册、测试与 golden、CI 里的预设候选步骤）。样式预设不再注入已有书，只作新书起点：`epub book new <dir> --from-preset <name>` 一次性复制进书级 CSS。已含该能力生成的 `epub-preset-<hash>-*.css` 的书，这些 CSS 归本书所有，直接编辑，不再有工具维护。本条使 capability 减一，加上新增的 `epub.media.overlay.build`，总数仍为 22；`epub.typography.english.optimize` 不受影响。内嵌资源不再打包 `templates/style-presets/*/Styles/*.css`，预设目录 catalog 只读 `preset.json`。

### Added

- 有声同步（EPUB3 Media Overlays）。新能力 `epub.media.overlay.build`：按章音频 + 词级时间轴（`contracts/schemas/v2/word-timings.schema.json`），逐句加 span、写 SMIL、OPF（`media-overlay`、`media:duration`、`media:active-class`）和高亮样式，音频原样不压缩放进包；匹配率低于 90%、缺时间轴、章节数不符时失败且不改动。capability 总数回到 22。
- `epub book transcribe`：经外部 `whisper-cli`（whisper.cpp）识别 `readAlong.audio` 里的 MP3 / M4A，缓存到状态目录 `asr/`；`book.json` 新增 `readAlong`，变体新增 `"mediaOverlay": true`（overlay 可省），构建时对它跑上面的能力，缺缓存时跳过并报 WARN。
- `readAlong.audio` 可直接指向带章节标记的单个 m4b：`transcribe` 用外部 FFmpeg 按章无损切分（`-c copy`）到状态目录 `audio/`；M4A 章节先解码成 WAV 再交给 whisper。
- `transcribe` 用 whisper.cpp 的 DTW 词时间（`--dtw`），不再用常把整段词压到段首的 token 时间；旧缓存会自动重做。插图段的高亮改为描边，图片不再盖住高亮。
- 有声同步：句子首尾相接，朗读停顿时高亮停在上一句；新增语速体检 `media-overlay.timing-suspect`（词时间坏了时报 warn）；模型可放共享的 `whisper-models/`，`readAlong.model` 只写文件名，也可用 `EPUB_WHISPER_MODEL`。
- 导航审计检查 SMIL：`text@src` 能解析、音频在包内、clip 为正且不倒退、`media:duration` 与 clip 合计一致。
- EPUB 输入上限从 512 MiB 放宽到 2 GiB（解压总量 4 GiB）；新增的音频从磁盘直接写进包，不占 512 MiB 内存缓存。
- 新指南 [做有声同步版](docs/how-to/read-along.md)；SPEC §5.14。阅读器：Reeden、Readest 用户实测能播放并逐句高亮（warn，待补版本与截图）；Apple Books 未找到播放入口；Kindle 不支持。
- `epub.metadata.edit` 1.1.0：`metadata_json` 新增 `series`、`series_position`、`title_sort`、`author_sort`，写成 EPUB 3 的 `belongs-to-collection` / `group-position` 与 `file-as`。
- 固定版式 demo `templates/fxl-demo/`：封面、跨页对开、图上压字、纯文字页，素材自造，独立打包到自己的 `dist/`；CI 构建后跑导航审计和 EPUBCheck。阅读器待测。
- 导航审计识别固定版式（全局 `rendition:layout`，spine 项 `rendition:layout-*` 可覆盖；判断放在 `internal/scan/opf`，image_layout 共用）：只被固定版式页面引用的样式表跳过三项字号检查；新增 `fxl-viewport-missing` / `fxl-viewport-size-missing`（error）、`fxl-aspect-ratio-mixed`、`page-spread-on-reflowable`（warn）；整本固定版式的 page-list 不再报缺页码标记。合成测试包在 `testdata/fxl/minimal/`。
- `epub book build` 对每个产物跑 Kindle 静态检查：终端一行汇总各级别数量，明细进 `report.html`。只有名为 `kindle` 的变体遇到 error 才阻断，`out/` 不更新。此前 `readers.md` 写着构建会跑这项检查，但实际没有跑。
- `epub.kindle.compatibility.check` 1.1.0 新增两条规则：`kindle.css-float-clear-stack`（info，同一规则 float + clear，Kindle 不让两个浮动相叠）和 `kindle.css-emphasis-underline`（warn，着重号与下划线回退同时显示）。finding 文案注明证据来源。
- 四个配方：`tate-chu-yoko`（竖排纵中横 → 数字侧躺）、`opentype-features`（旧式数字、小型大写、连字 → 普通字形，附 `fonts.example.css`）、`cjk-punctuation`（标点挤压、行尾悬挂、中西文间距，写在 `@supports` 里、挂可选类）、`english-hyphenation`（断词与孤行控制）。阅读器均待测；SPEC 新增 §5.12 纵中横和 §8「OpenType 特性」，标明“推导，待验证”。
- 导航审计检查 landmarks 与 page-list：EPUB 3 没有 landmarks 报 info；landmarks 或 page-list 链接目标不存在报 error（取代同一链接的通用缺失提示）；正文有页码标记而 nav 没有 page-list（或反过来）报 warn。新增 [页码对照](docs/how-to/page-list.md) 指南。
- 导航审计检查 OPF 元数据：`refines` 指向不存在的 `id` 报 error；`collection-type`、`group-position` 没挂在 `belongs-to-collection` 上报 warn；`schema:accessMode`、`schema:accessibilityHazard` 不在标准词表报 warn。新增 [OPF 元数据](docs/how-to/opf-metadata.md) 写法指南，起始书 OPF 带丛书与排序名的注释示例。
- `epub book add-chapter [<书目录>] --title <标题> [--file <文件名>] [--after <章节>]`：加一章并同步 OPF manifest、spine、nav 目录和 NCX（`playOrder` 重排）。全部字节区间编辑，有一处不能安全编辑就一个文件都不改；两种布局都可用。
- 起始书加占位封面（`cover-image` 与 `meta name="cover"` 都写）、版权页和隐藏的 landmarks。
- `epub book new --title <书名> --author <作者>`；每本新书生成自己的 `urn:uuid` 标识符和建书时刻的 `dcterms:modified`，不再共用固定值。
- 配方 `vertical-title-art`：左侧窄列浮动竖排章题 + 右侧章首图，不认 float 时退回横排章题在图上方。
- 配方 `image-preview`：多看 / Reeden 点图预览带题注（`duokan-image-single`），其他阅读器为普通整宽图；recipe.md 附可选 spine 整屏图页写法（非严格书用 `duokan-`，严格 EPUB3 用 `reeden:` 前缀）。
- 书信、公文与括注类：`.letter-salutation`、`.doc-heading`、`.aside-inline`（demo scene 30/31 与 literary-cn）。
- SPEC §2：浅色字压背景图时，同一 `poster-*` 元素须加深色 `background-color` 兜底。
- 阅读器扩展参考补第二个 `~slim` 封面样本。
- `epub book reader-layer [<书目录>]`：给没有 `reader.css` 的书补上阅读器覆盖层入口（OPF 登记，每个 spine XHTML 最后链接），两种布局都可用；有页面无法安全编辑时一个文件都不改。`epub book import` 对 OEBPS 布局自动加。
- 配方 `page-image`：Kindle 上显示不好的装饰页只在 Kindle 变体换成整页图，其他阅读器用文字版；`templates/recipes/build.py` 为带 `reader.css` 的配方另打 `-kindle.epub`。
- `epub-art page --engine webkit`（macOS WKWebView）；页面 `@font-face` 指向的字体缺失时报告 `missingFonts` 并给 warning。
- `epub book new|import` 生成一屏长的 `制作说明.md` 骨架（已存在不覆盖）；书级长期材料约定放 `素材/`，`.epub/` 只放可重新生成的东西。
- `epub book build` 发现分层表以外的样式文件时打一行 `INFO style layers`，不阻断。
- `epub book recipes`：列出 `templates/recipes` 的配方和回退路线，打印配方 CSS，或用 `--add <书目录>` 追加到书的 `design.css`（带标记，已存在则拒绝）。配方文件已内嵌进二进制。
- `epub book build` 每次写 `report.html`（新布局 `.epub/`，旧布局 `.pipeline/`），失败现场也带一份。
- 成品超过 50 MB 时提示 Send to Kindle 可能拒收。
- epub-font 2.2.0：subset 报告新增 `notInMasterBodyCount`（缺字中正文实际出现的部分），`epub.font.subset` 原样传出。

### Changed

- epub-font 缓存子集结果：字符集不变的重建跳过子集化和只看字体的检查。合成测试书（30 万字、24 MB 可变字体、带 Kindle 变体）重建中位数 17.3 秒 → 8.1 秒。`EPUB_FONT_CACHE` 可改位置或设 `off` 关闭。
- 变体可写 `metadata`（书名、标识符等），打包后、检查之前改写，算作变体的源；`epub.metadata.edit` 改标识符时同步 NCX `dtb:uid`；导航审计新增 `ncx-uid-mismatch` error（对应 EPUBCheck NCX-001）。
- `epub book build`：和现有成品逐字节相同的输出不再覆盖，修改时间不变，也不再往交付记录追加重复行（终端显示 `Unchanged`）。
- 书级变体覆盖层可以替换源树里已有的 XHTML（nav 除外）、替换或新增图片；仍不允许 nav、NCX、字体和新章节。正文一致由变体对通用版的 `text` 红线保证（原本就阻断）。覆盖层替换了 OPF 时，新 manifest 没列的图片不进该变体的包，阅读器各自的切图不必都塞进通用版。覆盖层图片也可以换格式：源树没有同名文件、同目录只有一个同名不同扩展名的图片时替换它，并用字节编辑改写 XHTML 引用与 OPF 的 href、media-type；CSS 引用、有歧义或残留引用时构建失败。
- 范围改为“可重排为主，支持整本固定版式”：SPEC 新增 §5.13 固定版式，§0 写明整本 `pre-paginated` 的书豁免安全底座第 1、4 项；A-lite 只用于可重排书。README、术语表、阅读器指南与终极实践手册同步；`reader-matrix.yaml` 加 `fxl_epub` lane 和待测的 `external-production-fxl`。
- `epub book import` 遇到非 OEBPS 布局不再停止，自动原样保留并按原布局构建；`--legacy-layout` 仍接受，已无作用。
- 构建终端每项检查一行：字体缺字合成一行（只报缺字最多的字体，正文与 CSS/配置/生成文本分开计数）；失败列出 error finding 及位置，不再打印整份 JSON；与上一版成品的比对只打一行。
- `templates/book-starter/build.sh` 只转发给 `epub book`，旧书的书根 `build.sh` 照常可用，构建逻辑只剩 Go 一份。CI 与字体 smoke 改用 `epub book new` 建书。
- 弹注标准结构改为 `aside[epub:type="footnotes"] > div.footnote-list > aside.footnote-item[epub:type="footnote"][role="doc-footnote"]`：`footnote` 只标单条注释，不再标在整组容器上（旧写法会让部分阅读器点一条注释弹出整组）。`epub.notes.popup.normalize` 按新结构校验；旧 grouped 结构在非多看场景给出 `popupnotes.legacy-container` warn，多看 fallback 暂时继续使用旧结构，`epub.notes.legacy-fallback` 遇到标准结构报 `notes-fallback.no-grouped-list`。SPEC §1、手册、速查表、skills、demo 02 和 cleanup demo 目标已同步更新。
- F19：epub-font 2.1.0 新增显式 CSS 字体角色子集模式；默认全书模式不变。简单选择器按继承字体族分配字符，无法识别的作用域保守扩大或拒绝，并在 schemaVersion 3 sidecar 与 Go finding 中记录模式和回退；Go 保持兼容旧 book-mode schemaVersion 2。每次整书 subset 运行只收集一次独立字符清单。
- C24：`//host` network-path 按外链静默跳过；cover 与 merge 的 missing/rooted 警告限定于本次实际改写涉及的引用，normalize 对缺失 OPF href 只报告一次。
- G46：EPUB3 迁移继续规范化 Duokan class/role，但保留 `⊙` 返回字形，不再把正文字符替换为 `◎`。

### Fixed

- `EPUB_FONT_BIN` 现在也作用于 `epub.font.subset` 和 `epub.font.coverage.analyze`（构建里的子集化与覆盖检查）；之前只有 inject 和 import 认它，provider 不在 PATH 上时构建会报找不到。
- 章末注释容器保持可见（SPEC §1）：用 `display:none` 隐藏整组会让 Kindle 转换丢掉全部注释目标（Kindle Previewer W14001），弹注失效，`@media amzn-kf8` 覆盖也救不回来；证据记在 reader-matrix 的 `hidden-footnotes-container`。
- epub-font CSS 角色子集：`text-transform` 大小写变体只加大小写映射真正改变的字。之前中文和标点映射到自身也被计入，一条大写规则就让每个字体都退回全书字集。
- `epub book add-chapter --after <章>`：那一章在目录里带小节时，新章不再被插成它的最后一个小节，而是插在这一章（含小节）之后、与它同级；nav 和 NCX 都按最外层的目录项算。
- `epub.cover.replace` 换封面时，旧的 `~slim` 长屏封面被一起删除或被留下都会给 warn，提示补新的长屏图；以前不提示。
- `epub.structure.normalize` 反混淆改名时，`~slim` 长屏图跟随同名普通图的新文件名（如 `f100.jpg` / `f100~slim.jpg`），不再按自己的 manifest ID 改成不配对的名字。
- 书放在分类子目录（`work-epub/<分类>/<书>/`）时，`epub book import` 沿用上层已有的字体库，不再在分类目录旁新建空的 `fonts/`。
- 构建被强行结束后残留的 `build.lock` 不再挡住下次构建：锁里记录进程号和主机名，主人是本机已结束的进程时自动清除；无法确认的锁照旧阻断。CLI 忽略 SIGPIPE，输出被 `| head` 截断时构建照常结束并释放锁。
- G41：`epub redline --check text` 现在覆盖 `th`、`dt`、`dd`、`figcaption`、`caption`、`summary`、`address` 及指定容器中的零散文字；把零散文字包进段落不会改变正文哈希序列。
- G43：EPUB 3 中的 XHTML 1.x DTD 命名实体现在报告 `xhtml-dtd-entities-need-migration` 并建议运行 migrate；clean 仅在选择 migrate 时延后此预审计 finding，末次审计与正文红线仍负责验收。
- G45：结构规范化会为每个非 UTF-8 文本资源返回 `structure.non-utf8-text` finding；nav.audit 的 OPF 解析错误使用 `opf-parse-error`，不再误报 spine 为空。
- G47：迁移生成的 nav XHTML 直接包含 UTF-8 charset 元数据，重复运行 migrate 不再改写 nav。
- G52：写出能力的 dry-run 默认输出名现包含完整能力 id，避免 `.optimize` 能力之间相互覆盖。
- G53：nav.audit 遇到 EPUB 3 缺少 nav 时建议运行 migrate；多个 nav 时不追加该建议。
- G54：nav.audit 对缺少 manifest fallback 的非核心 `image/*` 类型发出通用警告；Kindle 报告不再重复列出 TIFF。
- G55：clean 文本摘要现在报告未开始的书数；cleanup-flow 附录 B 逐本记录失败退出码并继续处理后续书。
- C21：typography 对重复 spine XHTML 路径先去重，带或不带 scope 时都只处理同一份 XHTML 一次。
- C22：normalize 遇到含 CSS 转义的 rooted `url()` 时保留原字节并给出 unsafe absolute reference 警告，不再因此拒绝整本书。
- C23：nav.audit 将 CSS `url()` 越出 EPUB 容器根的引用报告为 `CSS url() target escapes container root`，finding detail 使用 `xhtml-invalid-target`。
- C25：`ResolveRelativePath` 拒绝 rooted 路径（含百分号解码后以 `/` 开头的路径）；popup 图标 `src` 明确报告 `src must be a local EPUB resource`，typography spine 以 preset error 拒绝。
- F17：font.subset 用字体魔数识别未登记字体与错误声明为非字体媒体类型的字体；book-starter 扫描 `META-INF/` 和 `OEBPS/` 中已知字体扩展名。
- F18：epub-font 将非 UTF-8 subset 配置作为 exit 2 用法错误；coverage 默认只输出一行 `error:`，设置 `EPUB_FONT_DEBUG=1` 才附 traceback；Go 将 provider exit 2 归为 `font-subset.provider-rejected-input`。

### Removed

- 删除 `templates/book-starter/new-book.sh`、`import-book.sh`、`import_book.py` 与 `test-build-dist-guard.sh`；改用 `epub book new|import`，守卫由 Go 测试覆盖。导入字体分拣测试从 Python 移到 Go。

## v0.5.0 - 2026-09-30

### Breaking

- 删除公开 capability `epub.layout.audit`；布局与包结构诊断统一使用 `epub.package.nav.audit`，依赖链不再重复运行审计。
- `epub.package.migrate.epub3` 不再注入默认排版 CSS；删除排版开关与对应报告 facts。需要排版时改用 `epub.typography.optimize`。
- `epub.package.migrate.epub3` 不再转换 plain/Sigil 旧尾注或注入 `note.png`；删除 `no_popup_notes` 参数与 `plainNotesConverted`、`popupNotes` facts。旧式尾注保持原文，转换需经授权后人工处理。
- `epub redline` 不再将旧式 `[N]` 链接与迁移后的 noteref 配对豁免；旧式标记文本按普通正文比较。
- `epub clean` 删除 typography 步骤及 `--preset`、`--scope`、`--jobs`、`--retain-review-candidate`；删除 `review-only`、`approved-report-missing` disposition，目录输入改为串行处理。取消时，未开始的书只列入 `facts["epub.clean.notStarted"]`，取消 event 使用 `status:"failed"` 和 `message:"cancelled: …"`；clean 步骤不再运行诊断用的上游。
- `epub redline --allow-list` 已删除。
- 删除 notes-fallback 的 `scope_paths`，vertical 的 `rp_open` / `rp_close`，css 的 `merge_scoped_local_css` 及相关 3 个 facts，以及 content.analyze 的 `source_name` / `source_content`。`allow_font_obfuscation` 只由 14 个写出能力接受；8 个只读能力收到该参数会 exit 3。`scope_paths` 含空白项也会 exit 3。
- normalize 需要改写引用时遇到非 UTF-8 文本会失败且不写出，转码逻辑已删除；scan/opf 不再转码，非 UTF-8 container 或 OPF 会报错，redline 对这类书 exit 3。
- migrate 只接受 XHTML 1.x / HTML4 实体表，拒绝 HTML5 专有实体与 DOCTYPE 内部子集；nav.audit 只在 EPUB2 包内接受 DTD 实体，并检查 nav 文档是否良构。
- kindle 删除 `kindle.cover-image-missing`、`kindle.cover-meta-missing`、`kindle.mathml-properties-missing`、`kindle.xhtml-parse-failed`；MathML 缺少 properties 时不再导致 exit 1。nav.audit 删除 NCX、WebP、GIF/TIFF 和 SVG 封面的告警；TIFF 告警待恢复（G54）。
- 字体工具删除 `epub-font check --against` 与 `tools-font/coverage-detector`；`epub.font.coverage.analyze` 改为调用 PATH 上的 `epub-font coverage`。provider 2.0.0 的 subset 报告改用 schemaVersion 2，Go 会拒绝旧报告，并检查字体来源、静态输出、独立覆盖证明和 MATH 表。删除包外母版和 `master` 字段、VF `keep` / `limit`；可变字体只接受 `instance`。未登记到 OPF 的字体会使 `font.subset` 失败，provider 漏报 manifest 字体时会被拒绝；旧 `build.sh` 遇到 `--against` 会提示迁移。
- migrate 收窄新增 nav 的正文豁免（G25、G29），拒绝错误的 EPUB 命名空间（G37）；literary 拒绝 SVG id，负数 index 改为 exit 3（C17）；popup 拒绝错放的 `duokan-footnote-content`（C19）；nav.audit 对越出容器根的 CSS URL 报 error（C23）。
- 旧配置 `action: "preserve"` 在 2.x 仍作为弃用 no-op 接受，须在 3.0.0 前删除。

### Changed

- S08 / G36：`nextCommands` 只由 findings 驱动（demo 上 nav.audit 从 4 条降为 0 条）；dry-run 输出名改为 `<输入名>.<操作>.epub`。
- C24：cover、merge、normalize 新增 rooted 和 missing 引用警告；本版保留当前全书范围行为，未聚焦到实际改写引用。
- C13：带注释的 `writing-mode` 也会补齐厂商前缀。
- C11：缺少 container.xml 时不再回退到 `OEBPS/package.opf`。
- **`epub-font` 1.0.0 → 2.0.0**：合并此前未单独发布的 1.1.0 / 1.2.0 行为，覆盖所有 manifest 字体、只使用 EPUB 内字体源、实例化可变字体、自动保留 MATH 字体，并用独立字符收集器阻断新增覆盖损失；弃用 `action: "preserve"` 在 2.x 保持兼容并计划于 3.0.0 删除。

### Fixed

- G26：修复 nav.audit 将 XHTML 1.0 文件误判为非良构。
- C11：修复 OPF 位于根目录时 popup 的资源路径判断。
- G27、F12、F13、G34、G39：修复迁移封面诊断、字体输入错误与缺失 provider 的结构化诊断，以及 clean 取消与批次状态处理。
- `epub clean --approve` 在最终审计或红线期间收到取消时，返回 `cancelled` 并保留未写出的候选状态，不再误报完成。
- EPUB3 迁移新增的 nav 文档只有在 body 下仅含 nav 子树与空白时才通过正文红线。

### Added

- G38：redline 信封现在记录输入、输出路径和 SHA-256。
- a9f9e14：移除第三方 EPUB，真书回归改用合成样本；仓库不再发布 `references/epubs` 中的来源文件。

### 升级说明

- v0.4.6 创建的书级工作区若在 `03 制作工作区/epub/build.sh` 调用 `epub-font check … --against …`，升级后会 exit 2。删除该命令，或审阅后换用当前模板的 build.sh。
- `fonts.json` 删除 `master`；可变字体只支持 `variation.mode: "instance"`。旧 `action: "preserve"` 在 2.x 被忽略，普通字体仍会子集化，只有含 MATH 表的字体自动保留。
- 升级字体 provider 后执行 `uv tool install --editable --reinstall tools-font/epub-font`。
- 既有脚本请删除已移除的 `--jobs`、`--preset`、`--scope`、`--retain-review-candidate`、`--allow-list`，以及上文列出的旧能力参数。

### 已知限制

- 正文不变 gate 目前只比较 `p`、`h1`–`h6`、`li`、`td`、`blockquote`、`pre`、`div` 中的文字。`th`、`dt`、`dd`、`figcaption` 中的文字，以及 `section`、`aside` 的直接文字被删除或改写时不会报告；计划在下一版修复（G41）。相关表格、定义列表和图注写出结果仍需人工 diff 复核。
- 本版没有真实阅读器复测，reader-matrix 没有 `pass`。影响渲染的 R14 `<em>`、S02 默认排版层移除、S06 旧尾注不再转换，以及字体子集行为变化都待实际阅读器验证。

## v0.4.6 - 2026-09-28

> 0.4.3–0.4.5 未发布。

### Added

- **旧版 EPUB 回归样本**：补入 EPUB2、XHTML 1.1 DTD、命名实体和旧编码 CSS 样本，覆盖结构规范化、EPUB3 迁移与红线。
- **书级字体差分门禁**：`epub-font check --against FULL.epub` 检查子集化后相对母版新增的缺字、空字形和变体序列回归；书级构建失败时保留旧 dist。

### Breaking (JSON facts)

> 补记：本版已生效，当时漏记。

- JSON 信封将 `dry_run` 和 `modified_entries` 分别改为 `pipeline.dryRun` 与 `pipeline.modifiedEntries`；不再透传上游完整 facts，也删除了各能力的 `<id>.findings` facts。

### Changed

- **导航、迁移与红线**：校验本地 XHTML 资源和 fragment；限定 EPUB2 封面与新增 nav 的迁移差异；修复 XHTML 命名实体和非良构输入处理。
- **字体覆盖与诊断**：保留 CJK 列表标记字形和自动构建中的数学字体；字体 provider 失败保留结构化 finding。
- **pipeline 与能力报告**：清理多步取消状态、normalize 后 scope 映射、上游 facts 重复和不可执行的 next command；注释后的 CSS 属性也进入 Kindle 风险检查。
- **阅读器与模板证据**：样式预设 case 独立登记；缺少截图/日志的历史观察改为 warn；demo 与 starter 构建稳定化，CI 补齐 golden、provider 和 redline 预期。
- **英文小说预设**：保留 `<em>` 的英文斜体语义，并加入真实页面样例。
- **书级构建（R10/R11）**：打包排除编辑器和系统临时文件；新候选成功后，会显示与既有 dist 的差异摘要供作者审阅。

### Fixed

- `5915a04` / `f8c61a0`：补齐 EPUB 内本地资源与片段目标审计。
- `bd78fa4` / `00c698b` / `57ca3b3` / `732465e`：修复 CJK 列表字形和 MATH 字体保留、provider 结构化诊断、压缩 XHTML stylesheet link 识别。
- **本轮 Go 修复**：保留无操作旧编码 CSS、转换 DTD 声明的命名实体、校验迁移 XHTML、识别 EPUB2 封面、只放行迁移新增 nav 与配对尾注标记，并修复 notes fallback 范围与语言镜像边界。

## v0.4.2 - 2026-09-27

### Added

- **样式场景检索与可复用配方**：demo catalog 可离线搜索实际 XHTML 页面和内置预设；新增诗歌、书信、对白场景页及配方索引，阅读器矩阵将新页明确登记为待测。
- **三个角色预设**：新增 `plain-cn` 通用素净、`poetry-cn` 诗歌与 `fiction-en` 英文小说预设。支持按 spine XHTML 局部追加、保持原字体模式，不改正文结构、不下载字体；所有新预设均标为未经真实阅读器验证。
- **样式适用性诊断**：预设报告现在列出未覆盖 class、class-token 口径、作用页面数；样本无 class 时明确报告适用性证据不足。

### Changed

- **初次上手与 CLI 结果**：统一新书入口到书级工作区创建脚本；CLI 帮助列出能力参数契约，catalog 显示命中页与无结果提示，清洗批次汇总计划、失败和已写出的 EPUB。
- **发布和 CI 冒烟**：发行烟测从脱离仓库的二进制核对全部内嵌预设与场景搜索；CI 对三种新预设分别生成局部候选并运行 redline、导航/弹注检查及 EPUBCheck。

## v0.4.1 - 2026-09-26

### Added

- **书级 Git 快速工作区**：`templates/book-starter/new-book.sh` 一次创建独立本地仓库、解包 EPUB 源目录和制作记录；日常构建只覆盖 `dist/book.epub`，临时 EPUB、报告和字体子集不再堆积。
- **`epub.font.subset`**：新增正式 Go capability，经 `internal/extern` 调用独立 `epub-font` provider；从书级 Git 中的完整字体母版生成并验证子集，只改内存候选中的字体 entry。

### Changed

- **书籍构建事务**：book-starter 改为固定输出名；导航审计与全项 redline 通过后才覆盖上次产物，失败时保留最近一次通过验证的 EPUB。
- **书籍维护指南**：明确书级 Git 维护解包源、完整字体和制作决策；已有 EPUB 通过一次性清洗接入后，后续局部修改直接走单一构建命令。

## v0.4.0 - 2026-09-26

### Added

- **`epub version` 与 CLI 发行包**：新增 plain / JSON 版本信息（version、commit、构建时间、Go 版本和目标平台）；为 Linux amd64、Windows amd64、macOS arm64 和 macOS amd64 增加原生构建、脱仓 smoke、SHA256 校验和及使用说明。smoke 覆盖版本、能力发现和内嵌 typography preset，不代表阅读器验收。

### Changed

- **阅读器矩阵证据状态**：缺少精确 artifact SHA 或阅读器版本的历史 pass 保留为历史观察并改标 warn，不再用于证明当前产物兼容。

### Fixed

- **`epub.package.migrate.epub3` OPF 更新**：改用字节区间编辑，只改迁移命中的属性、metadata 与新建 manifest/spine 节点；保留非目标 OPF 原文，并对无法安全改写的文本形态明确拒绝。
- **`epub.package.migrate.epub3` XHTML 更新**：shell 属性、doctype、charset、stylesheet link 与弹注标记改为局部字节编辑，并要求真实标签边界匹配；删除无条件整页格式化，保留非目标标签、注释、PI、CDATA、属性顺序与正文空白。
- **`epub clean` 多步执行**：每本书复用一个打开的源 archive，在内存 Book 状态间串联步骤并只在最终批准时写一次；步骤失败会丢弃该步 fork。逐步报告改为状态 ID 与 `changedEntries`，不再构造中间 EPUB 或填写中间 ZIP SHA。
- **`epub.literary.structure.format`**：新增按显式 JSON 清单定位 spine XHTML 元素并追加白名单 class 的能力；支持多 class 合并、可选 manifest CSS 链接、歧义拒绝与整批 error 零写入。
- **`epub clean`**：默认改为仅审计并生成计划；结构步骤须由 `--steps` 明确选择，typography 还须给出 `--preset` 与 `--scope`。`--approve` 仅在步骤、末次审计与全项红线通过后写出；失败候选默认不保留，显式 `--retain-review-candidate` 才另存为 `.review-only.epub`。批次新增 `--json` v2 汇总。
- **`epub.typography.english.optimize`**：新增只补齐 spine XHTML 根节点 `lang` / `xml:lang` 的确定性写入能力；按主语言、body 声明和 CJK 比例跳过歧义页面，不改 CSS 与 OPF metadata。
- **`epub.vertical.ruby.optimize`**：新增 Ruby `<rp>` 后备括号与标准 `writing-mode` 厂商前缀两种确定性修补，支持精确范围、冲突跳过、整批 error 零写入和 dry-run 计划。
- **`epub.notes.legacy-fallback`**：新增多看旧版弹注 class fallback；要求标准弹注校验干净，支持精确 spine XHTML 范围与 dry-run 计划，任何 error finding 都不会应用部分编辑。
- **`epub.kindle.compatibility.check`**：新增只读 Kindle 静态风险 validator，覆盖 NCX/封面/图片、MathML、manifest CSS 与 spine XHTML；报告固定顺序的 finding 与计数，不代表目标阅读器验收。
- **字体工具 CLI**：`tools-font/subset-demo` 更名为 `tools-font/epub-font`，提供 `epub-font subset` / `epub-font check`；修复 `check` 将 CSS 非渲染字符串当作必需字符的误报。
- **引用安全与 EPUB 输入限额**（`390e27f`）：XHTML / CSS / SVG 引用改写限定在真实语法区域；ZIP 元数据、归档条目数、单条与总解压量及辅助输入加入上限与取消检查。
- **移除 EPUBCheck 拒绝的 CSS 方向规则**（`62c5b37`）：从 demo 的 `chapter-compat.css` 和 `poster.css` 删除 `direction: ltr`。

- **快速合入复审收口（2026-09-19）**：多输出 `split` 正确归类为写出型，dry-run
  返回 `approval-required`，实跑缺 `output_dir` 返回 usage / exit 3；pipeline 在 runner
  返回后复查 context，避免最终只读 stage 在取消后误报完成；`epub run --json` 的缺 ID、
  flag parse 与畸形 `KEY=VALUE` 均输出 v2 usage envelope；redline usage 与 nextCommands
  统一为 flag-first；5 个 pending 人工能力不再提前索要 `--output`，统一返回
  `capability.not-implemented`；外部 provider 增加 30 分钟默认时限与 stdout/stderr
  各 16 MiB 上限，超限以 `ErrOutputLimit` 可判定。
- **`epub.package.split` 的资源闭合把正文当引用（真书上导致硬拒）**：闭合 BFS 走的
  `collectRawURIsStrict` 是裸文本正则扫描，不区分 `src="…"` 出现在标签里还是出现在
  字符数据里。回归样书本身是一本讲 EPUB 的书，正文示例只转义尖括号
  （`<p>替换：&lt;audio src="../Audio/XinJing.mp3"/&gt;</p>`），于是那条读者可见的
  正文被当成真引用，而该音频文件并不在书里 —— split 对一本能正常打开的书报
  `resource closure: referenced target missing from source` 并硬拒。
  改用同包 `validation.go` 里一直正确的判据（`opf.ScanSpanTree` + 只看
  `node.Attrs` 与 `<style>` 元素内容），新增 `collectMarkupURIsStrict`，
  消掉同包内两套判据的分叉；裸扫描入口连同只服务它的 190 行辅助一并删除
  （merge 侧那份已死，同时删）。负向验证：旧扫描在同一份文档上误收字符数据 /
  注释 / CDATA 里的 3 条幽灵引用。
- **封面红线的消息自相矛盾**：`coverCheck` 判据用**映射后**的 before 路径，消息却打印
  未映射的原路径，于是带 `--path-map` 时输出
  `cover-image path changed: 'X' -> 'X'`（真书 merge 实测到）。现在打印映射后的值；
  无 path-map 时措辞逐字节不变。
- **同类「全文裸匹配改写字符数据」缺陷在全部写入型能力上闭合**：`epub.cover.replace`
  与 `epub.package.merge`（`refs.go` 的 `subNameQuoteURI` / `subCSSURL` /
  `subCSSImport` 此前对**每个 manifest 项**无条件全文匹配）、
  `epub.typography.optimize`（`</head>` / `<link>` 无注释/CDATA/`<script>` 排除）、
  `epub.alite.convert`（`headEndRe` 全文匹配；裸针 `cardRe` 会把正文里写出的
  `class="copyright-card"` 误判为「容器已存在」而**跳过真正的结构包裹**——
  这一类是漏做变换，没有文本变化可比，红线抓不到）。做法与 `structure_normalize`
  一致：只在 `xhtml.ScanRegions` 认定的真实标签 / `<style>` 内容 /
  `<?xml-stylesheet?>` 上改写，扫描截断转成带文件名与字节偏移的 warning。
  独立 `.css` 文件仍全文改写（整份文件本来就是 CSS）。
- **`epub.cover.replace` 的内联 SVG 缩放同样区域化**：`svg.go` 用裸
  `strings.Index(lower, "<svg")` / `"</svg"` / `"<image"` 扫描，注释 / CDATA /
  `<script>` 里**未转义**的示例 SVG 片段会被改写，而 `redline text` 不给注释内容
  设块、抓不到。顺带修掉「找第一个 `>`」被属性值里的 `>` 截断的问题。
- **永久跳过的测试清零：16 → 0**。除 `internal/redline` 的 9 个（见下），
  `cover` 3 / `merge` 1 / `metadata` 2 / `split` 1 同因同治，已全部改为 Go-native
  断言并删除死掉的 oracle 脚手架。新覆盖包括：SVG 封面 `viewBox` 缩放数学、
  merge 冲突改名后的引用翻转、`metadata` 不触碰 `dcterms:modified` 且非 OPF entry
  逐字节不变、split 分段 nav/NCX 目标全部解析到段内、以及直接调用
  `validateSegment` 证明其 metadata/cover/drm 红线块会开火。
- **取消（ctx）真正可用**：`internal/extern.Run` 改为接收 `context.Context` +
  `exec.CommandContext`。两处必要的额外处理：`exec.CommandContext` 被杀时返回的是
  普通 `*exec.ExitError`（`signal: killed`），**不会**自动包上 `context.Canceled`，
  旧代码把它当成干净跑完；以及 `cmd.WaitDelay = 5s`——回归测试实测到真实挂起
  （被 SIGKILL 后孙进程仍持有管道，`Wait()` 阻塞满时长），而 `uv run python …`
  正是这个形状。信封新增 `status: "cancelled"`（`report.StatusCancelled` 与 v2
  schema 的枚举此前**从未被赋值**）+ 一条 `error run.cancelled` + 退出码 1，
  且**不落盘**（与「红线失败仍落盘供人工 review」相区别）。`cmd/epub` 接
  SIGINT / SIGTERM。
- **`text` 红线漏掉行内元素里的正文（迁移回归，最严重的一条）**：
  `redline.ExtractTextBlocks` 只把字符数据写进**最内层**打开元素的缓冲，子元素闭合时
  没有并回父帧，于是 `<p><em>…</em></p>`、`<p><a>…</a></p>`、`<li><a>章名</a></li>`
  这类文本完全不进块哈希——整段被行内元素包裹时该段甚至不产出块，可以被整段删除而
  红线零 findings。oracle（`scripts/validate_text_invariance.py` 的
  `element_text_without_ignored`）是 `node.text` → 递归子元素 → `node.tail` 的完整
  递归收集，只在 `IGNORED_TEXT_TAGS` 与 note-control 锚点剪枝并保留其 tail；Go 侧现已
  对齐。样本书《EPub指南》Chapter12-2 的块数由 558 升到 578，`structure.normalize` /
  `typography.optimize` / `css.layering.optimize` 实跑仍为 0 findings（只扩覆盖面，
  未引入误报）。回归：`internal/redline/textblocks_test.go`（14 种取文形状 + 3 种
  端到端改动）。
- **`epub.package.migrate.epub3` 改写作者正文**（交接文档 §10 记为"红线能拦住但尚未修"）：
  `normalizeDuokanNotes` 的三条 `class="duokan-…"` 字面替换针不含尖括号，对全文生效，
  于是讲解多看注释写法的正文（`&lt;li class="duokan-footnote-item"…&gt;`，尖括号转义、
  属性是裸字节）被当成标记改掉。样本书实跑 8 条 `error redline.text`，能力在该书上不可用。
  现按 `structure_normalize` 已验证的方案区域化：class 改名只发生在真实标签字节内
  （`xhtml.ScanRegions` 的 tag 区域），区域扫描截断时给出带偏移的 warning 而不静默半改。
  实跑由 `failed` / 退出码 1 / 8 findings 变为 `complete` / 退出码 0 / 0 findings
  （`duokanNotesNormalized` 15 → 7，减少的 8 次正是那 8 处正文误改）。
- **用法错误不再吞掉信封**：`epub run … --json` 在退出码 3 上曾输出零字节，`--json` 的
  调用方必须另写一条"stdout 不是 JSON"的分支，原因只能从 stderr 自由文本里猜。现在
  用法错误照常给出合 v2 schema 的信封（`status: failed` + 单条
  `error usage.invalid-argument`，退出码仍是 3）。同时 `split_points` / `expect_volumes`
  的解析失败改走 `pipeline.UsageError`（退出码 3），不再与 `max_files` 一个退 3 一个退 1。
- **改名映射出得了信封**：`epub.package.merge` / `epub.cover.replace` 的改名此前只走内部
  `Result.Renames`（喂 pipeline 的红线 path map），信封里只有计数，`epub redline --path-map`
  在合并或换封面之后没有映射可用；`skills/epub-package-ops/SKILL.md` 却让 agent 去读
  信封里并不存在的 `renames` 字段。现在两者都给出与 `epub.structure.normalize` 同形状的
  `facts` 键 `mappings`（`{from,to}` 数组，空时为 `[]`），SKILL.md 同步改为实际键名。
- **`epub.font.coverage.analyze` 的错误归因**：`extern.Run` 的 error 被丢弃，进程起不来时
  （含 `ErrToolMissing`）会用零值 `CmdResult` 报出 `exit code 0`，暗示工具跑完且干净退出，
  把真正原因藏起来。现在直接以"could not be started: %v"失败。
- **数组形状的 facts 不再序列化成 `null`**：`epub.package.merge` 的 `warnings` / `inputs`
  （`append([]string(nil), …)` 在源切片为空时返回 nil）、`epub.source.intake` 的 `files`
  （空目录即 `intake.empty` 这条一等错误路径）、pipeline 的 `modified_entries`。
- **守卫的牙齿**（SPEC §5.1.1）：`archguard.yml` 的"守卫是否被改动"检测在浅克隆下
  `git diff <base> HEAD` 必然失败、警告永不触发，现在 `fetch-depth: 0` 并在 base commit
  取不到时显式报错；检测范围与 `CODEOWNERS` 一并覆盖 SPEC §5.1 同样声明为"需人类审阅"的
  `internal/legacy_surface/`、`internal/docguard/` 与 INV-10 棘轮基线。

### Changed

- **Skills 按任务从 19 个合并为 6 个入口**：

  | 新 skill | 合并来源 |
  | --- | --- |
  | `epub-audit` | `epub-package-nav-auditor`、`epub-layout-auditor`、`epub-content-analyzer`、`epub-image-layout-optimizer`、`epub-font-coverage-analyzer` |
  | `epub-cleanup` | `epub-structure-normalizer`、`epub3-migrator`、`epub-css-layering-optimizer`、`epub-typography-optimizer`、`epub-popup-footnote-converter` |
  | `epub-package-ops` | `epub-package-operator`、`epub-alite-converter` |
  | `epub-source-intake` | 保持不变 |
  | `epub-special-layout` | `epub-english-typography-optimizer`、`epub-literary-structure-formatter`、`epub-vertical-ruby-optimizer`、`epub-legacy-footnote-fallback` |
  | `epub-reader-verify` | `epub-kindle-compatibility-checker`、`epub-style-demo-maintainer` |

- **共享字节编辑 helper 并传播扫描取消**（`77235e9`）：公共路径与 OPF edit helpers 供能力复用；将 context 传入目录遍历、XML token 扫描和 CSS 清理阶段。

- **删除契约的 `adapters` 字段**（22 份契约 + schema 的 `required`/`properties` + docguard 校验 +
  `pipeline.Contract.Adapters`）。该字段枚举 `openai` / `claude` / `mcp` / `cli`，把「哪家 harness
  能调这条能力」写进了机器契约；而 CLI 侧**从不读它**（`Contract.Adapters` 声明后零消费）。
  本工具链要作为 skill 接入任意 harness，厂商名单不该是契约的一部分 —— 能力面由
  `epub capabilities` 自描述，接入方自行决定怎么调。`skills/*/agents/openai.yaml` 保留不动。
  `additionalProperties: false` 使该字段现在被**主动拒绝**（负向验证：加回去 schema 与字段两道
  校验同时红），不只是"不再必填"。
- **AGENTS.md 精简 6%**（12840 → 12062 字符）：合并重复 3 次的迁移史与重复的 SPEC 阅读顺序；
  4 条排版细则（图文环绕 / 带样式下划线 / MathML `properties` / 弹注复核）换成一条指向
  `SPEC-实现约束.md` 的指针 —— 它们在 SPEC 与手册里本来就都有，而 AGENTS.md 自己就写着
  「这类条目优先写入 SPEC-实现约束.md」，属自我违规；授权正文校订分支只保留禁令原文
  （最高安全属性，逐字不动），逐条要求交回被引的两份文档。
  字体 provider 的安装与降级说明移入 `tools-font/README.md`（原先 AGENTS.md 表格里塞了整套说明，
  而那份 README 反而没有；顺带修掉它开头「与 `scripts/`、`swift/` 并存」的过期表述）。

- **逐字节相同的 caps 副本合并为单一事实来源**（所有者裁决：本轮只合并逐字节副本）。
  `caps/{merge,split}/pytool.go`（389/389 行，2 行差异）归入**新建**
  `internal/book/pypath`（层 5）；`caps/{merge,split}/navtoc.go`（360/360 行）归入
  `internal/scan/opf`，`BuildNav` / `BuildNCX` 导出并返回 `string`。
  层 5 是唯一合法落点：caps（层 2）与 `scan/opf`（层 4）都要用，而同层禁止互相 import。
  `layerOf` 用最长前缀匹配，因此**不需要**改 archguard 的 `layer` 映射（规则 0 也不允许）；
  SPEC §1 只补了「子包按前缀同属该层」及由此而来的同层陷阱说明，职责登记进 §3。
  `spineTocEntries` / `parseToc`（53 行）未能合并 —— 参数是各自包私有且已漂移的
  `*pkgInfo`，搬过去要写的适配器比省下的代码更多，如实记在交接文档里。
  `ValidateArchivePath` 下沉使 `errors.Is(err, ErrPackageTool)` 会从真变假；
  全仓该哨兵 4 处声明、0 处消费，行为上无人可见，仍在两处调用点重新包回以保住可判性。

- **契约新增必填字段 `execution: {input, output}`**（`capability-manifest.schema.json`）：
  描述 pipeline 怎么调这条能力（`input`: `epub` / `epub-or-tree` / `source-path`；
  `output`: `single` / `multi` / `none`）。此前执行形态**只**以
  `internal/pipeline/register.go` 里的四张 id 白名单存在，契约完全不提，于是
  「`contracts/` 是机器契约唯一事实来源」对执行形态并不成立——而且已经分叉：
  `epub.notes.popup.normalize` 契约写需写权限却注册为只读，
  `epub.style.demo.maintain` 契约写 planner + 需写权限却永不写盘。现在运行时读
  契约（`noBookCap` / `sourceInputCap` / `multiOutputCap` / `chainNeedsWrite`），
  注册点与契约的一致性由 `pipeline.TestRegistryMatchesContractExecution` 与
  `docguard.TestContractsValid` 两道对账断言保证（后者另查自洽：`output == none`
  却声明 `requiresWriteAccess: true` 直接报错）。上述两条契约的
  `requiresWriteAccess` 已改为 `false`，行为零变化。
- **删除已停用的 CSS 作用域归并实现**：约 775 行、39 个符号，`deadcode` 在
  `css_cleanup` 的报告从 30 条降到 0。对外行为逐字节不变——
  `merge_scoped_local_css` 参数继续被接受，传 `true` 继续只追加那条说明归并已
  停用的 warning，`scopedLocalStylesheetsMerged` / `scopeClassesAdded` 恒为 `0`；
  新增 `TestMergeScopedLocalCSSOnlyWarns` 钉住这条（删掉实现之后，这条 warning
  就是该参数唯一的可观测行为）。
- **收紧 archguard 三处偏窄覆盖**（规则 0 下的守卫演进，经仓库所有者授权，
  只扩覆盖面不放宽规则，每处均做负向验证）：
  INV-7 的注册表豁免从「文件名是 `register.go`」改为行为判定「仅在 `init()` 期
  写入，或在只被 `init()` 调用的函数里写入」（递归、带环保护；检出
  `x = …` / `x op= …` / `x[k] = …` / `x.f = …` / `x++` / `&x`）；
  INV-3 改为按导入别名解析，`import osx "os"` 与 `io/ioutil` 的写 API 不再绕得过；
  INV-2 补 `String` / `Bytes` / `Whole` / `Document` / `Unparse` / `Reserialize`
  前缀。三处的已知边界与两条刻意不加的判据都写在守卫注释里，没有当成已关闭。
- **`xhtml.TagParts`**：区域化过程中两个 caps 各自复制了一份逐字节相同的
  「从标签字节切出名字与属性」小工具（注释里写着「caps 互不 import，各自维护
  一份」），已收进 `internal/scan/xhtml`。
- **标记区域扫描下沉到 `internal/scan/xhtml`（SPEC §1 第 4 层）**：原
  `internal/caps/structure_normalize/markup_regions.go` 是通用、无能力耦合的扫描器，
  却因 `caps` 之间禁止 import 而无法复用（交接文档 §10 已记下这一点）。现移为
  `internal/scan/xhtml/regions.go` 并导出 `ScanRegions` / `Region` / `RegionTag` /
  `RegionStyle` / `RegionStylesheetPI` / `ScanComplete`（只返回区间，不返回文档字节，
  INV-2 不受影响），`structure_normalize` 与 `migrate_epub3` 共用同一份；`internal/scan/xhtml`
  此前**零消费者**。

### Added

- **Agent 安全预览与场景发现**（`4ae7e43`）：demo catalog 支持 `catalog=true` / `query=` 场景查询；typography 增加 `scope_paths` 局部试样。

- **`epub.source.intake` Go 实现（最小盘点 planner）**：`epub run epub.source.intake --input <目录或文件> --json`
  对非 EPUB 源材料做只读盘点——按扩展名分角色（text/html/image/pdf/epub/font/css/audio/video/
  archive/document/unknown）、流式 SHA-256、UTF-8/BOM/CRLF、非 EPUB 核心图片格式与 CMYK JPEG
  头部探测；findings `intake.*`（`empty` / `too-many-files` 为 error，其余 warn/info）；facts
  给出 `files[]`、`roleCounts`、`workspacePlan` 与合 `execution-plan.schema.json` 的 `plan` /
  `blockers`；输入里已有 `.epub` 时 `nextCommands` 指向 `epub.package.nav.audit`。按仓库所有者
  决策，PDF 解析、OCR 与图片转码明确不在范围内，只作标记。pipeline 新增 `registerSourceInput`
  注册类（`--input` 可为目录或任意常规文件，永不 `book.Open`，不写输出，dry-run 保持 `complete`）；
  `epub capabilities` 现在 17 / 22 ready。golden：`testdata/envelope/source-intake-directory.report.json`
  （fixture `testdata/sourceintake/`）；`pending-capability` golden 改为以 B 类
  `epub.notes.legacy-fallback` 捕获。
  健壮性边界：`--input` 为符号链接目录时先解析根再遍历（树内符号链接仍只记录不跟随）；
  非常规文件（FIFO、设备文件）在 pipeline 计算信封 SHA-256 之前就以退出码 3 拒绝，不再挂死；
  不可读子目录记 `warn intake.unreadable-dir` 并跳过该子树，已盘点结果照常给出，不可读文件
  带 `unreadable` risk 且不参与 blocker 推断；`max_files` 非正整数以退出码 3 拒绝（经新增的
  `pipeline.UsageError` 通道），不再静默回退默认值；命令里的路径按需 shell 引号化，
  `intake.already-epub` 的 detail 与 `nextCommands` 用同一条命令文本。

### Removed

- **`--legacy-report` 迁移脚手架**（SPEC-go-architecture §5.2 唯一被批准的临时脚手架，
  触发条件——Python 脚本删除——已于 2026-08-29 满足）：删除 `epub run --legacy-report`
  flag、`legacy_report=true` 参数、pipeline 透传与所有 capability 的
  `facts.legacyReport`。曾只在 legacy 报告中出现的数据提升为正式 camelCase `facts`
  键（见各 SKILL.md 与 `docs/pipeline/refinement-harnesses.md`）。
  `epub redline --path-map` 现在直接接受 `epub run epub.structure.normalize --json`
  保存的信封（读取 `*.mappings` facts），旧的 `{stages:[{mappings}]}` / `{mappings}`
  形状继续兼容；不再需要 jq 提取 legacy 报告。行为收紧：`--path-map` 认不出任何
  mappings 数组时（失败 normalize 的信封、`facts` 为空、`*.mappings` 不是数组、顶层
  数组等）现在以退出码 3 报输入错误，不再静默当成空映射继续比对——后者会产生满屏
  「文件缺失 / 新增文件」的假红线。未改名的成功运行输出 `"mappings": []`，仍然合法。

### Fixed

- **requires 链上游不再阻断目标能力**（回归自 ff30a1a）：`epub run <id>` 执行完整
  requires 链时，上游 stage（如 `epub.package.nav.audit`）的 `status: failed` 或 error
  finding 曾直接中止链条，导致 `epub.structure.normalize` / `epub.package.migrate.epub3` /
  `epub.font.coverage.analyze` 等在任何带审计 error 的真书上都返回 `failed` / 退出码 1 /
  `output: null`。现在上游是非阻断诊断：结果落入 `facts["<id>.status"]` /
  `facts["<id>.findings"]`，信封只追加一条 `info upstream.diagnostics`，事件为
  `<id>:completed`；runner Go error 与未实现能力仍然阻断。
- **红线失败不再吞掉输出**（回归自 ff30a1a）：写出型能力的红线 error / 校验器错误仍把
  状态降为 `failed`、退出码 1，但唯一一次落盘照常执行、信封 `output.path` / `sha256`
  照常给出，供人工 diff review。此前 `epub.metadata.edit` / `epub.package.merge` /
  `epub.cover.replace` / `epub.package.migrate.epub3` 因自身契约红线必被预期变更触发而
  永远无法产出文件。语义记录见 `docs/pipeline/go-rewrite-handoff.md` §0 决策 1–2 与 §9。
- **`epub.structure.normalize` 不再改写正文里形似属性的文字**：引用重写器此前对整份
  XHTML/NCX/SVG/SMIL 字节做 `src|href|…="…"` 与 `url()`/`@import` 正则替换，会命中字符
  数据中被实体转义的代码示例（如 `&lt;text src="../Text/Chapter2-2.xhtml#\2"/&gt;`、
  `src=" ../Images/note.png"`），改写作者正文并触发 `redline.text`（Python 版同缺陷）。
  现在先做一次前向区域扫描，URI 属性与内联 style 只在真实标签内部改写，CSS 重写只作用于
  `<style>` 元素内容与 `.css` 文件；注释、CDATA、PI、DOCTYPE、`<script>` 内容与正文逐字节
  保留（仍是字节区间替换，不构树、不重序列化）。样本书 normalize 现在红线零发现。
- **只读能力的 `--dry-run` 不再建议 `--output`**：`nextCommands` 此前在任何 dry-run 下都
  给出 `epub run <id> --input <reviewed-input> --output <out.epub>`，对不写盘的能力
  （`epub.source.intake` / `epub.style.demo.maintain` / `epub.notes.popup.normalize`）
  是错误指引——这些能力根本不接受 `--output`。现在链上无写入需求时 dry-run 不再给出该建议；
  写出型与多产物能力的 dry-run 文案不变。

- **`epub.structure.normalize` 区域扫描的三处收尾**：`<?xml-stylesheet …?>` 的 `href`
  重新参与改写（区域化扫描初版整段跳过全部 PI，SVG/XHTML 里这条合法样式表引用改名后会
  静默断链，`anchors` 红线只校验 id 存活、发现不了）；扫描器遇到 DOCTYPE 内部子集
  （`<!DOCTYPE html [ <!-- don't --> ]>` 的撇号曾被当成属性引号扫到 EOF）、HTML 空注释
  `<!-->` 与标签内不配对引号时不再静默放弃文档剩余部分——前两者正确跳过，最后一种仍然
  停止但会给出带文件名与字节偏移的 `structure.warning`；`url()`/`@import` 只在 `style=""`
  属性值里改写，`title` / `alt` 等读者可见文本不再被当成 CSS。样本书输出字节不变。

## v0.3.0 - 2026-08-30

Go 单一 CLI 重写落地（SPEC-go-architecture W0–W5），并完成一轮迁移后 review 收尾。

### Added

- **`cmd/epub` + `internal/`**：唯一公开 CLI（`epub run <id>` / `epub capabilities` /
  `epub redline`），统一 JSON 信封（schemaVersion 2）、退出码 0/1/2/3、契约驱动的
  requires 校验。16 个 A 类 capability 全部注册并通过 parity gate。
- **`internal/archguard/`**：十条不变式的可执行守卫（INV-1 至 INV-10），配套独立
  CI job、CODEOWNERS 与 PR 模板自检。
- **`contracts/schemas/v2/envelope.schema.json`**：统一信封的 JSON Schema；
  INV-6 守卫按 golden 的 schemaVersion 分发校验（v1 迁移期形状保留）。
  golden 报告含真实 CLI 捕获（源树校验、pending 拒绝、nav audit findings）。

### Changed

- `skills/`（19 个 SKILL.md）全部改写为 `epub run <capability-id>` 形态；
  `docs/` 与根文档的旧执行面引用清零（棘轮 149 → 0）。
- pre-commit hook 与 CI 改调 Go 守卫与 epub CLI；EPUBCheck 保留为 CI gate。
- **pending 能力语义**：契约存在但无 Go 实现的能力（5 个纯 AI/人工 skill +
  `epub.source.intake`）现在返回 `status: failed`、退出码 1、`error
  capability.not-implemented`，不再伪装成 `complete` / 退出码 0。
- `epub redline` 补 `--path-map`；`--legacy-report` 迁移期脚手架保留（拆除为
  独立后续任务）。

### Removed

- 旧执行面整体删除：`scripts/`（75 py + 3 sh）、`swift/`（303M）、`gui/`、
  `adapters/`、`tools/parity/`、Python 环境文件（`.venv` / `uv.lock` /
  `pyproject.toml` / `.python-version` / `mise.toml`）。
- `tools-font/coverage-detector/` 明确不迁，保持 Python 独立项目，经
  `internal/extern` 调用。

## v0.2.10 - 2026-08-15

本版本聚焦于仓库入口、维护治理和阅读器实测证据的整理，让新用户更容易开始做书，
也让 AI 与专业维护者能够沿着统一规则复现 EPUB 处理流程。

### Changed

- **仓库分层与文档精简**：根 README 收敛为“做书 / 修书 / 查问题”三条普通人入口，
  AI 与专业维护统一路由到 `AGENTS.md` 和 `scripts/README.md`。
- `docs/learn/` 从线性 00–09 教程收敛为唯一入口、做书页、进阶结构兼容页和按需查页面。
- 已完成的 `docs/meta/`、`docs/experiments/`、`docs/source/` 迁入 `archive/`；
  未跟踪的 `docs/superpowers/` 退出仓库工作树。
- 归档历史流水线决策，修正归档索引、贡献指南与 CI 中残留的旧目录入口。
- 将匿名技术书 v3.1 的长 MathML 表格与图片宽度实测分层回写到脱敏 demo、reader
  matrix、场景指南、手册和排版决策记录；精确 pass 只绑定已验证 artifact SHA，
  新 demo 保持 `warn` 待复测。
- 将匿名插图型英文合集的人工验收结论回填到英文排版指南、终极手册与排版决策记录；
  保留正文自由与展示角色分层方法，不把单书数值或缺少版本信息的反馈写成阅读器 `pass`。
- 将匿名英文单本小说两项选择性反馈回写：Apple Books 8.5 章题居中现象及其 CSS 级联解释，
  以及 Reeden 不支持 `::first-letter` 的待验证假设；只落通用方法与待复测结论，不把缺少
  artifact 或版本信息的反馈提升为全局决策或 reader matrix `pass`。
- `gui/` 保持 PARKED，`references/` 保持现状，Python 与 Swift 继续按 capability 并存。

## v0.2.6 - 2026-06-25

> ⚠️ 字体工具仍在完善中

### Added

- `tools-font/` 字体工具目录：
  - `font-preview.html`：单文件离线字体预览工具（拖入 .ttf/.otf，多字体对比，手写 SFNT name 表解析器）
  - `font-coverage-viewer.html`：字体覆盖报告查看器（拖入 JSON + EPUB/字体，生僻字清单、内嵌字体对比、修复建议）
  - `coverage-detector/`：EPUB 字体覆盖检测器 Python CLI（uv + fontTools/tinycss2/lxml，8 模块 2,800+ 行）
- `docs/how-to/kindle-font-rendering-deep-dive.md`：Kindle 字体渲染深度参考
- `docs/meta/`：治理索引桶

### Changed

- **仓库整合**：docs/ 从 84 文件 ~29k 行收敛到 47 文件 ~8k 行
- 目录重排：`getting-started/` → `learn/`，`guides/` → `how-to/`
- 删除 `plans/`、`archive/`、`architecture/`（历史留 git）
- `AGENTS.md` 新增架构分工表，优先级从 8 级压到 3 档
- `README.md` 双引擎执行层体现 Python/Swift parity
- `gui/README.md` 顶部 PARKED 标注
- `docs/superpowers/` 加入 .gitignore

### Fixed

- `kindle-pessimistic` 画像修正：`only-non-embedded` 从 fail → risk（系统字体实际可用）
- resolver：`@font-face` 仅 local() 的不标 embedded
- harvester：`<ruby>` 标签中的 Ext B 生僻字采集
- `requirements.txt` 删除（统一走 uv）

## v0.2.3 - 2026-06-12

### Added

- `scripts/epub_lint.py`：通用 SPEC 规则机检（v0 共 10 条规则，覆盖 §1/§2/§3/§5.7/§5.8/§8），可对任意 EPUB 运行；配套回归测试。
- `templates/book-starter/`：最小成书骨架（标题页 + 一章 + nav + NCX，预装 literary-cn preset，自由模式），新增入门页 09 讲解十分钟出书路径。

### Changed

- AGENTS.md 最小验证矩阵纳入 epub-lint 与 epubcheck 运行政策；skills/README 推荐顺序同步。
- demo-scene-expansion-plan 标注旧 `ibooks:specified-fonts` 口径已被 SPEC §8 取代；demo validator 的 Java 探测对 macOS 占位 java 免疫。

## v0.2.2 - 2026-06-12

### Fixed

- 统一 `ibooks:specified-fonts` 条件规则：修正 SPEC §3、手册 §一 / §4.2、demo fonts.css 注释、typography skill、入门教程中残留的「始终保留」旧表述。
- `epub3_oneclick_converter.py` 不再无条件注入 `ibooks:specified-fonts=true`，改为检测 `body-font-locked` 后按需添加，并补充自由 / 锁定两个回归用例。
- SPEC §8 补全嵌入字体分支（未实测，暂按保守口径添加，待 Apple Books 实测后修订，见 reader-matrix 待测条目），明确正文字体模式为全书级决策；demo 演示书的混合页面口径写入 demo README。
- demo SCENE_MATRIX / README、三个 style preset README 同步新规则；`.body-font-locked` 并入宋体选择器组；reader-matrix 将字体模式行为登记为待实测假设。

## v0.2.1 - 2026-06-10

### Changed

- **Body font is now free by default.** `base.css` no longer sets `font-family` on `body`, letting reader font settings take effect. This is the more reader-friendly behavior seen in well-made Chinese EPUBs.
- `ibooks:specified-fonts` is now conditional: only set to `true` when the publisher opts into font locking via `body.body-font-locked`.

### Added

- `.body-font-locked` utility class in all `fonts.css` presets. Add it to `<body>` to lock the text font to the cross-platform system chain and prevent reader font switching.
- Demo page `07-font-family-order.xhtml` now uses `body-font-locked` to demonstrate the locked mode in action.

### Updated

- SPEC §8 documents the free/locked body font distinction.
- EPUB 3 handbook §三, quick-reference cheatsheet §4.1, and the typography-optimizer skill all reflect the new free-by-default behavior.

## v0.2.0 - 2026-06-10

### Highlights

- Add reusable typesetting decision records with validated JSONL add/list/match commands.
- Add a read-only image layout advisor with traceable candidates, Markdown decision templates, and cleanup-pipeline integration.
- Add literary, classical annotated, and academic Chinese style presets with class coverage analysis and redline-safe application.
- Extract shared standard-library EPUB package helpers into `scripts/epub_lib.py`.
- Archive obsolete plans, tighten popup-note rule drift checks, and clarify the newcomer reading path.

### Fixes

- Align text-invariance checks with NFC Unicode normalization.
- Replace duplicate EPUB3 nav manifest items with one generated nav item.
- Reject zip-slip member paths in popup-note EPUB validation.
- Report detector/read failures to stderr instead of silently dropping them.
- Rewrite `srcset` URLs during structure normalization.

### Hardening

- Make one-click EPUB writes atomic and keep NCX updates transactional.
- Clean failed cleanup-pipeline outputs before reruns.
- Keep cleanup-loop state and `epubcheck_ok` report schema consistent.
- Expand skill contract validation to all 15 skills.

### Tests and CI

- Add regression tests for preflight, EPUB3 migration, refinement, popup-note validation, text invariance, detector failures, and `srcset` rewriting.
- Add Markdown lint and demo-books EPUBCheck gates to CI.
- Run every `scripts/test_*.py` test in CI and trigger it for style-preset changes.
- Document local hook vs CI coverage and docs/final quick-reference HTML sync expectations.

## v0.1.0 - 2026-06-01

Initial public release of the EPUB handbook and cleanup toolkit.

### Highlights

- Documents practical EPUB authoring, typography, compatibility, and reading-system behavior across Apple Books, Kindle, Readium, and Readest.
- Provides EPUB preflight, structure normalization, EPUB3 migration, popup-note validation, refinement recommendations, and redline text-invariance checks.
- Adds an optional CSS cleanup tool for repeated stylesheets and system-first CJK font chains.
- Keeps book-specific cleanup artifacts local and documents the boundary between reusable automation and per-title editorial review.
