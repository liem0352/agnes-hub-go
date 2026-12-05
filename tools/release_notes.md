## Agnes 号池调度台 (agnes-hub-go) v{{VERSION}}

多账号聚合中转网关，支持 agnes / AMD / NVIDIA / M365 / OpenRouter 等渠道统一调度与 RPM 限流排队。

本版做两件事：**把控制台与对话页重做成真实产品界面**，以及**把项目命名统一为 agnes-hub-go**。调度核心保持不变：429 网关内消化，截断自动续写，软失败换号重发，客户端任务不中断。

### 一、界面重构

- 控制台改为「指标带 → 请求节拍 → 运行实况 → 账号负载」的工作台结构。首屏不再堆彩色 KPI 卡，429 告警前置，请求波形用真实到达数据绘制。
- 账号池把现有账号列表移到新增表单之前，进入页面即可看到状态、冷却和校准系数，直接改账号。
- 对话页改成用户浅灰气泡、助手纯文本的消息流；模式轨、历史侧栏、生图/生视频表单与 Markdown 样式统一。
- 登录页改为居中卡片，去掉概念化的左右分栏。
- 桌面与移动端逐页截图验收，修复标签下划线、选中背景贴边、小字对比度等问题。
- 动效只保留状态反馈与一次出场，支持 `prefers-reduced-motion`。

### 二、命名统一

- 中文名定为 **Agnes 号池调度台**，技术名统一为 `agnes-hub-go`。
- fpk 包名、fpk 内二进制、Release 资产、启动脚本、运维脚本、README 与发版说明全部改为新名。
- 删除 `baipiao-hub.bat`，只保留 `agnes-hub-go.bat`；启动脚本标题改为中文名。

### 三、升级兼容

- 自更新助手主参数改为 `--agnes-hub-go-swap-helper`，旧参数 `--baipiao-hub-swap-helper` 保留一个版本，避免旧版升级到新版时断链。
- 旧 cookie、旧会话头 `x-baipiao-session`、响应里的 `baipiao_hub` 元数据键保持不动。
- 飞牛应用 `APP_ID` 仍为 `agnes-hub`，已装应用的数据目录不迁移。
- fpk 生命周期脚本同时识别新旧二进制路径，升级时清理旧版残留。

### 四、调度能力（保持不变）

- 429：网关内换号 + 重新排队 + 退避重试，预算用尽才透传。
- 截断：OpenAI / Gemini / Anthropic 的 `MAX_TOKENS` / `finish_reason=length` 自动续写并拼成完整响应。
- 软失败：HTTP 200 但内容不可用时换号重发，视频轮询等非文本结构不会被误判。
- 粘性溢出：绑定账号拥堵或冷却时自动改派，并更新绑定。
- 可观测性：`/healthz` 的 `pending`、`accepted`、`last_success_age_ms` 仍是判断网关是否在干活的第一指标。

### 五、验证

- 启动脚本：`tools/make_bat.py` / `tools/check_bat.py` 通过，GBK + CRLF、命令行分支与参数拼装正常。
- 打包：用占位二进制跑通 `tools/build_fpk.py`，生成的生命周期脚本 `bash -n` 全通过；fpk 内为 `app/agnes-hub-go` / `app/agnes-hub-go-arm64`。
- Python：改动的运维/发版脚本 `py_compile` 通过。
- Go：`go vet` / `go test` 由 CI 执行；本地环境未安装 Go，未在本机运行。

### 下载

- `agnes-hub-go-{{VERSION}}.fpk` — 飞牛 fnOS 安装包（应用中心安装，应用名「Agnes 号池调度台」，内部 appname 保持 `agnes-hub` 以保留已装应用数据）
- `agnes-hub-go-windows-{{VERSION}}.zip` — Windows 绿色版（含 exe + 启动脚本 + README）
- `agnes-hub-go-linux-amd64` / `agnes-hub-go-linux-arm64` — Linux 二进制（x86_64 / aarch64）
- `agnes-hub-go.exe` — Windows 裸可执行文件
