# MyGo 原生 UI 与离屏测试要点

面向 Agent。适用 `github.com/egoist/mygo v0.10.0`，Go 1.27。下面的 API 用法和坑都在本仓库编译或测试过；标「推断」的是尚未单独验证的结论。项目内的实际用法见 `main.go`、`native_*.go`。

## 窗口与内容

- 原生界面用 `mygo.WindowOptions{Content: ui.View(app.view)}`。不设置 `URL`、`frontendDist`、`buildCommand`、`bindings`，也不调用 `Page()`。
- 面板用 `Panel: true` + `Frameless: true` + `CornerRadius` + `DisableResize`；管理窗口用普通窗口加 `MinWidth`、`MinHeight`。
- 隐藏窗口也会建帧，`Hidden: true` 的窗口可以直接 `Show()`，不需要等 `OnReadyToShow`（该回调对 Content 窗口在首帧绘制后触发）。
- 关窗拦截：`OnClose` 里 `e.PreventDefault()` 后 `Hide()`。退出前保存失败时同样要 `PreventDefault()` 并重绘。
- 状态变化后要重绘：主线程里改完状态调 `Window.Invalidate()`；从 goroutine 改状态用 `Window.Update(fn)`（内部会重绘）。`ui.Context.Invalidate()` 等价。
- 需要等系统事件或在 goroutine 里做阻塞调用时，用 `mygo.RunOnMain` 回到主线程。

## 控件签名差异

从网页版迁移时最容易踩的签名坑：

| 调用 | 正确写法 | 说明 |
|---|---|---|
| `ui.Hex` | `ui.Hex("#f4f3f0")` | 只接受字符串，传 int 编译失败 |
| `ui.Checkbox` | `ui.Checkbox(c, &v, "标签")` | 第三个参数是 label，不是 `Label()` 链式调用 |
| `AutoFocus` | `.AutoFocus()` | 不接受 bool；按需条件调用 |
| 右对齐 | `.Justify(ui.End)` | 没有 `JustifyContent` |
| 分隔线 | `ui.Divider(c)` | 不要手写 1px Box |
| 自绘输入框 | `ui.TextInputBase` / `ui.TextAreaBase` | Base 只有行为，`TextInput`/`TextArea` 才是 Base 加上 `Padding`、`Surface`、1px `Border`。要去掉控件外观，用 Base 再加自己的 `Padding`、`Background`、`Border(0, ui.Transparent)`、`FocusRing(false)` |
| 字段聚焦样式 | `element.FocusWithin()` | 输入框容器要随内部输入框聚焦改变背景和描边时用它，`Focused()` 只覆盖容器自身 |

`ui.TextInput`、`TextArea`、`Select` 的 `Label(...)` 也用于辅助功能和 `Tester.Click` 定位，**同一窗口内要唯一**。曾把编辑器和正文标题都叫 `Content`，导致点击命中错误元素（改名为 `Original content` 解决）。

同一行放标题和预览这类两端不同字号的文本时，用 `ui.Row(c).AlignItems(ui.Baseline)`，预览加 `.Grow(1).MinWidth(0).Basis(0)` 才会被截断；换成 `Column` 会得到两行。`SingleLine()` 只限制单行显示，不保证按剩余宽度省略。

单行 `TextInput` 里的回车、`Tab`、方向键和带 Cmd 的组合键可以被 `OnTextKey(func(k ui.TextKey) bool)` 拿走（返回 true 表示已处理）。它的 `k.Text()` 是按下当刻的文本，可能比绑定的字段值更新；改完文本要调用 `k.SetText`，否则编辑器会把手上的旧文本写回。窗口级 `OnWindowShortcut` 在焦点位于输入框时不一定先得到回车，所以列表快捷键要在字段的 `OnTextKey` 里再拦一层。

插入光标宽度用 `.CaretWidth(dips float32)`，只影响绘制，不改文本布局、输入法候选框和闪烁节奏（`ui/textinput.go`）。默认 1 DIP，`0` 表示不画。它按构建帧读取，改配置值后下一帧生效，不需要重建控件。

滑块设置用 `ui.Slider(c, &value, lo, hi).Step(step).Width(w).Label(...)`，`.Changed()` 在拖动过程中每一帧都为 true，直接在该分支里写配置即可。`Tester.Find(Label)` 返回的是整条滑轨的矩形，用 `s.Press(起点)` → `s.Move(目标)` → `s.Release(目标)` 模拟拖动；起点取轨道左缘加内边距、目标取中点，即得 1–4 之类范围的中间值。

## 焦点、Tab 顺序与基线对齐

- `ButtonBase` 是居中行，固定高度不保证文字与同行标签同基线。快捷键键帽的做法：1px 边框和背景放在子 `ui.Row` 上，键帽字形与标签同为 11px，两者共用基线。把边框直接加在固定高度的 `ui.Text` 上会让字形居中偏移。
- 断言基线用 `Tester.Find`：它返回文字节点矩形，比较快捷键与参考标签的 `Y` 和 `H` 相等即可，比看截图稳。
- Tab 停点很少：面板里只有 `TextInputBase` 参与 Tab 遍历，`ButtonBase` 按钮和 `ui.List` 都不参与（实测连按 21 次 Tab 始终停在搜索框）。需要键盘到达某个按钮时，在搜索框 `OnTextKey` 的 Tab 分支里对该 `ui.Handle` 调 `Focus()`，并用 `.Bind` 把按钮绑到同一个 Handle。
- `FocusRing(false)` 之后靠底色或 1.03–1.11:1 的 hairline 表达焦点不够。用 `FocusRing(true)` 恢复框架的环，再叠加 `FocusWithin()` 的 `Border(1, t.Focus)`。程序化 `.Focus()` 到 `ui.Select` 时离屏渲染不出框架焦点环，`TextInput` 会出；两种情况都保留自绘边框。
- `Handle.Focused(c)` 只在构建当帧可读。点击底部按钮后焦点已离开字段，`slices.IndexFunc(handles, ...)` 会返回 -1。要在 view 里每次命中就把下标存进状态，供“下一项”这类动作使用。
- `ButtonBase` 没有内部可聚焦控件，`FocusWithin()` 不可用，`FocusRing(false)` 后也拿不到框架环。要给它画焦点描边，用 `.Border(1, ui.Transparent)` 占住边框宽度（避免聚焦时尺寸跳动），再在 `Focused()` 为真时改成 `.Border(1, t.Focus)`；`panelAction` 返回的就是这个按钮元素，可以解构出来继续链式设置。
- 需要随焦点变化的提示文案（例如某个输入框的快捷键说明）放在字段标签旁，不要塞进底栏。底栏新增一项会把右侧按钮整体左移，同一行里可点击目标的坐标随之变化，依赖标签点击的测试会打到别处；放在标签行也不挤压底栏的布局。

## 菜单与弹窗

- `ui.Menu` 是 immediate mode：**没有** `m.Action(label, fn)`。写成 `if m.Item(label).Chosen() { ... }`，危险项加 `.Danger()`，勾选项用 `.Checked(on)`。
- 菜单在弹层打开的那一帧构建，`Chosen()` 当帧有效，副作用直接写在判断块里。
- `ui.DialogBase(c, &open, func(backdrop, panel ui.Element){...})` 用于应用内确认框；`open` 由调用方持有，点外部关闭会置 false。原生确认弹窗比 `mygo.Dialog.Message` 更容易和主题统一。
- `mygo.Dialog.Open/Save` 会阻塞调用方直到用户选择。不要在 view 函数或主线程回调里同步调用（推断：等待期间窗口无法重绘，表现为界面卡住）。本仓库在 goroutine 里调用，再用 `window.Update` 写回状态。
- 通用：不要在 view 函数里调用会等待主线程的同步 API。

macOS 的菜单加速键在窗口收到按键之前就可能被主菜单吃掉。应用菜单里注册了 `Cmd+,` 之类的项时，面板自己的同名快捷键会失效。已在菜单项回调里按 `window.IsFocused()` 分流：面板处于焦点时执行面板动作，否则走原本的窗口动作。

权限引导和授权提示：

- `permissionflow.Check(permissionflow.Accessibility)` 只报告状态，不弹系统框；`Denied` 和 `NotDetermined` 在 macOS 上都会返回非 `Granted`，不能据此判断用户拒绝过。
- `permissionflow.Guide(ctx, p, opts)` 会打开系统设置并显示可拖入的应用卡片，**阻塞到用户授权或关闭系统设置**。必须在 goroutine 里调用，不能放在 view 或主线程回调里。`opts` 留空时使用当前 `.app` 包。
- `mygo.Dialog.Message` 在父窗口不可见时走应用级模态并激活应用。启动后立刻从 goroutine 弹出可用，但不要在 `WhenReady` 的同步路径里连续弹多个。

## 主题与本地化

- 主题：`theme := *c.Theme()` 复制后改字段，再 `c.SetTheme(&theme)`，同时 `c.Root().Background(theme.Background)`。只改需要的色值，其余继承系统深浅色。
- `ui.List` 默认用 `Accent` 填充选中行。给列表单独配色时同时检查它的弹层和失焦状态。
- 要让列表选中呈现中性色而不是强调色，复制一份 theme，把 `Accent` 和 `InactiveAccent` 设成「画布与文字色混合约 7%」、`SurfaceHover` 设为 `ui.Transparent`，只在 `ui.List` 加 `Rows` 的这段代码里 `c.SetTheme`，之后立刻恢复。不要为它改全局 theme，否则同一窗口里的按钮和开关会一起变色。`ListState.Selected` 必须在首次构建前指向有效下标，否则选中态不跟随。
- 临时主题会作用到同一段代码里构建的弹出层。列表段里 `c.SetTheme(&listTheme)` 之后构建的 `Select` 弹层会继承中性色主题：accent 背景配 `AccentText` 白字只有 4.02:1。弹层或强调动作前后要临时 `c.SetTheme(t)` 再恢复。
- 行内渐隐用 `MaskLinearGradient(ui.LinearGradient{Angle: 90, Stops: ...})`，角度 90 表示从左到右；它按 alpha 遮罩，颜色只取透明度。
- 日期本地化取 `c.Locale()`（窗口语言），不要用 `mygo.App.Locale()` 代替用户选择。`i18n.FormatDate(locale, t, i18n.DateOptions{Skeleton: "yMd"})`。
- `locales/native.json` 提供六种语言的新库示例。`translated(locale, key)` 缺少对应语言的值时使用英文。原生控件文案直接定义在 Go 源码中。

## 编辑器与 Markdown

- 代码编辑：`editor.State{Buffer: editor.NewBuffer(text), SoftWrap: true, NoScrollPastEnd: true}`，用 `editor.View(c, &st).Label(...)` 渲染。`Buffer.SetLanguage(editor.LanguageForText(name, ""))` 决定高亮。
- 富文本：`richtext.NewDocument(richtext.ParseMarkdown(src))` + `richtext.Editor(c, doc, richtext.EditorOptions{})`；回写源码用 `doc.Text().Markdown()`。
- Markdown 渲染：`markdown.View(c, src, nil)`。**HTML 块默认按代码样式显示原文**（`parser.HTMLBlock` 分支），要渲染 HTML 必须传 `Options.HTML`。这正好满足「不支持的内嵌 HTML 显示原文」的要求。
- Markdown 转 HTML：`richtext.ParseMarkdown(s).HTML()`，输出用 `<b>`/`<i>`/`<p>` 等标签。测试断言不要写 `<strong>`。
- 编辑器的自动保存要自己定时：状态变化后设 `saveAt = now + 延迟`，在 view 里 `c.After(remaining)` 唤醒，到点再保存并 `c.Invalidate()`。

## 离屏测试（`ui.Tester`）

`ui.NewTester(view, width, height)` 在没有窗口的情况下构建并绘制界面，适合验证真实控件行为。

- 输入法：`s.Compose("youjian", 7)` 进入组合态，此时 `s.Key(0, ui.KeyEnter)` **不会**触发表单提交（框架已处理）。再 `s.Type("邮件")` 提交，配合 `s.Command("selectAll")` 替换文本。
- 指针与键盘：`s.Click("标签")`、`s.Key(mods, ui.KeyX)`、`s.Type(text)`、`s.Command("selectAll"|"copy"|"paste")`。
- 定时器：`s.Advance(time.Second)` 推进 `Context.After`，用来断言防抖自动保存。
- 深浅色：`s.SetDark(true)` 后重绘，可直接截深色图。
- 截图：`png.Encode(file, s.Image())`。用环境变量（如 `CARET_TEST_SCREENSHOTS`）控制是否落盘，避免测试到处写文件。
- 选中状态断言：`s.Find("标签")` 只证明存在，选中与否要看状态字段；列表项选中状态通过 `ListState.Selected` 指向的变量断言最稳。
- 布局断言：`s.Find(...)` 返回 `Rect`，可以比较标题与预览的 `X`/`Y` 来固定「同一行」这类约束。改完布局先让测试失败一次，再确认修改生效，避免只看截图就宣布完成。
- 悬停与坐标点击：先 `s.Move(x, y)` 让目标行进入 hover，再用 `s.Press(x, y)` / `s.Release(x, y)` 点击行内右上角的文字按钮。用 `s.Click("标签")` 时，同名标签会在多行里重复命中。
- `s.Find` / `s.Click` 都取**首个**匹配标签。同一窗口里出现相同文案（例如底栏和字段区都有 `↵`），或者改动布局让某个按钮横向移位时，旧测试会点到另一个元素且仍“通过”前半段。新增控件后先跑相关测试，再用 `s.Find` 的 `X` 或坐标点击确认目标没换。
- 滑块用 `Press` → `Move` → `Release` 拖动测，`Find(Label)` 拿到的是滑轨矩形；点击/拖动到中点即可断言范围为 1–4 时的 2.5。
- 渲染时序：状态变化后用 `s.Frame()` 触发一帧；`Tester` 不会自动重排。
- 测试里替换剪贴板和粘贴边界（本仓库的 `readClipboardText`、`writeClipboard`、`pasteContent` 变量），避免动用户剪贴板和焦点。

## 隐藏窗口自动化（`plugins/automation`）

用 `GOFLAGS=-tags=e2e` 构建并设置 `MYGO_AUTOMATION=<socket>`，通过 newline-delimited JSON 驱动：`windows`、`tree`、`act`、`input`、`capture`、`idle`。

- `tree` 的 `nodes` 只包含可访问元素。Linekey 的隐藏窗口测试同时检查窗口 `kind` 为 `content`、原生控件的标签和交互，以及节点树里没有 `webView`。
- `act {action: "press"}` 在隐藏窗口上**偶发不生效**：实测 28 次并发运行中失败 1 次，表现为按钮已启用、点击无副作用。要断言的用户路径改用 `input {events:[{type:"key", key:"Enter"}]}`，并在前面加 `idle` 等界面稳定。改后 28 次并发全绿。
- 隐藏窗口 `capture` 可用，返回 base64 PNG，适合人工复核布局。
- 自动化模式跳过单实例锁，否则并发测试会互相退出。入口见 `main.go`。

## 测量真实呈现帧与画面位移

判断「移动中文字像有重影」是掉帧还是每帧位移过大时，`ui.Tester` 的 `Advance` 走虚拟时钟，证明不了真实呈现。办法是给 Metal 呈现加桩，再跑一个可见的独立测试包。

- 复制 `$(go env GOMODCACHE)/github.com/egoist/mygo@v0.10.0` 到临时目录并 `chmod -R u+w`，在测试包的 `go.mod` 里加 `replace github.com/egoist/mygo => ../mygo`。`go tool mygo build` 尊重该 replace，不需要改工作区。
- 呈现时间取 drawable 的 `addPresentedHandler:` 与 `presentedTime`，写法参考 `internal/inputlatency/measure_darwin.go`。桩接在 `internal/gpu/metal/metal.go` 的同步分支和 `present.go` `finishPending` 的 `presentDrawable:` 之前。`presentedTime` 为 0 表示该帧被后一帧替换、没有上屏，要单独计数。
- 画面内位移在 `List.Draw` 里用 `painter.Now()` 记录，同时记下应用状态（选中下标、`ScrollState.Y`）。`presentedTime` 与 `painter.Now()` 同为 mach absolute time，可直接对齐。
- 独立包使用自己的 bundle identifier 和 `CARET_PROFILE`。可从包内可执行文件启动并保存标准输出和错误日志。需要显示普通窗口的测量包使用 `ActivationPolicyRegular` 和 `LSUIElement: false`。准备顺序明确的种子片段，因为 `rankPhrases` 会按标题排序。
- 可见桌面验收按[构建与测试](build.md#isolated-tests-and-package-checks)取得许可并通知用户。

对比两种动画手法时，先把测试条目做成明显不同的长短，短条目会让拖影难以辨认。两种手法要用离屏断言确认平均速度一致（点/帧），否则手感差异可能只是快慢。

本仓库的实测见[按住 Tab 的文字拖影](quick-panel/verification.md#按住-tab-的文字拖影)。

## 测量真实粘贴链路

`ui.Tester` 里粘贴边界被替换，证明不了系统焦点和剪贴板时序。结论与数据见[粘贴可靠性报告](quick-panel/paste-reliability.md)，下面是可以复用的测量手法。

- **必须走 LaunchServices 启动。** 直接 `subprocess` 执行 `.app/Contents/MacOS/…`，`AXIsProcessTrusted()` 和 `CGPreflightPostEventAccess()` 均为 false，即使同名包已授权。改用 `open -gn -a <app> --env …` 启动同一签名包才为 true。用测试入口的 socket 或日志取实际 pid，别用启动器 pid。
- **探针放测试包，不进产品路径。** 复制源码到 `/tmp` 构建，用环境变量开启 Unix socket：返回 `frontmostPID`、面板焦点、`pasting`、权限状态，并提供发送系统按键、激活进程、写/读哨兵和按标题关闭测试窗口的操作。构建参数见[构建与测试](build.md#signing-and-replacement-builds)。
- **按键定向投递。** 用 `CGEventPostToPid(pid, …)`；全局 `CGEventPost` 在面板刚收起、焦点交还的 0–1 ms 窗口会丢键，终端收不到任何字节。发送前后各查一次 `NSWorkspace.frontmostApplication`，目标变化时取消。
- **接收器要能自检。** 终端用独立窗口跑 Python，`tty.setraw` 后把 stdin 字节和时间写入文件；先用哨兵文本经 `⌘V` 自检。Cocoa 用 `NSTextView` 子类，在 `paste(_:)` 里 `usleep` 后再调用 `super` 模拟慢读。自建 Cocoa 接收器必须有 Edit → Paste 菜单项，否则 `⌘V` 无效果。
- **不要向用户窗口发快捷键。** 关闭测试窗口走 AX：`AXUIElementCreateApplication` → `AXWindows` → 按 `AXTitle` 匹配 → `AXCloseButton` 的 `AXPress`。
- **分阶段计时。** 分别记录回车处理、收起面板、发出按键、剪贴板读取和恢复，与接收器时间对齐。只看端到端会把面板启动抖动和投递失败混在一起。
- **剪贴板要隔离。** 开始前快照全部格式，测试期间只用哨兵文本，结束时仅在内容仍是测试内容时恢复。临时写入用 `ClipboardOptions{Concealed: true}`，避免同步到其他设备。
- **新旧路径同进程交替。** 用开关在随机顺序下跑两条实现，减少系统负载随时间的漂移。测「面板刚打开就回车」时，先等 `focused` 再发回车，另计首次快捷键未聚焦的次数。
- 计时终点是接收器收到完整字节，不含屏幕呈现。

## 打包与试用包

- 包验证和签名见[构建与测试](build.md)。试用包使用 [`build-native-preview.py`](../scripts/build-native-preview.py) 设置独立标识，`preview` build tag 控制显示名、默认数据目录和开机启动设置。
- 原生版通过 `//go:embed` 加载 `templates/markdown`、`locales/native.json` 和菜单栏图标。应用图标由 MyGo 打包。

## 数据与配置

- `config.json` 反序列化到 `map[string]any` 后，数组是 `[]any`。字符串数组用 `configStrings` 读取，它也支持尚未序列化的 `[]string`。
- 数据目录由 `CARET_PROFILE` 覆盖，测试和试用都靠它隔离。
- 首次启动的示例数据在 `App.Run` 之前用事务直接写库，不依赖前端回调，避免空库启动时窗口无内容。
