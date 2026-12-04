# agnes-hub-go

[![release](https://github.com/liem0352/agnes-hub-go/actions/workflows/release.yml/badge.svg)](https://github.com/liem0352/agnes-hub-go/actions/workflows/release.yml)
[![ci](https://github.com/liem0352/agnes-hub-go/actions/workflows/ci.yml/badge.svg)](https://github.com/liem0352/agnes-hub-go/actions/workflows/ci.yml)
[![latest release](https://img.shields.io/github/v/release/liem0352/agnes-hub-go?label=release)](https://github.com/liem0352/agnes-hub-go/releases)
[![go](https://img.shields.io/github/go-mod/go-version/liem0352/agnes-hub-go)](go.mod)
[![license](https://img.shields.io/github/license/liem0352/agnes-hub-go)](LICENSE)
[![deps](https://img.shields.io/badge/deps-zero-brightgreen)](go.mod)

Agnes AI 的**多账号聚合中转 + RPM 限流排队网关**。

一句话说明它解决什么：把「20 RPM 硬墙 → 弹超限提示 → 无人值守任务断线」
变成「**网关自己排队等候，客户端永远拿不到 429**」，并把多个独立账号聚合成
线性可扩容的池，按模态（文本 / 生图 / 生视频）分工承载各自的 RPM。

客户端只需要填一个模型名 `agnes-auto`，其余全部交给网关。

- 纯 Go 标准库实现，**零第三方依赖**（规避代理被墙与供应链风险）
- 单文件可执行程序，无运行时依赖，可直接交叉编译到飞牛 NAS
- 跨平台运行期数据：全 JSON 文件，免 SSH 即可备份 / 迁移
- **内置自更新**：定时向 GitHub Releases 查新版本，控制台一键更新（见 7.1 节）

> **部署前必读**：[SECURITY.md](SECURITY.md)。本程序默认假设只在本机回环地址运行，
> 不提供 TLS。改成对外监听前请先完成该文档第 3 节的加固清单。

### 文档索引

| 文档 | 内容 |
| --- | --- |
| [README.md](README.md) | 使用、配置、限流机制、协议兼容、打包部署（本文件） |
| [SECURITY.md](SECURITY.md) | 漏洞报告渠道、部署加固要求、威胁模型、已知取舍 |
| [CONTRIBUTING.md](CONTRIBUTING.md) | 开发环境、硬性约定、提交规范、发版流程 |
| [CHANGELOG.md](CHANGELOG.md) | 版本变更记录 |
| [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | 社区行为准则 |

### 直接下载

[Releases](https://github.com/liem0352/agnes-hub-go/releases) 里按平台提供
（程序会定时向本仓库 GitHub Releases 查新版本，见 7.1 节）：

| 资产 | 用途 |
| --- | --- |
| `agnes-hub-go-windows-<版本>.zip` | **Windows 绿色版**：解压即用，含 `agnes-hub-go.exe` + `agnes-hub-go.bat` + 说明，无需安装 Go 或任何运行时，支持 Win10+ |
| `agnes-hub-go.exe` | Windows x64 裸二进制（自更新会下载它；手动运行请用上面的 zip） |
| `agnes-hub-go-linux-amd64` | 飞牛 fnOS / 通用 Linux x64 |
| `agnes-hub-go-linux-arm64` | Linux ARM64 |
| `baipiao-hub-<版本>.fpk` | 飞牛 fnOS 应用中心安装包 |
| `SHA256SUMS.txt` | 上述产物的 SHA256，可离线校验后再运行 |


---

## 1. 快速开始（Windows）

双击 `agnes-hub-go.bat` 即可。

脚本会做三件事：先检查端口是否被占用 → 没有 `agnes-hub-go.exe` 就尝试用本机
Go 编译 → 以前台方式启动服务。**关闭窗口即停止服务**，不注册服务、不设开机自启。

> **端口冲突提示**：默认端口 `4142` 与早期 Python 版 agnes-hub 相同（便于直接
> 切换，客户端配置不用改）。若该端口已被占用，bat 会打印出占用记录并给出两条
> 处理办法，而不是抛出一句难懂的系统英文错误。

### 可选：系统托盘宿主

Windows 绿色版额外带一个 `agnes-hub-tray.exe`（C# / .NET 8 WinForms，源码在 `tray/`）。
双击后常驻通知区域，右键可「打开控制台 / 重启服务 / 停止服务 / 退出」，
启动时若 hub 未运行会自动拉起。

- 图标用 exe 同目录的 `agnes-hub-tray.ico`，配置用同目录的 `tray-config.json`（**均已改为相对路径**，整个目录拷走也能用）。
- 依赖系统已装 **.NET 8 Desktop Runtime**（不是自包含单文件）。
- 重新构建：`python tools/build_tray.py --out <发布目录>`（需本机 .NET 8 SDK）。

首次启动后打开控制台 <http://127.0.0.1:4142/console>，使用安装时设置的管理员密码登录
（飞牛安装向导中可填管理员密码；本地首次运行会生成一个初始密码，登录后请**立即修改**）。
然后在「账号池」里添加你的 Agnes 账号：

| 字段 | 说明 |
| --- | --- |
| 账号名称 | 自定义，支持中文（网关会自动做 latin-1 头转义） |
| API Key | 上游 Agnes 的 key |
| 账号类型 | `free` / `enterprise` / `tokenplan` / `amd` / `openrouter`，决定各池的基线 RPM |
| 上游地址 | 国际站 `https://apihub.agnes-ai.com/v1`，中国站 `https://apihub.agnes-ai.cn/v1`（注意是 `apihub.` 前缀，不是 `api.`；用文档站的 key 打 `api.agnes-ai.cn` 会 401） |
| 模型清单 | **按模态分组**声明该 key 真实可调用的模型，见第 4 节 |

再从「密钥」Tab 签发一把下游密钥，就可以按第 3 节的方式接入了。

---

## 2. 目录结构

```
agnes-hub-go/
├── main.go                     入口：标志解析、优雅关闭、启动横幅
├── go.mod                      模块定义（go 1.22，零第三方依赖）
├── listener_linux.go           Linux 监听（SO_REUSEPORT）
├── listener_other.go           其它平台监听（构建标签）
├── agnes-hub-go.bat            Windows 一键启动（GBK + CRLF 编码，中文 cmd 必需）
├── baipiao-hub.bat             备用启动脚本
├── internal/
│   ├── config/                 全部持久化状态（JSON 原子写、密码、密钥、任务映射）
│   ├── pool/                   模型名 → 池分类（限流桶）、模态 ↔ 池 换算
│   ├── pacer/                  FIFO 严格节拍器（限流正确性的根）
│   ├── hub/                    调度核心：候选筛选、粘性溢出、熔断、二维校准
│   ├── relay/                  转发层：排队、重试、换账号、响应回译
│   │   ├── continuation.go     MAX_TOKENS 截断自动续写
│   │   └── resilience.go       软失败换号重发 + 流式自动恢复
│   ├── intent/                 agnes-auto 意图判定与请求/响应适配（含 cache.go）
│   ├── responses/              Responses ↔ Chat 双向协议转换（Codex 兼容层）
│   ├── updater/                自更新：版本比较、资产选择、Windows 助手换文件
│   └── web/                    HTTP 层 + 内嵌控制台单页
│       ├── server.go           对外 API 路由
│       ├── console.go          管理控制台 /api/*
│       ├── responses_route.go  /v1/responses 智能路由（探测 + 桥接）
│       └── static/             控制台 / 聊天页 HTML + JS + logo
├── tray/                       Windows 托盘宿主（C# / .NET 8 WinForms，独立工程）
│   ├── Program.cs              托盘逻辑：NotifyIcon + 右键菜单 + 自动拉起 hub
│   ├── agnes-hub-tray.csproj   项目文件（单文件发布，框架依赖）
│   ├── app.ico                 Agnes 官方标志（托盘图标源）
│   └── tray-config.example.json  配置模板（相对路径）
├── tools/
│   ├── bat_src.utf8            bat 的 UTF-8 源码（要改启动脚本请改这个）
│   ├── make_bat.py             生成 GBK + CRLF 的 agnes-hub-go.bat
│   ├── check_bat.py            实测 bat 的编码与三个分支（不启动服务）
│   ├── build_tray.py           构建并部署托盘宿主到发布目录
│   ├── smoke_test.py           零配额端到端冒烟（不碰上游）
│   ├── build_fpk.py            打包飞牛 fnOS 的 .fpk 安装包（不碰上游）
│   ├── install_fpk_nas.py      SSH 上传 + 安装 .fpk 到飞牛（口令走环境变量）
│   ├── hot_deploy.py           二进制热更（不停机替换 NAS 上的服务）
│   ├── nas_op.py               飞牛端运维辅助（启停 / 状态 / 日志）
│   ├── reinstall_nas.py        飞牛端重装
│   ├── release.py              发布打包（含版本与资产清单）
│   ├── publish_assets.py       上传 Release 资产
│   ├── multi_account_probe.py  多账号吞吐探针（本地 mock 上游，零配额）
│   ├── analyze_captures.py     请求字段抓取分析（排障用）
│   ├── write_chat.py / .ps1    控制台聊天页辅助脚本
│   └── release_notes.md        发布说明
├── assets/
│   ├── ICON.PNG                飞牛应用中心列表图标（64×64）
│   ├── ICON_256.PNG            飞牛应用详情页图标（256×256）
│   └── logo.png                Logo 源文件（512×512）
└── data/                       运行期数据（首次启动自动创建，勿提交）
```

### 修改启动脚本的正确姿势

中文 Windows 的 cmd 按 **GBK** 逐行解析 `.bat`。若文件是 UTF-8，含中文的行会被
字节错位切分，报 `'xxx' is not recognized as an internal or external command`，
并破坏 `if (...)` 复合块的括号配对 —— 本该跳过的分支反而被执行。

所以：**不要直接编辑 `agnes-hub-go.bat`**（编辑类工具默认写 UTF-8 + LF），
而是改 `tools/bat_src.utf8`，然后：

```bash
python tools/make_bat.py      # 生成 GBK + CRLF 的 bat，自带编码自检
python tools/check_bat.py     # 实测三个分支：直达 RUN / 无 go / 端口被占用
```

---

## 3. 客户端接入

任何 OpenAI 兼容客户端都可直接使用：

```
Base URL   http://127.0.0.1:4142/v1
API Key    控制台「密钥」Tab 里签发的那把 sk-agnes-xxxx
Model      agnes-auto
```

- 想要局域网内其它机器也能用，把 bat 里的 `HOST` 改成 `0.0.0.0`
  （或 `set AGNES_HUB_HOST=0.0.0.0`）。**此时务必先改掉初始密码**。
- 也可以直接指定具体模型名（如 `agnes-image-2.5-flash`）绕过自动判定，
  网关会尊重显式模型，绝不用内容判定去覆盖它。

### 接口一览

| 端点 | 用途 |
| --- | --- |
| `POST /v1/chat/completions` | 主入口，三模态都走这里；支持 `stream=true`（SSE） |
| `POST /v1/responses`、`POST /v1/messages` | 兼容 Anthropic / Responses 形态 |
| `POST /v1/images/generations` | 显式生图端点（端点即意图） |
| `POST /v1/videos` | 显式生视频提交（异步任务） |
| `GET /v1/videos/{job_id}` | 轮询视频任务；下游只见 job_id，网关负责映射上游 video_id |
| `GET /agnesapi` | 视频结果查询（按 video_id 取 URL）；`v1` 路径双斜杠坑的绕行入口 |
| `GET /v1/models` | 模型目录（含 `agnes-auto` 与全部已知模型 + 别名） |
| `POST /v1/intent/preview` | **干跑**：只判模态、不调上游、不消耗配额 |
| `GET /metrics` | Prometheus 格式运行指标 |
| `GET /healthz` | 健康检查 |

### `/v1/responses` 路由模式

网关对 `POST /v1/responses` 提供三种路由模式，由控制台「路由与重试」区域的
「Responses 路由模式」与「探测缓存（分钟）」控制（对应配置项 `responses_mode`
和 `responses_probe_ttl_min`），保存后立即生效、无需重启。

| 模式（`responses_mode`） | 行为 | 适用场景 |
| --- | --- | --- |
| `auto`（默认） | 先探测上游 `/responses` 是否可用，可用则原样透传、不可用则走 Responses→Chat→Responses 协议转换 | 绝大多数场景；既能用上游原生 Responses 语义，又能兼容不支持该端点的上游 |
| `passthrough` | 强制原样透传，跳过可用性探测和协议转换 | 明确知道上游支持 `/responses`、需要完整原生语义（reasoning / function_call / 增量事件）；上游实际不支持时请求直接失败，不会自动降级 |
| `bridge` | 强制走 Responses→Chat→Responses 协议转换，永不使用上游 `/responses` | 上游 `/responses` 实现有缺陷，或需要统一复用网关的 Chat 链路（账号池、重试、限流、内容审查）；代价是丢失上游原生 Responses 的部分高级事件字段 |

探测机制（`auto` 模式）：网关用一次轻量请求判断上游 `/responses` 是否可用，结果按
`responses_probe_ttl_min` 缓存（默认 60 分钟），命中缓存期间不再重复探测，缓存过期后
下一次请求重新探测。该值填 `0` 表示每次请求都重新探测（不推荐，会显著增加上游负担），
负数会自动回落默认值。`passthrough` / `bridge` 模式不发起探测，该配置项对二者无效。

Codex CLI 接入示例（`~/.codex/config.toml`，把 Base URL 指向本网关的 `/v1`）：

```toml
model_provider = "agnes-hub"

[model_providers.agnes-hub]
name = "agnes-hub"
base_url = "http://127.0.0.1:4142/v1"
env_key = "AGNES_HUB_API_KEY"   # 控制台「密钥」Tab 签发的 sk-agnes-xxxx
wire_api = "responses"          # 走网关 /v1/responses，由上表的路由模式决定透传还是转换
```

---

## 4. 多账号调配：按模态分工

这是本网关相比「单 key 转发脚本」的核心增量。上游一个 key 往往只买了某一种
模态的额度，而**限流是按模型类型分桶的**（官方限流表更新 2026-06-28）：

| 池分类 | free | enterprise | tokenplan | amd | openrouter |
| --- | --- | --- | --- | --- | --- |
| `text` | 10 | 40 | 1000 | 20 | 20 |
| `image_1k` / `image_2k` | 20 / 10 | 40 / 20 | 100 / 80 | 1 / 1 | 1 / 1 |
| `image_3k` / `image_4k` | 1 / 1 | 1 / 1 | 1 / 1 | 1 / 1 | 1 / 1 |
| `video` | 1 | 2 | 5 | 1 | 1 |

### 模型清单（model_manifest）的语义

控制台里每个账号都按模态填三份清单，**空数组与不填是不一样的**：

| 取值 | 含义 | 调度行为 |
| --- | --- | --- |
| 留空不填（`nil`） | 还没声明 | 用设置里的默认清单补齐 |
| 填了内容 | 真实可调用 | 该模态可用，且只从这里挑模型 |
| 显式清空成 `[]` | **明示不支持该模态** | 该账号被排除出对应池 |

最后一条是多账号分工的落点。把「只买了文本额度的 key」的 `image`/`video`
清空，生图请求就绝不会打到它上面去换回一个 403，也不会因为累计错误被熔断。

### 账号级 RPM 覆盖

`rpm_overrides` 优先于档位表。实测 Agnes 中国站 22 RPM（间隔 2.73s）可通过，
而 30 RPM（间隔 2.0s）第 2 个请求即被限 —— 官方文档的 20 RPM 并不是精确边界。
某个账号实际额度与文档不符时，就在这里覆盖，不必改代码。

### 批量操作

- 「批量导入」：一次粘贴多行 `名称,APIKey[,类型[,上游地址]]`
- 「批量更新」：按分组批量改账号类型 / 启用状态 / 模型清单
- 「一键探测」：并发探测所有账号，并做 **drift 检测**（账号声明的清单与上游
  真实返回不一致时标出来），避免「声明了但上游根本没有这个模型」

---

## 5. 限流机制

### 5.1 FIFO 严格节拍，而不是令牌桶 / 固定窗口

实测依据：22 RPM（间隔 2.73s）7/7 通过，30 RPM（间隔 2.0s）第 2 个即被限。
说明上游约束是「**相邻两次请求的间隔**」，而不是「60 秒窗口内的计数」。

因此：

- 令牌桶**不合格** —— 它允许突发，而突发恰好最容易命中「短时间内重复请求」判定；
- 固定窗口**不合格** —— 窗口边界会双倍穿透（第 59 秒与第 61 秒各打满一轮）。

网关采用 FIFO 严格节拍：相邻两次放行间隔 = `窗口 / 有效 RPM`，并发请求被
串行摊到节拍上。**准入判定在领号之前完成**，等不起的请求直接拒绝且不占用槽位
（若先领号再报超时，会出现「什么都没发出去、额度却没了」）。

### 5.2 二维自适应校准（账号 × 池）

上游真的返回 429，说明我们高估了边界，于是下调**该账号该池**的因子
（默认 ×0.8，下限 0.5），成功累计到阈值后再逐步回升（默认 +0.05 / 20 次成功）。

两个关键点：

1. **只下调出问题的那一个池**。文本池与视频池互不牵连 —— 视频池只有 1 RPM、
   最容易 429，若惩罚被写到账号级系数上，一次视频限流会把文本池一起砍掉 20%，
   表现为「配了多账号，文本却一起变慢」。
2. **按成功次数回升，而不是按墙钟**。低流量账号的墙钟回升永远等不到，
   表现为「校准砍下去就再也回不来」。

因子批量落盘（30s 一次），429 时也会立即写一次，保证进程重启后校准不丢。

### 5.3 AIMD 上限探测（可选）

5.2 的自适应校准是**只降不升破**：回升被 `math.Min(1, …)` 封顶在标称 RPM，
无法超过账号声明的标称值。可现实中不少账号（尤其免费档）标称值偏保守 ——
实测密集连打 20 次都不触发 429，说明真实上限远高于标称。为此提供可选的
**AIMD 加性增加 / 乘性减少**主动上探：

- 开启后，**连续成功**达到阈值就把该账号该池的因子 **加性增加**一个步长，
  逐步突破 1.0（即突破标称 RPM）向上探；
- 一旦探测到 429，则**乘性减少**一个更狠的系数快速退回超限区，再靠 5.2 的
  机制缓慢回升。

**默认关闭**，需显式开启。相关配置（控制台「节流与排队」卡片）：

| 配置 | 默认值 | 含义 |
| --- | --- | --- |
| `rpm_probe_enabled` | `false` | 是否启用 AIMD 上限探测 |
| `rpm_probe_max_factor` | `3.0` | 池因子上限（最高标称的 3 倍），范围 1.0~10.0 |
| `rpm_probe_step` | `0.1` | 每次上探的加性步长 |
| `rpm_probe_successes` | `30` | 触发一次上探所需的连续成功数 |
| `rpm_probe_penalty` | `0.7` | 探测到 429 时的乘性回落系数（比常规 0.8 更狠） |

**适用场景**：账号标称 RPM 明显偏保守、想压榨出更高吞吐，且能接受偶发 429。

**风险**：上探过程可能短暂撞到 429。但 429 属「受理前拒绝、重试安全」，
网关会在内部换号 + 退避重试（见 5.6），**不透传给客户端**、不中断在途任务；
若确需极致稳定，保持默认关闭即可。

### 5.4 软粘性 + 溢出

同一任务的多轮对话应落在同一个账号上（上下文一致），但绑定不等于钉死：

- 绑定账号**健康且不拥堵**（预计等待 ≤ 3s）→ 继续用它；
- 绑定账号拥堵或冷却 → 自动改派到预计等待最短的账号，**并把绑定就地更新**。

若命中绑定就无条件返回，客户端又默认不发会话头，就会出现「配了 5 个账号
实际只有 1 个在工作」。

### 5.5 并发信号量按模态分离

文本 / 生图 / 生视频各一把信号量（默认 8 / 4 / 2）。视频是异步任务、要反复
轮询，若和文本共用一把信号量，就会出现「一提交视频，聊天就卡住」。

### 5.6 熔断与自动复活

- `401 / 403 / 402`（凭证失效、额度耗尽）**不可重试**：立即熔断停用该账号，
  默认 30 分钟后自动复活并**低速试探**（保留已下调的校准系数，避免复活瞬间再撞一次）。
- `429`：只换账号重试，**绝不透传给客户端**。
- 生图与视频的**提交**是非幂等的：遇 5xx 不重试，避免重复扣费；
  查任务 / 轮询这类幂等请求才重试。
- 全员冷却时**不退化为报错**，而是等最早解冻的那个 —— 无人值守场景下
  「等一下」远好于「任务断掉」。

---

## 6. agnes-auto：一个模型名走全模态

上游并不存在「一个模型名走全模态」：把 `agnes-auto` 直接发给
`/v1/images/generations`，上游会回「模型 agnes-auto 是 chat 模型，
请使用 /v1/chat/completions」。所以这件事必须由网关做：判定模态 → 换成真实模型 →
必要时改写端点与请求体 → 再把响应翻译回 chat 形态。

判定信号，可信度从高到低：

| # | 信号 | 说明 |
| --- | --- | --- |
| 1 | 端点 | 打到 `/v1/images/generations`、`/v1/videos`。**端点即意图**，可压过一切 |
| 2 | 模型名 | 客户端给了具体模型名，按模型名归类，绝不覆盖 |
| 3 | 请求参数 | `size`/`aspect_ratio`（图）或 `num_frames`/`duration`（视频） |
| 4 | 内容语义 | 从用户那句话里读祈使式生成意图（唯一有误判风险的一条） |
| 5 | 默认回落 | 保守回落 `text` |

第 4 条只在前三条都不明确时启用，并且：

- 用「动词 + 名词」结构匹配，不用单词匹配；
- 元讨论 / 疑问 / 代码块 / 教学措辞一律扣分（「如何画一只猫」不会生图）；
- agent 类请求（含 `tools` / `tool_calls` / `response_format`）**直接禁用**内容判定；
- 必须越过阈值（默认 0.6）才切换；
- **产物归属判定**：中文件里产物几乎总在句末，谁的模态名词更靠后谁就是产物。
  「生成一段视频里的关键帧**图片**」→ 图片；「把这张**照片**做成视频」→ 视频。

误判代价不对称：把提问当生图，用户会收到一张莫名其妙的图。所以阈值偏高，
并且每次判定的 `source / score / reason` 都会写进响应头、响应体与日志，
事后可追查。想先验证判定结果而不消耗配额，用 `/v1/intent/preview` 干跑。

---

## 7. 编译

```bash
# Windows
go build -trimpath -ldflags "-s -w" -o agnes-hub-go.exe .

# 飞牛 NAS（x86_64）
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o agnes-hub-go-linux-amd64 .

# 飞牛 NAS（arm64，如 N100 之外的 ARM 机型）
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o agnes-hub-go-linux-arm64 .
```

`go.mod` 刻意声明 `go 1.22` 而不是本机工具链版本：本项目零依赖、未使用
1.23+ 语言特性，而 1.22 是「`ServeMux` 支持 `/v1/videos/{id}` 路径参数」的
最低版本。声明得过新会让飞牛 / CI 上更常见的 1.22~1.24 工具链直接拒绝构建。

### 命令行标志

| 标志 | 环境变量 | 默认 | 说明 |
| --- | --- | --- | --- |
| `-host` | `AGNES_HUB_HOST` | `127.0.0.1` | `0.0.0.0` 表示允许局域网访问 |
| `-port` | `AGNES_HUB_PORT` | `4142` | 监听端口 |
| `-data` | `AGNES_HUB_DATA` | 可执行文件旁的 `data` | 数据目录 |
| `-version` | — | — | 打印版本后退出 |

---

### 7.1 自更新

程序内置自更新，会定时向本仓库的 GitHub Releases 查询新版本，
控制台「系统」Tab 也能手动检查并一键更新。

```text
GET  /api/update/status   # 当前版本 + 最近一次检查结果（不联网）
GET  /api/update/check    # 立刻查一次 GitHub Releases
POST /api/update/apply    # 下载并替换二进制（需管理员会话）
```

更新流程：**查版本 → 下载匹配本平台/架构的资产 → 尺寸与魔数校验 → 替换 → 重启**。

### 为什么必须是公开仓库

自更新是**匿名**调用 `api.github.com/repos/<repo>/releases/latest` 的，不带任何 token
（分发出去的二进制里塞 token 等于把仓库读取权限一起发出去）。仓库为 private 时该端点
返回 404，自更新会静默失效 —— 所以本仓库保持 public。

### 替换正在运行的二进制

这是整个功能里唯一有平台差异的地方：

| 平台 | 做法 | 生效时机 |
| --- | --- | --- |
| Linux / macOS | 就地 `rename`。内核持有旧 inode，运行中的进程不受影响 | 下次启动 |
| Windows | 运行中的 exe 被内核锁定，**无法就地替换**。派生一个「助手」进程：等旧进程退出 → 换文件 → 用新控制台窗口把新版本拉起来 | 自动，无需人工干预 |

Windows 的助手不是批处理，而是**用同一个 exe 加内部参数重新拉起自己**
（`--baipiao-hub-swap-helper`）。这么做有两个原因：

1. 批处理在当前进程还活着的时候就执行，`del` / `move` 必然失败 —— 更新会**看起来成功但什么也没做**；
2. 批处理是父进程的子进程，父进程一退就被一起带走，没人再执行替换；
3. 顺带绕开中文路径下 `.bat` 必须存成 GBK、否则被 cmd 按字节切错位的经典坑 ——
   助手参数走 argv，不存在代码页解析问题。

原始启动参数（`-host` / `-port` / `-data`）会一并透传给重启后的新进程，
否则更新完新版本会以默认端口起来，看起来就像「更新之后服务不见了」。

> 以 Windows 服务方式运行时，重启由服务管理器负责，应设 `NoRelaunch: true`
> 避免多起一个进程和 SCM 抢端口。

### 校验

- **尺寸**：小于 32 KB 或大于 50 MB 一律拒绝（挡住被截断的下载和错误页）；
- **魔数**：按目标平台校验文件头（Windows `MZ`、Linux `ELF`、macOS `Mach-O`）——
  SHA256 只在调用方事先知道期望值时才起作用，魔数校验才是挡住
  「把一页 HTML 当成新版本换上、服务再也起不来」的那道闸；
- **SHA256**：调用方通过 `SHA256Expected` 提供期望值时启用。

---

## 8. 运行期数据

全部在 `-data` 指定的目录里，都是 JSON，可随时备份 / 拷贝 / 手工编辑：

| 文件 | 内容 |
| --- | --- |
| `settings.json` | 全局设置（安全系数、节拍窗口、校准参数、排队上限……） |
| `accounts.json` | 账号池（**含上游 API Key，注意保密**） |
| `downstream_keys.json` | 签发给客户端的密钥与用量 |
| `bindings.json` | 粘性绑定（会话 → 账号） |
| `video_jobs.json` | 下游 job_id ↔ 上游 video_id ↔ 承载账号的映射 |
| `image_jobs.json` | 生图任务记录 |
| `chat_logs.json` | 控制台聊天页历史 |
| `usage.jsonl` | 用量日志（JSONL，控制台「日志」Tab 展示） |

写入一律走「临时文件 + rename」原子写，断电不会写坏配置；配置文件损坏时
会被备份成 `*.broken` 并按默认值继续启动，**不会让服务起不来**。

---

## 9. 验证

```bash
go test ./... -count=1
```

- `internal/pacer`：节拍间隔、并发串行化、拒绝不占槽位、调参夹紧积压
- `internal/hub`：按模态分工、模型清单边界、软粘性溢出、**二维校准的池间隔离**、
  熔断自动复活、并发信号量分离、排队超时
- `internal/config`：`nil` 与空数组语义（含 JSON 往返）、坏配置容错、原子写、
  密钥配额、跨天滚动、绑定 TTL 清理
- `internal/intent`：意图判定回归矩阵（正例 + 反例）、端点/模型/参数信号优先级、
  agent 守卫、请求体改写
- `internal/relay`：软失败换号重发、流式自动恢复、MAX_TOKENS 截断续写
- `internal/responses`：Responses ↔ Chat 请求/响应/SSE 转换、Codex `additional_tools` 提升
- `internal/updater`：版本比较、平台资产选择、魔数校验（Windows `MZ` / Linux `ELF` / macOS `Mach-O`）、
  助手模式（`--baipiao-hub-swap-helper`）、等锁释放后的替换与重启
- `internal/web`：起 mock 上游做端到端（**验证 429 永不透传**、三模态路由、
  多账号分工、中文账号名）、Responses 三模式（auto 降级 / bridge / passthrough）

另外几个脚本（都不消耗任何上游配额）：

```bash
python tools/make_bat.py      # 由 tools/bat_src.utf8 生成 GBK + CRLF 的 bat
python tools/check_bat.py     # 实测 bat 的编码与分支，断言不出现 "not recognized"
python tools/smoke_test.py    # 启动真实进程，走完整 HTTP 链路，不碰上游
python tools/multi_account_probe.py   # 多账号吞吐对照实验（本地 mock 上游）
python tools/build_fpk.py             # 打包 dist/baipiao-hub-<ver>.fpk
python tools/install_fpk_nas.py       # 上传并安装到飞牛
```

`smoke_test.py` 覆盖的是「只有真正跑起来才会暴露」的那一层：进程启动、
控制台登录与 Cookie 会话、未授权访问被拒、签发下游密钥、账号池按模态分工的
落盘与回读、`agnes-auto` 干跑判定、无可用账号时返回 503 而不是硬闯上游，
以及退出后端口是否真的释放。

`multi_account_probe.py` 用一个**本地 mock 上游**复刻「同一 Key 相邻请求间隔
小于阈值即 429」的限流语义，先跑对照组确认 mock 真的会限流，再对比 1 / 2 / 3
个账号在串行与并发两种形态下的总耗时。结论见第 10 节。

---

## 10. 多账号吞吐边界（实测）

**一句话：多账号买到的是吞吐，不是延迟。单个任务不可能因为加账号而变快。**

上游是自回归生成，第 N 个 token 依赖第 N-1 个；`relay.Do()` 每次 attempt 只
`Pick()` 一个账号、只发一次上游 HTTP。所以「把一次生成拆成两半让两个账号分别
算完再拼起来」在物理上不成立 —— 单请求不可分割。

真正的判据只有一条：**请求到达间隔 vs 节拍间隔**。

| 情形 | 到达间隔 | 账号是否瓶颈 | 加账号收益 |
| --- | --- | --- | --- |
| 真实单任务（等上一次返回才发下一次） | 数秒 ~ 数十秒 | 否 | **1.00x** |
| 批量并发（攒一批一起打出去） | ≈ 0 | 是 | 接近线性 |

实测（mock 上游同 Key 最小间隔 2.8s，每批 6 个请求，60 次请求全部 200、
上游 429 = 0）：

| 实验 | 形态 | 单请求耗时 | 账号数 | 总耗时 | 加速比 |
| --- | --- | --- | --- | --- | --- |
| C1 / C2 | 串行 | 4.0s | 1 → 2 | 24.08s → **24.06s** | **1.00x** |
| D1 / D2 | 并发 | 4.0s | 1 → 2 | 20.68s → **10.68s** | **1.94x** |
| A1 / A2 | 串行 | 0.3s | 1 → 2 | 16.98s → **7.33s** | 2.32x |
| B1 / B2 / B3 | 并发 | 0.3s | 1 → 2 → 3 | 16.98s → 6.98s → **3.65s** | 2.43x / 4.65x |

读法：

- **C 组是真实场景的写照**：单请求就要 4s，客户端只能等它返回再发下一个，
  到达间隔（4s+）已经大于节拍间隔（2.8s），账号永远不排队 → 2 个账号和
  1 个账号耗时**一模一样**（24.08 vs 24.06）。这就是「单任务效率翻倍」不成立的
  干净证据。
- **D 组是并发的写照**：6 个请求一次性打出去，1 个账号时它们被迫按节拍排队
  （5×2.8s 的等待），2 个账号时队列被拆成两半并行 → 1.94x。
- **A 组是「串行也能提速」的反直觉案例**：单请求只要 0.3s，到达间隔比节拍还
  短，账号就成了瓶颈；此时软粘性溢出（预计等待 > `spillPenalty` 就换账号）会
  把请求分流到第二个账号 → 2.32x。**收益来自溢出机制，不是来自轮询本身。**
- 账号越多越接近线性（B 组 3 账号 4.65x），但前提始终是「请求攒得起来」。

公式（N 个账号、M 个请求、节拍间隔 T、单请求耗时 E）：

```
耗时(N) ≈ (ceil(M / N) - 1) × T + E
```

**落地建议**：想让多账号真正发挥作用，要么在客户端侧把批量请求并发打出去
（同一会话内先发 N 个再等结果），要么让多个下游任务同时在线（不同客户端 /
不同 session 头，避免全部落到同一个粘性键上）。若你的用法就是「单任务串行
一条条来」，加账号不会变快，该优化的是单请求耗时本身。

---

## 11. 部署到飞牛 fnOS

```bash
python tools/build_fpk.py                       # 产出 dist/baipiao-hub-<版本>.fpk
scp dist/baipiao-hub-<版本>.fpk <user>@<nas-host>:/tmp/
ssh <user>@<nas-host>
sudo appcenter-cli install-fpk /tmp/baipiao-hub-<版本>.fpk
```

`.fpk` 是两层 tar.gz：

- **外层**：`manifest`（`**key=value` 纯文本，不能写成 JSON，否则安装报 `code 10111`）
  + `ICON.PNG` / `ICON_256.PNG` + `cmd/`（生命周期脚本，含 `main`/`install_init`/`upgrade_init`…）
  + `config/`（`privilege` 与 `resource` 必须存在，否则应用中心拒绝）+ `wizard/install`（空数组即可）
  + `app.tgz`。
- **内层 `app.tgz`**：**只放 `app/` 下的双架构二进制**，不要塞 `cmd/config/wizard`
  （否则应用中心找不到 `cmd/main` 直接安装失败）。

完整性校验不是独立 `manifest.checksum` 文件，而是 `manifest` 内的 `checksum=<app.tgz 的 MD5>` 字段，
应用中心据此校验 `app.tgz` 未被篡改。`cmd/main` 必须支持 `start`/`stop`/`status` 子命令
（fnOS 应用中心以 `cmd/main start` 拉起、`cmd/main status` 探活，期望运行中返回 0、未运行返回 3）。
`tools/build_fpk.py` 已经把这套结构固化好，只需交叉编译出 ELF 后运行它。

一键联调（上传 + 安装 + 前台跑起来看日志）：

```bash
python tools/install_fpk_nas.py --host <nas-host> --user <user>   # 口令走环境变量或 .nas_pass
```

> **沙箱注意事项**：飞牛的 SSH 会话会拦截 `nohup` / `setsid` / `&` 等后台派生，
> 所以 NAS 联调脚本走**前台模式**（窗口关掉服务就停）。要长期常驻，
> 用应用中心的启停按钮，或写 systemd / init 脚本，不要依赖 SSH 后台进程。

---

## 12. 已知边界与后续

- **官方限流表的准确性**：表里的数字来自官方文档，真实边界需逐账号实测
  （已有 `rpm_overrides` 作为兜底）。
- **`VideoWaitSec`（同步等视频出结果）**：默认 0 = 提交后立即返回。开启后会在
  网关内阻塞等待，需实测上游的实际出片时延再定值。
- **多账号提速有前提**：见第 10 节，串行单任务拿不到收益。
- **未做自启 / 服务化**：Windows 端按约定只提供 bat 按需启动，关闭窗口即停止；
  飞牛端交给应用中心托管。
- **安全模型按「本机单用户」设计**：控制台口令为单轮 SHA256、无登录失败限流、
  会话令牌由口令派生且退出登录不吊销、全站无 TLS。对外部署前务必按
  [SECURITY.md](SECURITY.md) 第 3 节逐条加固。

---

## 13. 参与贡献

欢迎 Issue 与 PR。动手前请读 [CONTRIBUTING.md](CONTRIBUTING.md)，三条硬约束：
**零第三方依赖、单文件可执行、注释写「为什么」**。

- 缺陷：[新建 Bug 报告](https://github.com/liem0352/agnes-hub-go/issues/new?template=bug_report.yml)
- 建议：[新建功能建议](https://github.com/liem0352/agnes-hub-go/issues/new?template=feature_request.yml)
- 安全漏洞：**不要开公开 Issue**，走 [SECURITY.md](SECURITY.md) 的私下渠道

开发自检（CI 会跑同一套）：

```bash
gofmt -l .          # 必须无输出
go vet ./...
go test ./... -count=1
```

## 14. 许可

[MIT](LICENSE)。使用本软件即表示你理解：多账号聚合会突破上游按账号计的速率限制，
是否合规取决于你与上游的服务条款，风险由使用者自行承担。

本项目与 Agnes AI 官方无关，非官方产品。

