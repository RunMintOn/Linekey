# README 素材生成

需要 Node.js 22 或更新版本及 Google Chrome。脚本通过 Playwright 启动无头浏览器，产物写到指定目录。应用本身用 Go 和 MyGo 构建。

在仓库根目录运行。

```sh
npm --prefix scripts/readme ci
work=$(mktemp -d)
mkdir -p "$work/raw"

node scripts/readme/render-lockup.mjs "$work/artwork"

CARET_TEST_SCREENSHOTS="$work/raw" go test -count=1 \
  -run '^(TestNativeQuickPanelActions|TestNativeManagerSearchDuplicateAndDelete)$' .
node scripts/readme/render-shots.mjs \
  "$work/raw/panel-light.png" "$work/raw/manager-edit.png" "$work/artwork"

node scripts/readme/render-preview.mjs "$work/preview"
```

- `artwork/linekey-lockup-{light,dark}.png` 来自现用应用图标和 Marcellus 字体，审核后复制到 `assets/img/`。
- `artwork/quick-panel.png` 和 `artwork/manager.png` 来自离屏测试中的通用示例。生成正式展示图时，可以换成另外两张截图。面板为 760×520 点，管理窗口为 1360×860 点，支持 1x 和 2x PNG。审核后复制到 `screenshots/`。
- `preview/` 包含两份 README 各自的浅色和深色预览。预览读取仓库当前图片。替换图片后，重新运行最后一条命令检查显示效果。
