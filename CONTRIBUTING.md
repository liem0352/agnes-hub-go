# 贡献指南

感谢参与。这个项目的核心约束只有三条，先读完再动手，能省掉大部分来回：

1. **零第三方依赖**。只用 Go 标准库。任何 `require` 的引入都需要在 Issue 里先讨论并说明为什么标准库做不到。
2. **单文件可执行**。不引入运行时资源依赖（模板、配置、字体都必须 `embed`）。
3. **注释写「为什么」**。这个仓库里大量注释记录的是踩过的坑与实测结论，不是代码复述。改逻辑时如果推翻了某个结论，把那段注释一起改掉，不要留下过期结论。

## 1. 环境

| 项 | 要求 |
| --- | --- |
| Go | 1.22+（`go.mod` 刻意声明 1.22，不要擅自提高） |
| 平台 | Windows / Linux / macOS 均可开发；发布目标是 Windows amd64、Linux amd64、Linux arm64 |
| Python | 3.9+，仅用于 `tools/` 下的打包与运维脚本（标准库，无第三方包） |

```bash
git clone https://github.com/liem0352/agnes-hub-go.git
cd agnes-hub-go
go build -o agnes-hub-go.exe .      # Windows
go run . -port 4142                 # 直接跑，数据落在 ./data
```

控制台：<http://127.0.0.1:4142/console>。首次启动用内置默认口令登录后立即改密（见 `SECURITY.md`）。

## 2. 提交前必须通过

```bash
gofmt -l .          # 必须无输出
go vet ./...
go test ./... -count=1
```

CI（`.github/workflows/ci.yml`）会在 Ubuntu 与 Windows 上跑同一套，另外做三平台交叉编译验证。本地没跑通就别提 PR。

新增逻辑请带测试。现有测试按包分布：`pacer` / `hub` / `relay` / `responses` / `intent` / `config` / `updater` / `web`。
**`pool` 包目前没有测试**，动它的话优先补上。

## 3. 代码结构

```
main.go            进程入口：flag、监听、优雅关闭
internal/config    持久化状态（JSON 原子写、口令、密钥、任务映射）
internal/pool      模型名 → 池分类、模态 ↔ 池换算
internal/pacer     FIFO 严格节拍器（限流正确性的根）
internal/hub       调度核心：候选筛选、粘性溢出、熔断、二维校准
internal/relay     转发层：排队、重试、换账号、响应回译
internal/intent    agnes-auto 意图判定与请求/响应适配
internal/responses Responses ↔ Chat 双向协议转换（Codex 兼容）
internal/updater   自更新
internal/web       HTTP 层 + 内嵌控制台
```

改动落点判断：

- 只是「怎么排、排多久」→ `pacer`
- 「选哪个账号、什么时候熔断」→ `hub`
- 「发出去之后失败了怎么办」→ `relay`
- 「这个请求到底要什么模态」→ `intent`
- 只影响控制台展示 → `web`

## 4. 硬性约定

### 版本号单一来源

版本只在 `main.go` 的 `var version = "x.y.z"` 里定义。`tools/release.py` 与 `tools/build_fpk.py` 都从它解析，
**不要**在别处硬编码版本号。发版前 bump 这里，CI 会校验 tag 与它是否一致，不一致直接失败。

### Release 资产名不可随意改

`internal/updater.pickAsset` 按「资产名包含 `agnes-hub-go`」筛选，Linux 再按 `amd64` / `arm64` 子串区分。
资产名一改，所有已部署实例的自更新就失效。当前固定为：

```
agnes-hub-go-<version>.fpk
agnes-hub-go-linux-amd64
agnes-hub-go-linux-arm64
agnes-hub-go-windows-<version>.zip
agnes-hub-go.exe
```

### 配置项

新增字段必须同时处理三件事，缺一个就会在旧 `settings.json` 上炸：

1. `DefaultSettings()` 给默认值
2. `normalizeSettings()` 给零值兜底（旧文件里没有这个键）
3. README 对应章节补一句说明

### 日志与错误

用户可见的错误信息用中文，且要说「下一步怎么办」；`log.Printf` 前缀用 `[模块]` 形式。
不要在日志里打印 API Key、口令、完整请求体。

## 5. 提交信息

采用 Conventional Commits：

```
<type>(<scope>): <一句话说明>

<为什么改、改之前是什么行为、改之后是什么行为>
```

`type`：`feat` / `fix` / `perf` / `refactor` / `docs` / `test` / `chore` / `ci`。
`scope` 用包名或模块名，如 `hub`、`relay`、`console`、`release`。

```
fix(relay): 大请求体 gzip 被上游误报 401 导致账号级联熔断

UpstreamRequestGzip 默认改回 false；401/403 分支前置识别
ContextWindowExceeded，命中则改写为 400 直接交还客户端，不熔断不换站。
```

一个提交只做一件事。格式化、重命名这类噪音不要混进功能提交。

## 6. PR

- 标题同提交信息规范。
- 描述里写清：**改了什么 / 为什么 / 怎么验证的**（贴命令与关键输出）。
- 涉及限流、重试、熔断的改动，必须说明对「不把 429 透传给客户端」这一目标的影响。
- 涉及 `data/` 结构变更的，必须说明旧数据能否直接加载，不能就提供迁移方式。
- CI 全绿才算可评审。

## 7. 发版

```bash
# 1. bump 版本
#    改 main.go: var version = "1.1.2"
# 2. 更新 CHANGELOG.md 与 tools/release_notes.md
# 3. 提交并打 tag
git commit -am "chore: 版本号 1.1.1 → 1.1.2"
git tag -a v1.1.2 -m "v1.1.2"
git push origin master --tags
```

推 tag 会触发 `.github/workflows/release.yml`：跑测试 → 交叉编译 → 打包 fpk/zip → 建 Release → 上传 6 个资产。
也可以到 Actions 页面手动 `workflow_dispatch` 并填版本号（用于补发残缺的 Release）。

本地的 `tools/release.py` 保留作为离线兜底，但它依赖本机 Go 路径与代理，正常发版请走 CI。

## 8. 行为准则

参与本项目即视为同意 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)。
