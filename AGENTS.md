# Linekey

开始前读取仓库根目录的 `HANDOFF.md`（如存在）。

- 快捷面板、全局快捷键或粘贴失败恢复，读 [快捷面板规格](docs/quick-panel/spec.md)和[验收记录](docs/quick-panel/verification.md)。
- 插入失败、漏贴、剪贴板被替换，或要测真实跨应用粘贴，先读[粘贴可靠性报告](docs/quick-panel/paste-reliability.md)。测量手法见 [MyGo 原生 UI](docs/mygo-native-ui.md#测量真实粘贴链路)。
- 管理窗口布局，读[四栏设计与验收](docs/manager/verification.md)。中文对照、自动保存或过期提示，读[中文译文规格](docs/manager/chinese-translation.md)。
- MyGo 控件、焦点、离屏测试和隐藏窗口，读 [MyGo 原生 UI](docs/mygo-native-ui.md)。
- 构建、应用标识、签名、替换已安装包及发布，读[构建与测试](docs/build.md)。真实桌面验收先取得许可。
- 提交或更新 awesome-mygo 收录条目，读[提交到 awesome-mygo](docs/awesome-mygo-listing.md)。
- 应用和菜单栏图标，读[图标设计](docs/icon-design.md)。更新 README 字标或截图，按[素材生成步骤](scripts/readme/README.md)操作。

## Agent skills

### Issue tracker

Issues and specs live as markdown files under `.scratch/<feature-slug>/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Five canonical roles, label strings equal to role names. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context layout with a root `GLOSSARY.md` and `docs/adr/`. See `docs/agents/domain.md`.
