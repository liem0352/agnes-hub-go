# agnes-hub-go（Agnes 号池调度台）

<p align="center">
  <img src="./assets/readme/hero.svg" width="100%" alt="agnes-hub-go：多账号聚合中转与 RPM 限流排队网关。右侧对比令牌桶、固定窗口与 FIFO 节拍三种放行形态，FIFO 的相邻间隔恒定">
</p>

**Agnes AI 的多账号聚合中转 + RPM 限流排队网关。**
把多个独立账号聚合成线性可扩容的池，按模态（文本 / 生图 / 生视频）分工承载各自的 RPM。

[![release](https://github.com/liem0352/agnes-hub-go/actions/workflows/release.yml/badge.svg)](https://github.com/liem0352/agnes-hub-go/actions/workflows/release.yml)
[![ci](https://github.com/liem0352/agnes-hub-go/actions/workflows/ci.yml/badge.svg)](https://github.com/liem0352/agnes-hub-go/actions/workflows/ci.yml)
[![latest release](https://img.shields.io/github/v/release/liem0352/agnes-hub-go?label=release)](https://github.com/liem0352/agnes-hub-go/releases)
[![go](https://img.shields.io/github/go-mod/go-version/liem0352/agnes-hub-go)](go.mod)
[![license](https://img.shields.io/github/license/liem0352/agnes-hub-go)](LICENSE)
[![deps](https://img.shields.io/badge/deps-zero-brightgreen)](go.mod)

**[下载](https://github.com/liem0352/agnes-hub-go/releases)** ·
**[快速开始](#快速开始)** ·
**[限流机制](#限流机制核心)** ·
**[部署到飞牛](#部署到飞牛-fnos)** ·
**[安全加固](SECURITY.md)** ·
**[更新日志](CHANGELOG.md)**

- **零依赖** —— 纯 Go 标准库，无第三方包，规避代理被墙与供应链风险
- **单文件** —— 一个可执行程序，无运行时依赖，交叉编译即可上飞牛 NAS
- **多账号** —— 按模态（文本 / 生图 / 生视频）分工，聚合成线性可扩容的池
- **一个模型名** —— 客户端只填 `agnes-auto`，判定模态、选号、换号、续写全在网关内完成
- **可运维** —— 全 JSON 运行期数据、内嵌控制台、Prometheus 指标、内置自更新

> [!WARNING]
> 本程序默认假设**只在本机回环地址运行**，不提供 TLS。改成对外监听前，
> 请先完成 [SECURITY.md](SECURITY.md) 第 3 节的加固清单。

---

## 它解决什么

上游按账号限速，且限速**按模型类型分桶**。单 key 转发脚本撞上限速只能把 429 甩回客户端，
无人值守的任务就此中断。

| 维度 | 单 key 转发 | 本网关 |
| --- | --- | --- |
| 撞到限速 | 429 透传给客户端，任务断线 | 网关内排队 + 换号，客户端无感 |
| 多个账号 | 需要自己写轮询，且常退化成只用 1 个 | 按模态分池、按负载选号、粘性溢出 |
| 模型选择 | 客户端必须知道真实模型名 | 一个 `agnes-auto` 走全模态 |
| 被截断 | `finish_reason=length` 直接返回半截 | 自动续写，拼成一条完整响应 |
| 可观测性 | 只有客户端报错 | 控制台实时图表、队列深度、429 速率、Prometheus |

```mermaid
flowchart LR
  C["客户端<br/>Model: agnes-auto"] --> W["web 接入<br/>鉴权 · 意图判定"]
  W --> H["hub 调度<br/>选号 · 排队 · 熔断"]
  H --> R["relay 转发<br/>换号 · 重试 · 续写"]
  R --> U["上游账号池<br/>文本 / 生图 / 视频"]
  R -.->|"429 / 402 / 截断：换号重排队"| H
```

---

## 快速开始

### Windows（推荐）

双击 `agnes-hub-go.bat`。脚本会依次：检查端口占用 → 没有 `agnes-hub-go.exe` 就用本机 Go 编译 → 前台启动。
**关闭窗口即停止服务**，不注册服务、不设开机自启。

1. 打开控制台 <http://127.0.0.1:4142/console>，用初始口令登录后**立即修改密码**
2. 「账号池」添加你的 Agnes 账号（字段见下）
3. 「密钥」Tab 签发一把 `sk-agnes-xxxx`
4. 客户端 Base URL 填 `http://127.0.0.1:4142/v1`，Model 填 `agnes-auto`

| 字段 | 说明 |
| --- | --- |
| 账号名称 | 自定义，支持中文（网关自动做 latin-1 头转义） |
| API Key | 上游 Agnes 的 key |
| 账号类型 | `free` / `enterprise` / `tokenplan` / `amd` / `openrouter`，决定各池基线 RPM |
| 上游地址 | 国际站 `https://apihub.agnes-ai.com/v1`，中国站 `https://apihub.agnes-ai.cn/v1` |
| 模型清单 | **按模态分组**声明该 key 真实可调用的模型，见[多账号调配](#多账号调配按模态分工) |

> [!NOTE]
> 上游地址是 `apihub.` 前缀，不是 `api.`。用文档站的 key 打 `api.agnes-ai.cn` 会 401。
> 默认端口 `4142` 与早期 Python 版一致，便于直接切换；被占用时 bat 会打印占用进程并给出处理办法。

<details>
<summary><b>可选：系统托盘宿主</b></summary>

Windows 绿色版额外带一个 `agnes-hub-tray.exe`（C# / .NET 8 WinForms，源码在 `tray/`）。
双击后常驻通知区域，右键可「打开控制台 / 重启服务 / 停止服务 / 退出」，启动时若 hub 未运行会自动拉起。

- 图标用同目录的 `agnes-hub-tray.ico`，配置用 `tray-config.json`（均为相对路径，整个目录可搬家）
- 依赖系统已装 **.NET 8 Desktop Runtime**（不是自包含单文件）
- 重新构建：`python tools/build_tray.py --out <发布目录>`（需 .NET 8 SDK）

</details>

### 从源码编译

```bash
# Windows
go build -trimpath -ldflags "-s -w" -o agnes-hub-go.exe .

# 飞牛 NAS / Linux x86_64
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o agnes-hub-go-linux-amd64 .

# Linux arm64
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o agnes-hub-go-linux-arm64 .
```

`go.mod` 刻意声明 `go 1.22`：本项目零依赖、未使用 1.23+ 语言特性，而 1.22 是
`ServeMux` 支持 `/v1/videos/{id}` 路径参数的最低版本。声明得过新会让飞牛 / CI 上
更常见的 1.22~1.24 工具链直接拒绝构建。

| 标志 | 环境变量 | 默认 | 说明 |
| --- | --- | --- | --- |
| `-host` | `AGNES_HUB_HOST` | `127.0.0.1` | `0.0.0.0` 表示允许局域网访问 |
| `-port` | `AGNES_HUB_PORT` | `4142` | 监听端口 |
| `-data` | `AGNES_HUB_DATA` | 可执行文件旁的 `data` | 数据目录 |
| `-version` | — | — | 打印版本后退出 |

---

## 客户端接入

任何 OpenAI 兼容客户端都能直接用：

```text
Base URL   http://127.0.0.1:4142/v1
API Key    控制台「密钥」Tab 签发的 sk-agnes-xxxx
Model      agnes-auto
```

- 局域网内其它机器要用，把 `HOST` 改成 `0.0.0.0`（或 `set AGNES_HUB_HOST=0.0.0.0`）。**此时务必先改掉初始密码**。
- 也可以直接指定具体模型名（如 `agnes-image-2.5-flash`）绕过自动判定，网关尊重显式模型，绝不用内容判定覆盖它。

<details>
<summary><b>接口一览</b></summary>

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

</details>

### `/v1/responses` 路由模式

由控制台「路由与重试」区域的 `responses_mode` 与 `responses_probe_ttl_min` 控制，保存即生效。

| 模式 | 行为 | 适用场景 |
| --- | --- | --- |
| `auto`（默认） | 先探测上游 `/responses`，可用则透传，不可用则走 Responses→Chat→Responses 转换 | 绝大多数场景 |
| `passthrough` | 强制透传，跳过探测与转换 | 确定上游支持，需要完整原生语义（reasoning / function_call / 增量事件）；不支持时请求直接失败，不降级 |
| `bridge` | 强制协议转换，永不使用上游 `/responses` | 上游实现有缺陷，或需要统一复用网关的账号池、重试、限流、审查；代价是丢失部分高级事件字段 |

`auto` 模式用一次轻量请求探测，结果按 `responses_probe_ttl_min` 缓存（默认 60 分钟）。
填 `0` 表示每次都探测（不推荐，显著增加上游负担），负数回落默认值。
`passthrough` / `bridge` 不发起探测，该配置对二者无效。

```toml
# ~/.codex/config.toml
model_provider = "agnes-hub"

[model_providers.agnes-hub]
name = "agnes-hub"
base_url = "http://127.0.0.1:4142/v1"
env_key = "AGNES_HUB_API_KEY"   # 控制台签发的 sk-agnes-xxxx
wire_api = "responses"          # 走 /v1/responses，由上表的路由模式决定透传还是转换
```

---

## 限流机制（核心）

这是整个项目的立足点，也是唯一一处「写错了会静默变慢」的地方。

### 为什么不是令牌桶，也不是固定窗口

实测依据：22 RPM（间隔 2.73s）7/7 通过，30 RPM（间隔 2.0s）第 2 个即被限。
说明上游约束的是**相邻两次请求的间隔**，不是「60 秒窗口内的计数」。

| 方案 | 放行形态 | 结果 |
| --- | --- | --- |
| 令牌桶 | `███░░░░░░███░░░░` | 允许突发，而突发恰好命中「短时间内重复请求」判定 |
| 固定窗口 | `█████░░░░░█████` | 窗口边界双倍穿透（59s 与 61s 各打满一轮） |
| **FIFO 严格节拍** | `█░█░█░█░█░█░█░` | 相邻间隔恒定 = `窗口 / 有效 RPM`，并发被串行摊到节拍上 |

**准入判定在领号之前完成**：等不起的请求直接拒绝且不占用槽位。
若先领号再报超时，会出现「什么都没发出去、额度却没了」。

### 二维自适应校准（账号 × 池）

上游真的返回 429，说明我们高估了边界，于是下调**该账号该池**的因子（默认 ×0.8，下限 0.5），
成功累计到阈值后再逐步回升（默认 +0.05 / 20 次成功）。两个关键点：

1. **只下调出问题的那一个池。** 文本池与视频池互不牵连 —— 视频池只有 1 RPM、最容易 429，
   若惩罚被写到账号级系数上，一次视频限流会把文本池一起砍掉 20%，表现为「配了多账号，文本却一起变慢」。
2. **按成功次数回升，而不是按墙钟。** 低流量账号的墙钟回升永远等不到，
   表现为「校准砍下去就再也回不来」。

因子批量落盘（30s 一次），429 时立即写一次，保证重启后校准不丢。

### AIMD 上限探测（可选，默认关闭）

上面的校准只降不升破：回升被 `math.Min(1, …)` 封顶在标称 RPM。但不少账号（尤其免费档）
标称值偏保守 —— 实测密集连打 20 次都不触发 429。为此提供主动上探：

- **连续成功**达到阈值 → 因子**加性增加**一个步长，逐步突破 1.0（即突破标称 RPM）
- 探测到 **429** → **乘性减少**一个更狠的系数，快速退回超限区，再靠上一节缓慢回升

| 配置 | 默认 | 含义 |
| --- | --- | --- |
| `rpm_probe_enabled` | `false` | 是否启用 |
| `rpm_probe_max_factor` | `3.0` | 池因子上限（最高标称的 3 倍），范围 1.0~10.0 |
| `rpm_probe_step` | `0.1` | 每次上探的加性步长 |
| `rpm_probe_successes` | `30` | 触发一次上探所需的连续成功数 |
| `rpm_probe_penalty` | `0.7` | 命中 429 时的乘性回落系数（比常规 0.8 更狠） |

**风险**：上探过程可能短暂撞到 429。但 429 属「受理前拒绝、重试安全」，
网关会换号 + 退避重试，**不透传给客户端**。要求极致稳定就保持关闭。

### 软粘性 + 溢出

同一任务的多轮对话应落在同一个账号上（上下文一致），但绑定不等于钉死：

- 绑定账号**健康且不拥堵**（预计等待 ≤ 3s）→ 继续用它
- 绑定账号拥堵或冷却 → 改派到预计等待最短的账号，**并把绑定就地更新**

若命中绑定就无条件返回，客户端又默认不发会话头，就会出现「配了 5 个账号，实际只有 1 个在工作」。

### 并发信号量与熔断

文本 / 生图 / 生视频各一把信号量（默认 8 / 4 / 2）。视频是异步任务、要反复轮询，
若和文本共用一把，就会出现「一提交视频，聊天就卡住」。

| 上游返回 | 处理 |
| --- | --- |
| `401` / `403` / `402` | **不可重试**：立即熔断停用该账号，默认 30 分钟后低速试探复活（保留已下调的校准系数） |
| `429` | 只换账号重试，**绝不透传给客户端** |
| 生图 / 视频**提交** 5xx | 非幂等，不重试，避免重复扣费 |
| 查任务 / 轮询 5xx | 幂等，重试 |
| 全员冷却 | 不退化为报错，等最早解冻的那个 —— 无人值守下「等一下」远好于「任务断掉」 |

---

## 多账号调配：按模态分工

这是相比「单 key 转发脚本」的核心增量。上游一个 key 往往只买了某一种模态的额度，
而**限流按模型类型分桶**（官方限流表更新 2026-06-28）：

| 池分类 | free | enterprise | tokenplan | amd | openrouter |
| --- | --- | --- | --- | --- | --- |
| `text` | 10 | 40 | 1000 | 20 | 20 |
| `image_1k` / `image_2k` | 20 / 10 | 40 / 20 | 100 / 80 | 1 / 1 | 1 / 1 |
| `image_3k` / `image_4k` | 1 / 1 | 1 / 1 | 1 / 1 | 1 / 1 | 1 / 1 |
| `video` | 1 | 2 | 5 | 1 | 1 |

### 模型清单的语义

每个账号按模态填三份清单，**空数组与不填是不一样的**：

| 取值 | 含义 | 调度行为 |
| --- | --- | --- |
| 留空不填（`nil`） | 还没声明 | 用设置里的默认清单补齐 |
| 填了内容 | 真实可调用 | 该模态可用，且只从这里挑模型 |
| 显式清空成 `[]` | **明示不支持该模态** | 该账号被排除出对应池 |

最后一条是多账号分工的落点。把「只买了文本额度的 key」的 `image` / `video` 清空，
生图请求就绝不会打到它上面换回一个 403，也不会因为累计错误被熔断。

### 账号级 RPM 覆盖与批量操作

`rpm_overrides` 优先于档位表。实测中国站 22 RPM（间隔 2.73s）可通过，30 RPM 第 2 个请求即被限 ——
官方文档的 20 RPM 并不是精确边界。某个账号实际额度与文档不符时在这里覆盖，不必改代码。

- **批量导入**：一次粘贴多行 `名称,APIKey[,类型[,上游地址]]`
- **批量更新**：按分组批量改账号类型 / 启用状态 / 模型清单
- **一键探测**：并发探测所有账号，并做 **drift 检测**（声明的清单与上游真实返回不一致时标出来）

---

## 多账号吞吐边界（实测）

**一句话：多账号买到的是吞吐，不是延迟。单个任务不可能因为加账号而变快。**

上游是自回归生成，第 N 个 token 依赖第 N-1 个；`relay.Do()` 每次 attempt 只 `Pick()` 一个账号、
只发一次上游 HTTP。「把一次生成拆成两半让两个账号分别算完再拼起来」在物理上不成立。

真正的判据只有一条：**请求到达间隔 vs 节拍间隔**。

| 实验 | 形态 | 单请求耗时 | 账号数 | 总耗时 | 加速比 |
| --- | --- | --- | --- | --- | --- |
| C1 / C2 | 串行 | 4.0s | 1 → 2 | 24.08s → **24.06s** | **1.00x** |
| D1 / D2 | 并发 | 4.0s | 1 → 2 | 20.68s → **10.68s** | **1.94x** |
| A1 / A2 | 串行 | 0.3s | 1 → 2 | 16.98s → **7.33s** | 2.32x |
| B1 / B2 / B3 | 并发 | 0.3s | 1 → 2 → 3 | 16.98s → 6.98s → **3.65s** | 2.43x / 4.65x |

（mock 上游同 Key 最小间隔 2.8s，每批 6 个请求，60 次请求全部 200、上游 429 = 0）

- **C 组是真实场景**：单请求 4s，客户端只能等它返回再发下一个，到达间隔已大于节拍间隔，
  账号永远不排队 → 2 个账号和 1 个账号耗时一模一样。这就是「单任务效率翻倍」不成立的干净证据。
- **D 组是并发场景**：6 个请求一次打出去，1 个账号时被迫按节拍排队（5×2.8s），2 个账号时队列拆半 → 1.94x。
- **A 组反直觉**：单请求只要 0.3s，到达间隔比节拍还短，账号成了瓶颈；此时软粘性溢出把请求
  分流到第二个账号 → 2.32x。**收益来自溢出机制，不是来自轮询本身。**
- 账号越多越接近线性（B 组 3 账号 4.65x），但前提始终是「请求攒得起来」。

```text
耗时(N) ≈ (ceil(M / N) - 1) × T + E      # N 账号、M 请求、节拍间隔 T、单请求耗时 E
```

**落地建议**：想让多账号真正发挥作用，要么在客户端把批量请求并发打出去（同一会话内先发 N 个再等结果），
要么让多个下游任务同时在线（不同客户端 / 不同 session 头）。若用法就是「单任务串行一条条来」，
加账号不会变快，该优化的是单请求耗时本身。

---

## agnes-auto：一个模型名走全模态

上游并不存在「一个模型名走全模态」：把 `agnes-auto` 发给 `/v1/images/generations`，
上游会回「模型 agnes-auto 是 chat 模型，请使用 `/v1/chat/completions`」。
所以这件事必须由网关做：判定模态 → 换成真实模型 → 必要时改写端点与请求体 → 把响应翻译回 chat 形态。

判定信号，可信度从高到低：

| # | 信号 | 说明 |
| --- | --- | --- |
| 1 | 端点 | 打到 `/v1/images/generations`、`/v1/videos`。**端点即意图**，压过一切 |
| 2 | 模型名 | 客户端给了具体模型名，按名归类，绝不覆盖 |
| 3 | 请求参数 | `size` / `aspect_ratio`（图）或 `num_frames` / `duration`（视频） |
| 4 | 内容语义 | 从用户那句话读祈使式生成意图（唯一有误判风险的一条） |
| 5 | 默认回落 | 保守回落 `text` |

第 4 条只在前三条都不明确时启用，并且：

- 用「动词 + 名词」结构匹配，不用单词匹配
- 元讨论 / 疑问 / 代码块 / 教学措辞一律扣分（「如何画一只猫」不会生图）
- agent 类请求（含 `tools` / `tool_calls` / `response_format`）**直接禁用**内容判定
- 必须越过阈值（默认 0.6）才切换
- **产物归属判定**：中文件里产物几乎总在句末，谁的模态名词更靠后谁就是产物 ——
  「生成一段视频里的关键帧**图片**」→ 图片；「把这张**照片**做成视频」→ 视频

误判代价不对称：把提问当生图，用户会收到一张莫名其妙的图。所以阈值偏高，
且每次判定的 `source / score / reason` 都写进响应头、响应体与日志，事后可追查。
想先验证而不消耗配额，用 `/v1/intent/preview` 干跑。

---

## 部署到飞牛 fnOS

```bash
python tools/build_fpk.py                       # 产出 dist/agnes-hub-go-<版本>.fpk
scp dist/agnes-hub-go-<版本>.fpk <user>@<nas-host>:/tmp/
ssh <user>@<nas-host>
sudo appcenter-cli install-fpk /tmp/agnes-hub-go-<版本>.fpk
```

一键联调（上传 + 安装 + 前台跑起来看日志）：

```bash
python tools/install_fpk_nas.py --host <nas-host> --user <user>   # 口令走环境变量或 .nas_pass
```

<details>
<summary><b>fpk 包结构（踩过的坑都在这里）</b></summary>

`.fpk` 是两层 tar.gz：

- **外层**：`manifest`（**key=value 纯文本，不能写成 JSON**，否则安装报 `code 10111`）
  + `ICON.PNG` / `ICON_256.PNG` + `cmd/`（生命周期脚本：`main` / `install_init` / `upgrade_init`…）
  + `config/`（`privilege` 与 `resource` 必须存在，否则应用中心拒绝）
  + `wizard/install`（空数组即可）+ `app.tgz`
- **内层 `app.tgz`**：**只放 `app/` 下的双架构二进制**，不要塞 `cmd` / `config` / `wizard`
  （否则应用中心找不到 `cmd/main`，直接安装失败）

完整性校验不是独立的 `manifest.checksum` 文件，而是 `manifest` 内的
`checksum=<app.tgz 的 MD5>` 字段。`cmd/main` 必须支持 `start` / `stop` / `status`
（应用中心以 `cmd/main start` 拉起、`cmd/main status` 探活，期望运行中返回 0、未运行返回 3）。
`tools/build_fpk.py` 已把这套结构固化好，交叉编译出 ELF 后直接跑它即可。

</details>

> [!IMPORTANT]
> 飞牛的 SSH 会话会拦截 `nohup` / `setsid` / `&` 等后台派生，所以联调脚本走**前台模式**
> （窗口关掉服务就停）。要长期常驻，用应用中心的启停按钮，或写 systemd / init 脚本，
> 不要依赖 SSH 后台进程。

---

## 运行期与运维

<details>
<summary><b>数据目录：全是 JSON，可随时备份 / 手工编辑</b></summary>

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

写入一律走「临时文件 + rename」原子写，断电不会写坏配置；配置文件损坏时会被备份成
`*.broken` 并按默认值继续启动，**不会让服务起不来**。

</details>

<details>
<summary><b>自更新：流程、为什么必须 public、怎么换掉正在运行的 exe</b></summary>

程序定时向本仓库 GitHub Releases 查询新版本，控制台「系统」Tab 也能手动检查并一键更新。

```text
GET  /api/update/status   # 当前版本 + 最近一次检查结果（不联网）
GET  /api/update/check    # 立刻查一次 GitHub Releases
POST /api/update/apply    # 下载并替换二进制（需管理员会话）
```

流程：**查版本 → 下载匹配本平台/架构的资产 → 尺寸与魔数校验 → 替换 → 重启**。

**为什么必须是公开仓库**：自更新是**匿名**调用
`api.github.com/repos/<repo>/releases/latest` 的，不带任何 token
（分发出去的二进制里塞 token 等于把仓库读取权限一起发出去）。仓库为 private 时该端点返回 404，
自更新会静默失效。

**替换正在运行的二进制**是唯一有平台差异的地方：

| 平台 | 做法 | 生效时机 |
| --- | --- | --- |
| Linux / macOS | 就地 `rename`。内核持有旧 inode，运行中的进程不受影响 | 下次启动 |
| Windows | 运行中的 exe 被内核锁定，**无法就地替换**。派生「助手」进程：等旧进程退出 → 换文件 → 用新控制台窗口拉起新版本 | 自动，无需人工干预 |

Windows 的助手不是批处理，而是**用同一个 exe 加内部参数重新拉起自己**（`--agnes-hub-go-swap-helper`；旧版仍兼容 `--baipiao-hub-swap-helper`）：

1. 批处理在当前进程还活着时就执行，`del` / `move` 必然失败 —— 更新会**看起来成功但什么也没做**
2. 批处理是父进程的子进程，父进程一退就被带走，没人再执行替换
3. 顺带绕开中文路径下 `.bat` 必须存成 GBK、否则被 cmd 按字节切错位的经典坑

原始启动参数（`-host` / `-port` / `-data`）会一并透传，否则更新完新版本会以默认端口起来，
看起来就像「更新之后服务不见了」。以 Windows 服务方式运行时，重启由服务管理器负责，
应设 `NoRelaunch: true` 避免多起一个进程和 SCM 抢端口。

**校验**：尺寸（< 32 KB 或 > 50 MB 拒绝，挡住截断下载和错误页）+ 魔数（Windows `MZ`、
Linux `ELF`、macOS `Mach-O`）+ 可选 SHA256（调用方通过 `SHA256Expected` 提供期望值时启用）。
SHA256 只在事先知道期望值时才起作用，魔数才是挡住「把一页 HTML 当成新版本换上、服务再也起不来」的那道闸。

</details>

---

## 验证

```bash
gofmt -l .              # 必须无输出
go vet ./...
go test ./... -count=1
```

<details>
<summary><b>测试覆盖了什么（142 个用例 / 9 个包）</b></summary>

- `internal/pacer`：节拍间隔、并发串行化、拒绝不占槽位、调参夹紧积压
- `internal/hub`：按模态分工、模型清单边界、软粘性溢出、**二维校准的池间隔离**、
  熔断自动复活、并发信号量分离、排队超时
- `internal/config`：`nil` 与空数组语义（含 JSON 往返）、坏配置容错、原子写、
  密钥配额、跨天滚动、绑定 TTL 清理
- `internal/intent`：意图判定回归矩阵（正例 + 反例）、端点/模型/参数信号优先级、agent 守卫、请求体改写
- `internal/relay`：软失败换号重发、流式自动恢复、MAX_TOKENS 截断续写
- `internal/responses`：Responses ↔ Chat 请求/响应/SSE 转换、Codex `additional_tools` 提升
- `internal/updater`：版本比较、平台资产选择、魔数校验、助手模式、等锁释放后的替换与重启
- `internal/web`：起 mock 上游做端到端（**验证 429 永不透传**、三模态路由、多账号分工、中文账号名）、
  Responses 三模式（auto 降级 / bridge / passthrough）

另外几个脚本，**都不消耗任何上游配额**：

```bash
python tools/make_bat.py               # 由 bat_src.utf8 生成 GBK + CRLF 的 bat
python tools/check_bat.py              # 实测 bat 的编码与分支，断言不出现 "not recognized"
python tools/smoke_test.py             # 启动真实进程，走完整 HTTP 链路，不碰上游
python tools/multi_account_probe.py    # 多账号吞吐对照实验（本地 mock 上游）
python tools/build_fpk.py              # 打包 dist/agnes-hub-go-<ver>.fpk
python tools/install_fpk_nas.py        # 上传并安装到飞牛
```

`smoke_test.py` 覆盖「只有真正跑起来才会暴露」的那一层：进程启动、控制台登录与 Cookie 会话、
未授权访问被拒、签发下游密钥、账号池按模态分工的落盘与回读、`agnes-auto` 干跑判定、
无可用账号时返回 503 而不是硬闯上游、退出后端口是否真的释放。

</details>

---

## 目录结构

<details>
<summary><b>展开完整目录树</b></summary>

```text
agnes-hub-go/
├── main.go                     入口：标志解析、优雅关闭、启动横幅
├── go.mod                      模块定义（go 1.22，零第三方依赖）
├── listener_linux.go           Linux 监听（SO_REUSEPORT）
├── listener_other.go           其它平台监听（构建标签）
├── agnes-hub-go.bat            Windows 一键启动（GBK + CRLF 编码，中文 cmd 必需）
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
├── tools/                      构建 / 部署 / 测试脚本，见下表
├── assets/                     ICON.PNG（64）/ ICON_256.PNG（256）/ logo.png（512）
│   ├── source/glyph.png        glyph 源图（黑底白字，供 build_icons.py 重新生成）
│   └── readme/hero.svg         README 首屏视觉层
└── data/                       运行期数据（首次启动自动创建，勿提交）
```

`tools/` 下的脚本，全部不消耗上游配额：

| 脚本 | 作用 |
| --- | --- |
| `bat_src.utf8` / `make_bat.py` / `check_bat.py` | bat 的 UTF-8 源码 / 生成 GBK+CRLF / 实测编码与三个分支 |
| `smoke_test.py` | 零配额端到端冒烟，启动真实进程走完整 HTTP 链路 |
| `build_fpk.py` | 打包飞牛 fnOS 的 `.fpk` 安装包 |
| `install_fpk_nas.py` | SSH 上传 + 安装到飞牛（口令走环境变量） |
| `hot_deploy.py` | 二进制热更（不停机替换 NAS 上的服务） |
| `nas_op.py` / `reinstall_nas.py` | 飞牛端运维辅助（启停 / 状态 / 日志）/ 重装 |
| `build_tray.py` | 构建并部署托盘宿主到发布目录 |
| `multi_account_probe.py` | 多账号吞吐探针（本地 mock 上游） |
| `analyze_captures.py` | 请求字段抓取分析（排障用） |
| `build_icons.py` + `assets/source/glyph.png` | 从 glyph 源图生成全套图标（深青配色 + 三节点 hub 标记），纯标准库 |
| `release.py` / `publish_assets.py` | 离线发版兜底（正常发版走 CI）/ 上传 Release 资产 |
| `write_chat.py` / `.ps1` | 控制台聊天页辅助脚本 |
| `release_notes.md` | 发布说明模板（`{{VERSION}}` 由 CI 替换） |


</details>

### 修改启动脚本的正确姿势

中文 Windows 的 cmd 按 **GBK** 逐行解析 `.bat`。若文件是 UTF-8，含中文的行会被字节错位切分，
报 `'xxx' is not recognized as an internal or external command`，并破坏 `if (...)` 复合块的括号配对
—— 本该跳过的分支反而被执行。

所以**不要直接编辑 `agnes-hub-go.bat`**（编辑类工具默认写 UTF-8 + LF），改 `tools/bat_src.utf8`：

```bash
python tools/make_bat.py      # 生成 GBK + CRLF 的 bat，自带编码自检
python tools/check_bat.py     # 实测三个分支：直达 RUN / 无 go / 端口被占用
```

---

## 已知边界

- **官方限流表的准确性**：数字来自官方文档，真实边界需逐账号实测（已有 `rpm_overrides` 兜底）
- **`VideoWaitSec`（同步等视频出结果）**：默认 0 = 提交后立即返回。开启后会在网关内阻塞等待，
  需实测上游的实际出片时延再定值
- **多账号提速有前提**：见[吞吐边界](#多账号吞吐边界实测)，串行单任务拿不到收益
- **未做自启 / 服务化**：Windows 端只提供 bat 按需启动，关闭窗口即停止；飞牛端交给应用中心托管
- **安全模型按「本机单用户」设计**：控制台口令为单轮 SHA256、无登录失败限流、会话令牌由口令派生
  且退出登录不吊销、全站无 TLS。对外部署前务必按 [SECURITY.md](SECURITY.md) 第 3 节逐条加固

---

## 参与贡献

欢迎 Issue 与 PR。动手前请读 [CONTRIBUTING.md](CONTRIBUTING.md)，三条硬约束：
**零第三方依赖、单文件可执行、注释写「为什么」**。

- 缺陷 → [Bug 报告](https://github.com/liem0352/agnes-hub-go/issues/new?template=bug_report.yml)：行为不符预期、报错、卡死、限流异常
- 建议 → [功能建议](https://github.com/liem0352/agnes-hub-go/issues/new?template=feature_request.yml)：新增能力、改进现有行为
- 安全漏洞 → **不要开公开 Issue**，走 [SECURITY.md](SECURITY.md) 的私下渠道

发版走 CI：改 `main.go` 的 `var version` → 更新 `CHANGELOG.md` → 推 `v*` tag，
`.github/workflows/release.yml` 会跑测试、交叉编译、打包 fpk 与 zip、发布 Release。

---

## 许可

[MIT](LICENSE)。使用本软件即表示你理解：多账号聚合会突破上游按账号计的速率限制，
是否合规取决于你与上游的服务条款，风险由使用者自行承担。

本项目与 Agnes AI 官方无关，非官方产品。图标保留了 Agnes 的 glyph 以便老用户识别，
但改用项目自有配色（深青 + 亮青）并加了三节点汇聚的 hub 标记，与官方标识明显区分。

<div align="right"><a href="#agnes-hub-go">回到顶部</a></div>
