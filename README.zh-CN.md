<p align="right"><sub><a href="README.md">English</a> · 简体中文</sub></p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/img/linekey-lockup-dark.png">
    <img src="assets/img/linekey-lockup-light.png" width="330" alt="Linekey">
  </picture>
</p>

<p align="center">
  保存一次，随处插入。<br>
  macOS 上的本地文本扩展器与片段管理器。
</p>

<p align="center">
  <sub>macOS 12+ · Apple Silicon · 本地 SQLite · 无遥测</sub>
</p>

---

写邮件、回客服、发周报，大部分句子都重复过。Linekey 把这些句子存成条目，按 `⌘.` 呼出面板，输入几个字，回车，文本就落在当前光标处。邮件模板、代码片段、AI 提示词共用一套库，数据保存在本机 SQLite 文件中。

<p align="center">
  <img src="screenshots/quick-panel.png" width="740" alt="Linekey 快捷面板">
</p>

## 目录

[主要功能](#主要功能) · [动态占位符](#动态占位符) · [快捷键](#快捷键) · [隐私](#隐私) · [入门](#入门) · [使用](#使用) · [故障排除](#故障排除) · [从源码构建](#从源码构建) · [常见问题](#常见问题) · [联系与支持](#联系与支持)

## 主要功能

|  |  |
|:--|:--|
| **随处呼出**<br>`⌘.` 从任何应用打开面板，搜索、回车，文本直接进入原来的输入框。 | **相关性搜索**<br>名字、正文、多词查询一起排序，也可以输入 `/` 直接进入外部 Skills。 |
| **动态占位符**<br>插入时解析日期、剪贴板、下拉选项和临时输入，同一句话每次都是新的。 | **全键盘操作**<br>`Tab`、`↑ ↓` 移动候选，焦点留在搜索框，手不离键盘。 |
| **组织与归档**<br>分类、状态、备注和累计使用排行，都在独立的管理窗口里。 | **外部 Skills**<br>挂上目录，浏览条目原文，复制或整段插入。 |
| **Markdown 与 HTML**<br>条目支持富文本，插入后保留加粗、列表和链接。 | **中文译文**<br>手工保存对照译文，原文改动时提醒更新。 |
| **浅色与深色**<br>跟随系统或手动切换，面板、管理窗口和设置保持一致。 | **多语言示例**<br>内置示例片段支持英语、德语、西班牙语、法语、意大利语和葡萄牙语。 |

兼容 Microsoft Office（Word、Excel、Outlook）、Gmail、Chrome、Firefox、Edge、VS Code、Visual Studio、ChatGPT、MidJourney 等任意接收粘贴的应用。

<p align="center">
  <img src="screenshots/manager.png" width="880" alt="Linekey 管理窗口">
</p>

## 动态占位符

条目正文里写占位符，插入时按现场情况展开。

| 类型 | 语法 | 示例 |
|------|------|------|
| 日期 | `{{date}}` `{{date:long}}` `{{date:+7}}` | `2024-01-15`，`January 15, 2024` |
| 日期 + 格式 | `{{date:-7\|long}}` `{{date:+30\|DD/MM/YYYY}}` | 带格式的偏移 |
| 时间 | `{{time}}` `{{time:12h}}` | `14:30`，`2:30 PM` |
| 日期时间 | `{{datetime}}` `{{datetime:-1\|short}}` | `2024-01-15 14:30` |
| 剪贴板 | `{{clipboard}}` | 当前剪贴板内容 |
| 输入 | `{{input:Name}}` `{{input:Email=default}}` | 插入前填一个值 |
| 选择 | `{{select:Size=S,*M,L}}` | 下拉菜单，`*` 为默认项 |
| 多行文本 | `{{textarea:Notes}}` | 插入前写一段 |
| 区域设置 | `{{date@de}}` `{{date:long@en-US}}` | 本地化格式 |
| 交叉插入 | `{{phrase:a1b2c3d}}` | 通过短 ID 嵌入另一个条目 |

`\{{date}}` 插入字面量 `{{date}}`。交叉插入的短 ID 在三点菜单里复制，嵌套条目会递归展开，并带循环保护。

## 快捷键

| 操作 | 按键 |
|:--|:--|
| 打开快捷面板 | `⌘.` |
| 移动候选 | `Tab` / `⇧Tab`，或 `↑` `↓` |
| 插入当前条目 | `Enter` |
| 仅复制到剪贴板 | `⌥Enter` |
| 打开管理窗口 | `⌘,` |
| 关闭面板 | `Esc` |

## 隐私

- **数据留在本机。** 条目写在本地 SQLite 文件里，可以放到 iCloud Drive、Google Drive、Dropbox 等云盘目录自行同步。
- **没有账号和服务器。** 不需要注册，也没有收集数据的后端。
- **没有遥测。** 不发送使用统计，不做行为分析。
- **开源。** Linekey 自有代码使用 [MIT 许可证](LICENSE)。

## 入门

### 前提条件

macOS 12 或更高版本，Apple Silicon。

### 安装

从[最新发布](https://github.com/RunMintOn/Linekey/releases/latest)下载 `linekey-<版本>-arm64.dmg`，打开后把 Linekey 拖到窗口里的「应用程序」文件夹。

下载的安装包使用 ad-hoc 签名，没有公证，所以 macOS 会拦住首次启动。允许一次即可：

1. 双击 Linekey，macOS 提示无法验证这个应用，应用不会打开。关掉提示。
2. 打开「系统设置 → 隐私与安全性」，在「安全性」区域点 Linekey 旁边的「仍要打开」。
3. 输入密码，再点「打开」。

之后再启动不需要重复允许。每个版本的 ad-hoc 签名都不同，升级后的首次启动还要再允许一次。macOS 也会把升级当成一个新应用，所以升级后要重做下面的辅助功能授权，先从列表里删掉旧的 Linekey 条目。

如果 macOS 提示应用已损坏，先清除下载隔离标记再打开。

```bash
xattr -dr com.apple.quarantine /Applications/Linekey.app
```

首次跨应用插入前，在「系统设置 → 隐私与安全性 → 辅助功能」中允许 Linekey。它使用独立应用标识 `local.caret.desktop`，其他应用的授权不会自动继承。

### 第一分钟

1. 按 `⌘.` 打开面板。
2. 输入几个字搜索条目。
3. 按 `Enter`，文本落到光标处。

## 使用

- **新建条目** 在面板点 `+`，或在管理窗口按 `⌘N`。
- **编辑条目** 在管理窗口选中条目，或在面板的 `More` 菜单选 `Edit Phrase`。
- **删除条目** 在管理窗口的属性栏选 `Delete phrase` 并确认。
- **复制条目** 点「复制」，或用 `⌥Enter` 只把内容放进剪贴板。
- **收起面板** 按 `Esc`，面板仍留在菜单栏。点菜单栏的「抽页」图标可以随时再打开。
- **主题** 在设置里跟随系统，或固定浅色、深色。
- **数据库位置** 在设置里改到云盘目录，多台设备共用同一份条目。

## 故障排除

- **快捷键没反应** 确认应用正在后台运行，必要时重启。菜单栏图标始终可以点开面板。
- **插入没有落到目标应用** 重新检查辅助功能授权。应用更新后如果换了签名，需要在授权列表里移除旧条目再添加一次。

## 从源码构建

需要 Go 1.27.3 或更高版本，以及 Git。

```bash
# 开发模式
CARET_PROFILE=/tmp/caret-dev go tool mygo dev

# 测试
go test ./...

# 生产构建，生成 .app
go tool mygo build -skip-dmg

# 生成 .app 和 DMG
go tool mygo build
```

本机构建默认使用 ad-hoc 签名，无需 Apple 开发者证书。替换现有签名版时，沿用它的应用标识和签名身份，以保留辅助功能授权。用于公开下载的安装包可单独配置 Developer ID 签名和公证。

从 Caret 或 Text Snippets 升级会沿用 `~/Library/Application Support/caret/` 中的配置和数据库，包括配置里自定义的 `dbPath`。

试用构建运行 `python3 scripts/build-native-preview.py`，生成 `build/native-preview/darwin-arm64/Linekey Preview.app`。它使用独立的应用标识和 `~/Library/Application Support/caret-native-preview/` 数据目录，测试 `⌘.` 前先退出正在运行的 Linekey。

原生窗口的离屏与打包验证见[构建与测试](docs/build.md)。

## 常见问题

- **怎么跨设备同步？** 在设置里把数据库位置指向云盘目录。
- **数据会上传吗？** 不会。Linekey 只读写本地文件。
- **可以装在多台 Mac 上吗？** 可以。
- **能自己编译吗？** 能，步骤见[从源码构建](#从源码构建)。

## 联系与支持

帮助文档随应用内置，可从 Manage → Settings → About → Documentation 打开。目前没有在线购买、自动更新或远端支持入口。

第三方信息见[应用内致谢](templates/markdown/credits.md)和 [Marcellus 字体许可](assets/licenses/font-marcellus.md)。

应用图标「纸页切口」由 `swift scripts/generate-app-icon.swift` 生成，输出 `assets/img/caret.png`，是带透明边缘的 1024×1024 PNG。菜单栏「抽页」图标由 `swift scripts/generate-icon.swift` 生成，以模板图像方式随菜单栏深浅切换。README 顶部的字标沿用同一套酒红与米色，用 Marcellus 字体排版，在深浅两种主题下各出一版。

<p align="center">
  <sub>为 macOS 而做 · 本地优先 · 无需账号</sub>
</p>
