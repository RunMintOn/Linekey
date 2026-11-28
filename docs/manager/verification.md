# 原生管理窗口改版

以 [HTML 原型](prototype.html) 的 A 四列为设计参考。常规窗口的片段列表和属性栏宽 252、198 点。紧凑窗口分别收至 244、184 点，让双语对照和属性栏在 `1080×600` 同时可用。管理界面文案用英文，译文行为见[中文译文规格](chinese-translation.md)。

复查视觉时，在原型 A 和原生窗口使用相同尺寸与主题，逐块截图比较导航、片段列表、编辑工具栏、属性栏、设置、工具页和对话框。优先比较相同内容及状态。原生源码编辑器的行号留白、自动换行和语法高亮与原型仍有差异。

局部对照样张：[片段列表](screenshots/list.png)、[属性栏](screenshots/properties.png)、[最小窗口深色双语对照](screenshots/parallel-dark.png)、[设置](screenshots/settings.png)、[删除确认](screenshots/delete.png)。

## 原生四栏改版的验收记录

- `go test ./... -count=1` 通过。管理窗口测试覆盖设置、文档返回、双语保存与过期提示、搜索、复制、删除、属性及排序的键盘操作、Usage 和 Skills。
- 当时的隐藏窗口端到端测试通过。更新后按[构建与测试](../build.md)重跑。真实桌面交互尚需独立验收。
