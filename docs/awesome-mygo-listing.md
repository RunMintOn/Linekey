# 提交到 awesome-mygo

Linekey 收录在 [awesome-mygo](https://github.com/yldm-tech/awesome-mygo)（站点 awesomemygo.dev）。
数据在 `yldm-tech/awesome-mygo` 仓库，一个条目一个文件，`pnpm test` 会校验每个条目。

## 条目位置

| 内容 | 路径 |
| --- | --- |
| 条目 | `packages/catalog/data/apps/linekey.json` |
| schema | `packages/catalog/data/schema/app.schema.json`、`common.schema.json` |
| 截图 | `apps/web/public/shots/linekey.webp`，约 1200px 宽 |
| 图标 | `apps/web/public/icons/linekey.webp`，128px，文件名必须等于 slug |

## 三种入口

| 入口 | 结果 | 前提 |
| --- | --- | --- |
| 站点 awesomemygo.dev 的 Submit 表单 | 机器人开 PR | 无需 GitHub 账号 |
| Issue 里贴条目 | 机器人开 PR 并关闭 issue | GitHub 账号 |
| fork 后手改并提 PR | 自己控制全部内容 | 需本地跑 `pnpm test` |

2.3.0 走的是 issue 路线，最省事。相关代码：`apps/web/src/server/issue.ts`、
`packages/catalog/src/entry.ts`（`submissionFromIssue`、`pastedEntryProblem`）、
`packages/enrich/src/source.ts`（截图判定）。

## Issue 路线的硬约束

- issue body 必须含字面量 `` `packages/catalog/data/` ``，工作流 `issue-submission.yml` 才会触发。
- 路径行格式 `` <任意不含反引号的前缀>: `packages/catalog/data/apps/linekey.json` ``，
  其后紧跟 json 代码块；代码块之后再放可选的 `Screenshot: <url>` 行。
- ==JSON 里不能出现 `screenshot` 和 `icon.file`==，`pastedEntryProblem` 会直接拒绝，理由是仓库里的图片由维护流程添加。这两项由机器人补齐。
- 条目字符串长度上限 16 KB（`MAX_SUBMISSION`）。
- 截图链接须 `https://`、不含空格引号反引号尖括号、不超过 300 字符。给
  `https://raw.githubusercontent.com/RunMintOn/Linekey/main/screenshots/quick-panel.png` 可用。
- 不给截图链接时，机器人扫 README 图片和 `screenshots/` 目录，用 `shotProblem` 判定：宽度
  ≥600、非方形、非竖版、宽高比 ≤2.4。`assets/img/linekey-lockup-*.png` 是 1059×426（2.49），
  判为 banner 被跳过，因此落在 `screenshots/quick-panel.png`。
- 图标由机器人从 `mygo.json` 的 `icon`（`assets/img/caret.png`）抠图生成。

## 已确认的字段取值

```
kind: "native"        # 窗口由 MyGo 原生 UI 绘制
platforms: ["mac"]
group: "system"       # 与同类的 Sokki 一致；GROUP_CATEGORY 映射到 UtilitiesApplication
url / repo: https://github.com/RunMintOn/Linekey / RunMintOn/Linekey
summary / description: en 必填，zh-CN、zh-TW、ja、ko 可选，缺省回退英文
```

`category` 可省略，由 `group` 推出。`added` 由机器人按 issue 创建时间写入，手写时用当前 UTC 时间。

## 分数门槛

`packages/catalog/src/score.ts` 的权重：stars 30、activity 25、openness 20、likes 15、release 10。
入选 30 天后低于 20 分的条目由 `prune.yml` 提议移除。

MIT 让 openness 拿满 20 分。按 2.3.0 发版时的数据估算（star 与 likes 均为 0，12 周窗口内 1 天发版）
总分约 38，其中 star 与 likes 两项为 0，长期要靠 star 和持续提交维持。此分数为本地按公式推算，
未与站点实际值核对。

## 当前状态

2026-11-28：issue [#1033](https://github.com/yldm-tech/awesome-mygo/issues/1033) 触发机器人开出 PR
[#1034](https://github.com/yldm-tech/awesome-mygo/pull/1034)。机器人补齐了图标与截图，五语言文案按提交内容保留；
CI `check` 与 Cloudflare 预览部署均通过，等待维护者合入。合并前不要重复提交。

后续仓库更名、链接失效等变更由维护者的 `verify.yml` 每周检查并自动提 PR，一般无需手改。
