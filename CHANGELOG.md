# 更新日志

本文件记录所有值得注意的变更。格式遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，
版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [1.1.2] - 2026-12-04

### Fixed

- 修复流式「自定义模型」报 `malformed server-sent event JSON`：根因是 `sseFilter.Read()` 在扫到 EOF 时丢弃了 `pending` 中残留的空行，导致吞掉 finish chunk / `[DONE]` 后相邻两个 JSON 帧粘成同一个 `data:` 事件。现在 EOF 前先把残留字节吐干净；同时缓存的 finish chunk 保留完整 `\n\n` 分隔
- 移除 OpenAI 兼容流与内置聊天代理写入响应体的 `: ...` SSE 注释行（排队提示、账号元信息、续写轮次、心跳）：部分第三方「自定义模型」接入层会把流里每一行都当 JSON 解析，注释行会触发解析失败。排队/账号信息改记日志或走 `X-Agnes-Hub-*` 响应头，心跳改为合法的空 `chat.completion.chunk` 帧

## [Unreleased]

### Added

- GitHub Actions 发版流水线（`.github/workflows/release.yml`）：推 tag 自动跑测试、交叉编译、打包 fpk/zip、发布 Release
- CI 流水线（`.github/workflows/ci.yml`）：Ubuntu + Windows 双平台 vet / test / 三平台交叉编译验证
- `SHA256SUMS.txt` 随 Release 发布，支持离线校验产物
- 社区规范文件：`LICENSE`、`SECURITY.md`、`CONTRIBUTING.md`、`CODE_OF_CONDUCT.md`、Issue / PR 模板、`.editorconfig`、`.gitattributes`

### Fixed

- Linux 资产名与自更新匹配规则不一致：`baipiao-hub-linux-*` 不含 `agnes-hub-go` 前缀，导致 Linux / 飞牛端自更新永远返回 `no suitable asset`，只有 Windows 能升级。资产名统一为 `agnes-hub-go-linux-*`
- 兼容客户端发送 `reasoning_effort: "off"` / `reasoning.effort: "off"`：网关在转发前归一化为上游接受的 `none`，避免 WorkBuddy 等接入方因旧别名被上游 Pydantic 校验 400 拒绝；合法档位与数字原样透传

### Changed

- 项目命名统一为 `agnes-hub-go`，中文名定为「Agnes 号池调度台」：fpk 包名、内嵌二进制、Release 资产、启动脚本与运维脚本同步改名；`--baipiao-hub-swap-helper`、旧 cookie 与 `x-baipiao-session` 头保留兼容，避免旧版升级断链
- 图标去官方化：保留 Agnes glyph 便于识别，但主色从官方蓝 `#3248AF` 改为深青 `#0F8B8D`，
  右下角增加三节点汇聚的 hub 标记，避免被误认为官方产品。新增 `tools/build_icons.py`
  作为可复现的纯标准库生成器，`assets/source/glyph.png` 为唯一源图；README hero 配色同步
- `.gitignore` 排除 `.workbuddy/` / `.workbuddy-ai/` 开发笔记与探测产物，不再跟踪内部运维记录
- 控制台重排版：改为左侧分组导航 + 顶栏 + 单页工作台，统一青绿设计 token；总览页按「KPI → 到达密度 → 运行实况 → 账号负载」重排，运行实况图表改为双栏；登录页、表单、表格、弹窗与移动端抽屉导航同步重构；加入克制的交互动效与 `prefers-reduced-motion` 支持
- 对话页与控制台视觉对齐：模式导航改为左侧图标轨道，对话区居中，历史记录独立右栏；登录页、生图/生视频表单、消息气泡与 Markdown 样式统一；移动端加入历史抽屉
- 移除控制台与对话页所有 emoji 图标，改用内联 SVG 或纯文本；关闭按钮、提示徽标、外链箭头均不再依赖系统 emoji 字形
- 重做运行实况的「多账号分配」图：由按账号逐行横条改为 0~100% 堆叠占比条，解决账号多时条形压缩成一条直线、X/Y 轴语义难懂的问题；每段显示占比，图例补齐账号名，画布高度收紧
- README 重排：首屏改为「定位 + 徽章 + 导航 + 五条特性」，新增请求链路图与「单 key 转发 vs 本网关」对照，
  限流机制前移到第 4 节，参考类内容（接口表 / 目录树 / 数据目录 / 自更新 / 测试覆盖）收进折叠块，
  全文交叉引用改为锚点链接

## [1.1.1] - 2026-12-04

基线为功能完整的 master 线（含韧性层与截断续写），不是删功能的 v1.1.0 分支。

### Added

- **AIMD 自适应 RPM 上限探测**（默认关闭）：免费账号实测密集连打 20 次无 429，标称 10 RPM 偏保守。
  开启后连续成功加性上探突破标称上限（上限 `rpm_probe_max_factor`，默认 3.0），遇 429 乘性快速回落。
  只作用于 `free` / `text` 池，不污染 image / video / enterprise。
- **`/v1/responses` 智能路由**：`auto`（默认，探测上游端点后决定透传或转换）/ `passthrough` / `bridge` 三模式。
  新增 `internal/responses` 包做 Responses ↔ Chat 双向转换，支持 Codex `additional_tools`。
- **Windows 托盘宿主源码**（`tray/`，C# / .NET 8 WinForms）：常驻通知区，可打开控制台 / 重启 / 停止，
  hub 未运行时自动拉起。配置改为相对路径，整个目录可搬家。

### Changed

- 版本号 `1.0.39` → `1.1.1`，高于已发布的 `1.1.0` 包，避免用户误以为降级
- 自更新仓库地址切到 `liem0352/agnes-hub-go`
- 流式空闲看门狗默认值 `60s` → `600s`：慢推理模型思考超过 90s 才吐首 token 时，旧默认值会主动 cancel 上游，
  表现为客户端「等待模型响应」卡死

### Fixed

- 视频提交字段白名单补齐

## [1.0.39] - 2026-10-12

### Changed

- `StripContentPolicy` 默认值 `true` → `false`，与 gzip 同批摘除请求体改写。重开前须先对大体积 / 多标签字面量请求体做回归测试

## [1.0.38] - 2026-10-12

### Fixed

- **根治「会话渐变卡死」**：`UpstreamRequestGzip` 默认开启时，网关把大体积请求体压缩发往上游，
  上游对大 gzip 体解压失败并返回误导性 401 `Invalid token`，触发账号级联熔断直至账号池被抽干。
  gzip 默认改回 `false`；同时 401/403 分支前置识别 `ContextWindowExceeded`，命中则改写为 400 直接交还客户端，
  不熔断、不换站——超长请求从此不再误伤账号

## [1.0.37] - 2026-10-12

### Fixed

- 关闭服务端 keep-alive：网关重启后客户端连接池仍认为旧连接存活，会把请求写进半死连接并触发 TCP 重传超时
  （十几分钟无响应，而网关侧 accepted / pending 全为 0）。关闭后每次请求新建连接，代价是一次局域网握手

## [1.0.36] - 2026-10-11

### Fixed

- 客户端断开导致并发信号量泄漏，长时间运行后渐变卡死

### Added

- 站点优先级五模式（`cn_only` / `com_only` / `com_first` / `cn_first` / `random`）与 401/403 换站

## [1.0.35] - 2026-10-10

### Changed

- 软失败预算耗尽时返回带原因的 502，而不是静默透传空内容

## [1.0.34] - 2026-10-10

### Added

- 韧性层：软失败换号重发 + 流式自动恢复。目标是把「除网络故障与上游彻底失效外的所有中断」在网关内消化

## [1.0.33] - 2026-10-09

### Added

- 上游 MAX_TOKENS 截断自动续写：把已产出文本作为 assistant 上下文追加续写指令，网关内重新排队，
  客户端只看到一条完整响应

## [1.0.11] - 2026-09-28

### Added

- 流式空闲看门狗（`stream_idle_timeout_ms`）

[Unreleased]: https://github.com/liem0352/agnes-hub-go/compare/v1.1.1...HEAD
[1.1.1]: https://github.com/liem0352/agnes-hub-go/compare/v1.0.39...v1.1.1
[1.0.39]: https://github.com/liem0352/agnes-hub-go/compare/v1.0.38...v1.0.39
[1.0.38]: https://github.com/liem0352/agnes-hub-go/compare/v1.0.37...v1.0.38
[1.0.37]: https://github.com/liem0352/agnes-hub-go/compare/v1.0.36...v1.0.37
[1.0.36]: https://github.com/liem0352/agnes-hub-go/compare/v1.0.35...v1.0.36
[1.0.35]: https://github.com/liem0352/agnes-hub-go/compare/v1.0.34...v1.0.35
[1.0.34]: https://github.com/liem0352/agnes-hub-go/compare/v1.0.33...v1.0.34
[1.0.33]: https://github.com/liem0352/agnes-hub-go/compare/v1.0.11...v1.0.33
