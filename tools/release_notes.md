## Agnes 号池调度台 (agnes-hub-go) v{{VERSION}}

多账号聚合中转网关，支持 agnes / AMD / NVIDIA / M365 / OpenRouter 等渠道统一调度与 RPM 限流排队。

本版把总览的「请求链路」从**历史占比**改成**实时在途驱动**：哪个下游密钥正在请求就亮哪个，账号池完整列出全部账号（不再截断），无调用时链路收起。调度核心行为不变。

### 实时链路（新）

- 新增 `GET /api/inflight`：返回**此刻正在转发的下游密钥**（按在途并发数排序）与每个账号的实时在途数。
- 后端在四个转发入口（`handleTextish` / `handleMedia` / 控制台内置聊天）用 `markKeyInflight` 登记在途，defer 覆盖全部返回路径（鉴权失败、排队超时、正常返回、客户端断开都正确释放）。
- 链路卡左列只显示**正在调用**的密钥（全名不截断，`×N` 表并发），右侧是**全部账号**的多列网格——20+ 账号自动铺成 3~4 列，画布高度随之自适应。
- 在途账号高亮蓝圈并标注「N 在途」，冷却 / 停用账号灰显；429 红点走到网关即消失（网关内消化）。
- **无调用时整条链路收起**为「当前无在途调用」，不空转粒子；尊重 `prefers-reduced-motion`。

### 修正

- 修掉「下游密钥固定显示 4 个 / 名字被截断 / 账号只画 5 个」的问题——现在完全由实时在途值决定，账号池完整列出。
- 去掉独立「上游」盒子，网关连线直达每个账号，少一层视觉噪音。

### 验证

- `go build` / `go vet` / `go test ./internal/{web,relay,hub}/...` 全绿。
- 并发 3 个大生成实测：`/api/inflight` 正确返回 `active=true, keys=["dsh"], accounts={3 个:1}`。
- 桌面 1440×960 与移动 390×844 逐态截图核对（空闲收起 / 在途高亮 / 20 账号全量网格）。

### 下载

- `agnes-hub-go-{{VERSION}}.fpk` — 飞牛 fnOS 安装包
- `agnes-hub-go-windows-{{VERSION}}.zip` — Windows 绿色版
- `agnes-hub-go-linux-amd64` / `agnes-hub-go-linux-arm64` — Linux 二进制
- `agnes-hub-go.exe` — Windows 裸可执行文件
