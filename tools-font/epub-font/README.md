# epub-font：EPUB 字体子集化与全量校验

独立 Python + fontTools provider，**不打包进 EPUB Handbook Go 发行包**。`coverage`、`subset`、`check` 共用本项目、依赖锁和安装入口；书级构建可经正式的 `epub.font.coverage.analyze` / `epub.font.subset` capability 调用它，也可以直接使用下面的 CLI。
它只做一件事：把 EPUB 里**已存在**的字体条目替换成按全书字符集（默认）或 CSS 字体角色字符集（显式启用）裁切后的字体字节，并逐项核验。
OPF、CSS、XHTML 与其他 entry 原样复制（同顺序、同压缩方式），所以字体 alias、包内路径、CSS URL 与 OPF id 都不变
（`docs/final/字体别名命名规范.md` §4.7）。

## 安装

```sh
uv tool install --editable tools-font/epub-font
epub-font --help
```

在仓库内开发或运行离线测试：

```sh
cd tools-font/epub-font
uv sync
uv run pytest -q          # 离线测试，使用合成字体，不需要下载
```

## 用法

```sh
epub-font coverage BOOK.epub [--profile ideal-browser|kindle-pessimistic] [--json] [--output REPORT.json]
epub-font subset BOOK.epub --out NEW.epub [--config fonts.json]
epub-font check NEW.epub [--font OEBPS/Fonts/st-all.ttf ...] [--json REPORT.json]
```

`coverage` 可写出 JSON 报告和自包含 HTML 报告，用于查看字体链与阅读器风险；默认输出摘要。该分析会跳过 ASCII 与部分通用标点，不承担 `check` 的全量覆盖保证。

`coverage BOOK.epub --fixed-role-check` 只输出 JSON 的 `fixed_role_missing`：字体链第一段是嵌入字体的文字里，这条链的嵌入字体都没有的字，包括 ASCII 和标点。它按每页实际加载的样式表判断，`epub book build` 用它给出警告，不阻断。规则见 SPEC §8。

- `subset` 总是写出 `NEW.font-report.json`；只有全部字体检查通过时才写 `NEW.epub`。两个输出都必须不存在，`NEW.epub` 必须与输入不同。
- Go capability 会在私有临时目录调用 provider，并在应用候选前校验版本化 sidecar（当前 schema v3，兼容旧 book-mode v2）、EPUB 与字体 SHA、字体 manifest 身份、字体来源、静态输出、使用范围、独立覆盖检查和逐项结果；provider 还必须报告与真实 MATH 表相符的 preserve 动作。schema v1 provider 会以 `font-subset.provider-outdated` 拒绝。私有临时报告随后清理；已校验的版本、SHA、字形统计、使用模式、checks、缺字数量和警告以 `epub.font.subset.providerReport` fact 保留，缺字等问题以稳定 ID 的 warn finding 暴露。书级构建把 capability envelope 保存到 `.pipeline/font-subset.json`。
- 省略 `--config` 时自动处理 OPF manifest 中的全部字体。提供 `--config` 时，`fonts.json` 只覆盖列出的字体；manifest 中未列出的字体也会自动处理。含 OpenType `MATH` 表的字体始终按原字节保留；其他静态字体直接子集化，可变字体必须指定 `variation.mode: "instance"` 并输出静态实例。
- `action` 已从配置中移除。旧配置里的 `action: "preserve"` 在 2.x 仍接受并给出弃用提示，但会被忽略；请在 epub-font 3.0.0 前删除该字段。MATH 字体自动保留，普通字体仍会子集化。加密/混淆、损坏和不支持格式仍会失败。
- `check` 省略 `--font` 和 `--font-file` 时检查 EPUB manifest 中的全部字体；`--font-file` 用于校验包外字体。
- `check --against` 已于 epub-font 2.0.0 删除；旧书构建脚本传入时会提示从 `build.sh` 删除该步骤。覆盖回归由 Go 的 `epub.font.subset` capability 检查。
- `subset` 退出码：`0` 全部检查通过并写出 EPUB；`1` 字体核验失败（报告已写，EPUB 不写）；`2` 输入/配置错误或不支持的字体（报告与 EPUB 均不写）。`check` 退出码：`0` 全覆盖；`1` 有缺字；`2` 输入错误。

## fonts.json

书级工作区把完整字体保存在解包源中对应的 OPF 目标路径；`fonts.json` 只配置当前 EPUB 内的字体条目。

```json
{
  "version": 1,
  "usage": "css",
  "fonts": [
    {"target": "OEBPS/Fonts/st-all.ttf", "variation": {"mode": "instance", "axes": {"wght": 400}}, "extraText": "〓"},
    {"target": "OEBPS/Fonts/STIXTwoMath-Regular.otf"}
  ]
}
```

| 键 | 必填 | 含义 |
| --- | --- | --- |
| `usage` | 否 | `book`（默认）为每个字体保留全书字符；`css` 按 CSS 字体角色缩小所需字符集，并在 sidecar 中报告每字体范围 |
| `target` | 是 | EPUB 内已存在、且在 OPF manifest 中的字体 ZIP 路径；扩展名决定输出格式：`.ttf`（需 TrueType 轮廓）、`.otf`（需 CFF/CFF2 轮廓）、`.woff`、`.woff2` |
| `variation.mode` | 可变字体必填；静态字体省略 | 只接受 `instance`，将可变字体实例化为静态字重 |
| `variation.axes` | 仅 `instance` | 例如 `{"wght": 600}`；未写的轴取默认值 |
| `action` | 已移除；2.x 暂时兼容 | 仅旧值 `preserve` 在 2.x 接受并提示弃用，随后忽略；3.0.0 删除兼容；MATH 字体自动保留 |
| `extraText` | 否 | 额外保留的字符（SPEC §4 第 5 条 `extraCodepoints`） |

`usage: "css"` 是显式选择。解析器只精确处理类型、class、id、通配符及其简单组合，以及后代与子元素选择器；它会把继承字体和匹配到的字体族都纳入候选，保留全局基线及 CSS 生成字符。无法识别的选择器会把对应字体扩大到全书字符集；字体族无法解析时会扩大所有字体。相同 `font-family` 的多个 `@font-face`（例如不同字重）使用同一字符集，避免误判字重匹配而漏字。含脚本、事件处理属性、嵌入资源、不可解析的 CSS、无法解析的样式表导入、XML stylesheet processing instruction、SVG `use` 或无法证明字符变体完整的输入会拒绝 CSS 模式且不写出 EPUB；将配置改为 `"usage": "book"` 可使用既有全书模式。未知选择器的保守回退会在 provider 报告和 Go capability finding 中说明。

## 收集哪些字符（全书范围）

`usage: "book"` 使用以下全书范围；CSS 角色模式在此基础上按字体族分配正文文字，并把下列固定/生成字符加入所有嵌入字体。

manifest 中全部 XHTML / SVG / NCX（含 nav）的文本节点，`alt` / `title` / `aria-label`，全部 CSS 字符串字面量
（CSS 文件、`<style>`、`style=""`，覆盖 `content:` / `quotes:`；跳过注释与 `url("…")`），外加固定基线
（ASCII、常用 CJK 标点、着重号 ﹅﹆•◦●○◉◎▲△、列表符号、中文编号字符含“零、〇、万、萬”）、大小写变体，
以及 CSS 出现 `full-width` 时的全角变体。`<script>` 内容不收集。

## 每个字体的检查（report 的 `checks`）

| 检查 | 通过条件 |
| --- | --- |
| `cmap-coverage` | 母版能覆盖的所需字符，输出全部覆盖 |
| `uvs-sequences` | 母版有、且文本出现了 base 与选择符的 IVS/SVS 序列，输出保留 |
| `vertical-alternates` | 母版对所需字符有 `vert`/`vrt2` 替换的，输出仍有 |
| `outlines` | 每个字形的前进宽度 ±1、外框 ±1% em、面积 ±10%；全体面积漂移 ≤ 0.5%（抓错轴位置） |
| `variation` | 静态源字体保持静态；instance：输出无 fvar/gvar/CFF2，且 `usWeightClass` 与 wght 配置一致 |
| `format` | 输出轮廓/封装与目标扩展名一致 |
| `independent-coverage` | 独立收集器按完整源字体与候选字体比较；子集不得新增缺字、空字形或 IVS/SVS 序列损失 |

母版里本来就没有的字符列在 `notInMaster`（警告，不算失败）：默认按全书字符算，所以英文字体没有中文也会列入。指定了字体的文字是否真的缺字，由 `coverage --fixed-role-check` 判断。

### 缓存

子集字体和上表中只看字体的检查（除 `independent-coverage` 外）按"源字体 SHA + 所需字符 + variation + 目标路径 + epub-font/fontTools 版本"缓存，字符集不变的重建不再重算；`independent-coverage` 每次都跑。默认放在系统用户缓存目录（macOS `~/Library/Caches/epub-font`），最多 64 条。`EPUB_FONT_CACHE=<目录>` 改位置，`EPUB_FONT_CACHE=off` 关闭。缓存坏了会自动重算。

## 全量校验：`epub-font check`

独立于子集工具的"字符是否全量在字体里"检查（不 import `epubtext` / `fontops`；文本用 lxml 收集，字体直接读 cmap），
用来复核子集产物，也可以检查任何 EPUB 的嵌入字体或 EPUB 外的字体文件：

```sh
epub-font check BOOK.epub --font OEBPS/Fonts/st-all.ttf [--font ...]       # 指定书内字体
epub-font check BOOK.epub                                                  # 默认检查所有 manifest 字体
epub-font check BOOK.epub --font-file rare.ttf --chars-file rare.txt       # 包外字体 + 指定字符清单
... [--json report.json]
```

- 要求的字符：全书实际用字（XHTML/SVG/NCX 文本、`alt`/`title`/`aria-label`、CSS 字符串）+ CSS 关键字生成的字符
  （`text-emphasis` 着重号、`list-style-type` 的 `cjk-decimal` 等序号、`<q>` 的默认引号、`hyphens: auto` 的连字符、`text-transform` 变体）。
  **不跳过** ASCII 与 U+2000–U+2E7F 标点（“”‘’——…）——coverage 命令的字符清单会跳过这些字符，因此不能证明"全量"覆盖。
- 不收：`<script>`、XML/CSS 注释、`url("…")`。`--chars-file` 模式只按文件里的字符检查。
- 判定：`missing`（无 cmap 或映射到 .notdef）、`noInk`（映射到没有轮廓的字形，空格与格式字符除外）、
  `missingSequences`（文本里出现的 IVS/SVS 序列不在 cmap 14）→ 任一非空即 exit 1；
  `optionalMissing`（ZWSP、ZWJ、软连字符等格式字符）只报告不判失败。可变字体按默认实例检查字形。
- 退出码：`0` 全量；`1` 有缺失；`2` 输入错误（字体不在 manifest、字体被混淆等）。

## 已知限制

- CFF2 母版 instance 时，fontTools 不重算 `VORG`，竖排原点保留默认实例值（会给 warning）；竖排书优先用 TrueType 母版，并在阅读器实测。
- CFF2 instance 的坐标舍入会有 ≤ 约 0.7% em 的点位漂移（阅读字号下不可见），`outlines` 检查已按此设定容差。
- 含 `MATH` 表的字体无论是否列入配置，都会保留完整字节；报告记录 `reason: math-table` 和相同的 original/output SHA。旧配置的 `action: "preserve"` 在 2.x 作为过渡兼容值被忽略并提示弃用，3.0.0 删除兼容。
- `META-INF/encryption.xml` 列出的字体（混淆/加密）直接拒绝。
- 只替换已存在的字体条目；新增 `@font-face` / manifest item 属于 CSS/OPF 修改，不在本工具范围。
- 不做授权判断：OFL 字体若有 Reserved Font Name（如思源的 "Source"），子集属于修改版，发布前自行核对许可。

## 共享母版注入

```sh
epub-font inject --config '03 制作工作区/fonts.json' --tree /path/to/temporary-epub
# 审阅母版版本变更后，只更新锁
epub-font inject --config '03 制作工作区/fonts.json' --update-lock
```

配置项增加 `from`（字体库文件名）和完整小写 `sha256`。库由 `--library`、`EPUB_FONT_LIBRARY` 或配置位置向上的共享 `fonts/` 定位；显式目录不存在即失败。全部文件和 SHA 校验完成后才注入；路径穿越与符号链接拒绝。缺文件或 SHA 不符不会更新锁或开始复制。子集阶段接受但忽略这两个字段，继续处理已经注入的 manifest 目标；不访问外部母版。

`coverage` 的字体盘点输出实际 `glyph_count`、保守 `is_subset` 启发式和可变轴默认值 `variation_axes`，供导入时判断。启发式不能证明字体一定为完整母版；疑似子集留源树。母版缺字警告包含字符和首个文件位置样本，回归检查仍独立执行。
