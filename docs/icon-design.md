# Linekey 图标

应用图标采用「纸页切口」。深莓红圆角底上放粉白纸页，右侧有一道斜角缺口。外沿用纯色，整体保持平面。1024×1024 像素画布上，主体为 824×824 像素，四边各留 100 像素。这一比例来自 macOS 15 启动台的尺寸对照。

菜单栏采用「抽页」。斜放的纸片和托盘在小尺寸下仍容易辨认。源图是 36×36 像素，按 18 点模板图像显示，颜色跟随菜单栏。

从仓库根目录生成资源。

```sh
swift scripts/generate-app-icon.swift
swift scripts/generate-icon.swift
```

应用图标输出为 `assets/img/caret.png`，由 `mygo.json` 用来生成包内 `AppIcon.icns`。菜单栏图标输出为 `assets/img/caret-tray.png`，由 `main.go` 嵌入。打包后按[构建与测试](build.md)检查包内图标。更新 README 字标时用[素材生成脚本](../scripts/readme/README.md)重新生成浅色和深色两份。
