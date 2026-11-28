# 快捷面板审查与修复记录

这份记录保存 `⌘.` 面板在 2026 年 11 月的审查、修复与测量。现行交互见[面板规格](spec.md)。改动后按[构建与测试](../build.md)验收，面板回归测试在 `native_ui_test.go` 的 `TestNativeQuickPanel*`。

## 已修复且易回退的点

| 位置 | 原问题 | 现状与原因 |
|---|---|---|
| `native_panel_forms.go` `panelAction` | 底栏快捷键字形比标签小，键帽文字被固定高度框垂直居中，与右侧标签不在一条基线上 | 边框和背景移到子 `ui.Row`，字形与标签同为 11px。`TestNativeQuickPanelShortcutAlignment` 比较 `Find` 矩形的 `Y` 和 `H` 锁定 |
| `native_panel.go` `searchKey`、`permissionAction` | 粘贴权限失败时 Tab 仍被用于移动列表选中，键盘到不了 `Open Settings` | Tab 分支在 `pasteFailed` 时把焦点交给按钮 Handle，见 [MyGo 焦点说明](../mygo-native-ui.md#焦点tab-顺序与基线对齐) |
| `native_panel.go` `deliverPending` | 变量填完后插入失败会丢表单，重试回到默认值 | Accessibility 失败时恢复 `p.insertion` 并把焦点放回最近字段；`saveEdit` 之外的状态清理改为保留 `pasteFailed`，重呼面板不抹掉提示 |
| `native_panel_forms.go` `fieldView` 底栏 | 在第二个字段点 `Next field` 回到第一个 | 用 `insertion.currentField` 记录最近聚焦下标，焦点在按钮上时不再取到 -1 |
| `native_panel_forms.go` `fieldView` 按键提示 | 最后一个字段按回车会提交，界面只提示 `⌘↵` | 最后一个字段聚焦时显示 `↵ Insert`。换行提示放在多行字段旁，避免按钮获得焦点时底栏的 `Open Settings` 移位 |
| `native_panel_forms.go` 删除确认底栏 | 在底栏插入 `⇧↵ New line` 会把同一行的 `Open Settings` 和 `Insert` 整体左移，依赖标签点击的测试失去目标 | 随焦点变化的提示改放字段标签行，底栏只留动作 |
| `native_panel_forms.go` 放弃确认 | 键盘焦点已在 `Keep editing`，但截图里看不出来 | 给该 `ButtonBase` 加 `.Border(1, ui.Transparent)`，`Focused()` 时换成 `.Border(1, t.Focus)`。`ButtonBase` 没有 `FocusWithin()` |
| `native_settings.go`、`config.go`、`native_panel.go` | 搜索框光标宽度固定为 1 px，没有可调入口 | 新增配置键 `panelCaretWidth`（缺省 1，浮点），用 `vault.searchCaretWidth()` 读，面板用 `.CaretWidth()` 应用。设置入口是 Settings → Quick panel → Search caret width，范围 1–4 px、步进 0.5，回归测试 `TestNativeQuickPanelCaretWidthPreference` |
| `native_panel_forms.go` `panelField` | 关掉焦点环后用底色和 hairline 表示焦点，深色下几乎不可见 | 保留框架焦点环，叠加 `FocusWithin()` 的 accent 边框 |
| `native_panel_forms.go` `saveEdit` | 空标题按 `⌘↵` 无反应；重名只在底栏报错且改名后不消失 | 底部保存按钮不再按标题禁用；标题旁提示 `Enter a title.` / `A snippet already has this title. Use a different title.`，并聚焦标题，改名即清除 |
| `native_panel_forms.go` `backFromEdit` | 放弃确认出现后焦点停在原字段，取消后落到 `Save` | 确认时聚焦 `Keep editing`；取消时回到最近编辑的字段 |
| `native_panel.go` `resultList` | 选中态只靠底色，浅色差 1.14:1 | 选中行加 accent 前导标记 |
| `native_panel.go` `resultList` | 删除确认淡化并遮罩目标标题，按钮写 `Confirm` | 标题保持清晰，预览让位给 `Delete snippet` / `Cancel` |
| `native_style.go` `quickPanelTheme` | 浅色 muted 对画布 3.95:1、对选中行 3.45:1；深色下拉白字对 accent 4.02:1；删除提示 4.06:1 | 见下方色值表 |

## 对比度取值（sRGB 相对亮度，采样离屏 PNG 像素复核）

| 角色 | 浅色 | 深色 | 实测 |
|---|---|---|---|
| `TextMuted` 对选中行 | `#68645c` | `#9b958a` | 4.64:1（原 3.45:1） |
| `Accent` + `AccentText` | `#a93c28` / `#ffffff` | `#e77760` / 画布 `#15141a` | 6.28:1（原深色白字 4.02:1） |
| `Danger` 对删除行 | 同 `Accent` | `#ef9380` | 4.72:1 / 5.35:1 |
| 字段焦点边框对画布 | `#a93c28` | `#e77760` | 满足 3:1 非文本对比 |

深色的强调色改为浅一档并把 `AccentText` 指向画布色，因为它在深色下只用于文字（主按钮 `Insert`、删除动作、下拉高亮）。浅色强调色压深一档后仍与 `AccentText` 白字达标。

## 粘贴前等待

Settings → Quick panel → Delay before paste 接受 1–100 ms 的整数，默认 100 ms。改动会保存到 `panelPasteDelayMS`，下次插入生效。`TestNativeQuickPanelPasteDelayPreference` 覆盖默认值、输入和重新加载。`⌘V` 发出后仍等待 100 ms 再恢复剪贴板。

macOS 15.7.9 上用签名测试版向 Terminal 插入短纯文本。从发送 Enter 到终端收到完整文本的 40 次基线全部成功。中位数 135 ms，P95 155 ms，最大 161 ms。发出 `⌘V` 前的等待中位数约 101 ms。计时终点是终端接收事件，屏幕呈现时间未测。

立即发 `⌘V` 的试跑出现过一次漏贴。25 ms 对照尚无结论。最后一轮因剪贴板恢复检查失败而中止，系统剪贴板仍是测试文本，并带有跨设备同步标记。复测时先隔离剪贴板同步。

<a id="按住-tab-的文字拖影"></a>

## 按住 `Tab` 的文字拖影

按住 `Tab` 越过视口底部、列表持续上滚时，文字看起来像留下两三层轮廓。逐帧检查没有发现同帧重复绘制。现象符合快速滚动时的视觉暂留，当时保留了原来的滚动手感。

实测条件：macOS 15.7.9，内建 120 Hz 屏，760×520，长短条目混排，全程按住 `Tab`。

| 指标 | 结果 |
|---|---|
| 呈现间隔 | 8.33 ms 占 99%，最长 29 ms |
| 同帧是否重复画字 | 否，逐帧检查 380 帧无重影 |
| 每帧位移 | 中位 10.5 点，P95 14 点，约一个字形高度 |
| 平均速度 | 约 1200 点/秒，即 30 行/秒 |

逐帧位移不均匀（约 5–14 点），但把同一段距离改成匀速后拖影仍在，用户判断两者差异可接受。

未决边界：

- 屏幕像素响应（新帧到达后旧位置褪色所需时间）未实测。需要时用短曝光或高速摄影分辨。
- 鼠标滚动后 50 ms 内按 `Tab`，若新选中行仍在视口内，`Tab` 不接管滚动，容器的整行归位会在 `snapSettle`（150 ms）后继续移动列表，离屏复测中原版从 107 移到 120。真机未验证。纯 `Tab` 场景与归位无关：关掉 `ScrollSnap` 前后列表逐帧位置完全一致。

测量方法见 [MyGo 原生 UI](../mygo-native-ui.md#测量真实呈现帧与画面位移)。

## 未验证

- 真实桌面：`⌘.` 唤起、失焦收起、VoiceOver、系统缩放与窗口过场动效。
- 系统辅助功能授权流程与跨应用粘贴（测试替身 `checkInsertionPermission`、`pasteContent`）。失败重试路径只验证到表单与状态恢复。
- 变量表单提交后，离屏测试能在「插入中」截到搜索列表，再模拟失败并恢复表单。真机上是否看得到这一帧仍待确认。若能明显看到列表闪一下，再让表单留在原位，只更新底栏状态。
- 版本参考：MyGo v0.10.0，在 760×520 固定窗口离屏渲染。窗口尺寸不可调，移动端与 RTL 不适用。
