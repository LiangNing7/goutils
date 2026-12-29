# goutils 应用规范的选择与维护

对外入口在 [invar/manifest.yaml](../invar/manifest.yaml)，本仓的 .invar 只负责治理库代码。Go Module 仍是 `github.com/LiangNing7/goutils`。Go 1.24.0 是声明的最低版本，本轮复测使用 1.27.1。历史 [v1.3.0](compatibility.md) 没有清单，使用分开固定的规范修订。

## 哪个项目用哪个入口

| 输入 | 旧模式 go/cmd-app | 有 dependencies.yaml 的项目 |
| --- | --- | --- |
| 普通 Go 或无框架声明 | 通用入口 | 只选 go/cmd-app，不读取外部仓 |
| 间接依赖 v1.3.0 | auto 会选框架，generic 可退出 | go/cmd-app 仍用标准库 |
| 原路径 v1.3.0 | auto 或显式匹配 | 显式声明并选择 goutils/cmd-app |
| v1.1.5、v1.2.0 | 框架选择失败 | 通用项目无需声明此规范，声明时拒绝未验证组合 |
| 两条路径同时出现 | auto 冲突 | 清单 conflicts 拒绝混用 |
| 仅组织路径 | 只读预览 | 尚无可用发布物 |
| Go 本地替换 | 旧适配拒绝 | 当前清单只验证 v1.3.0。本地改规范可单独启用 INVAR_WORK |

生成入口来自 Invar `0c6e0c8` 的框架分支，已去掉自动选择。选择 [goutils/app](../invar/conventions/app.yaml) 后按应用导入路径触发。[完整指南](../invar/conventions/playbooks/app.md) 和 [行为参考](../examples/echo/README.md) 说明可复用的配置、日志和关闭规则。

| 生成文件 | 约束与证据 |
| --- | --- |
| cmd/&lt;binary&gt;/main.go | 固定装配。Run 管理信号、日志刷新和退出码，不依赖 main 的 defer |
| app/server.go | 固定 WithOptions、WithSilence 和一条回调。服务使用 WithRunFuncWithContext，单次命令用 WithRunFunc |
| app/options/options.go | 填参数及校验。已绑定键按 CLI、环境、文件、默认值降序覆盖。显式文件缺失或语法错误可能继续运行，不能当作严格拒绝 |
| internal/&lt;service&gt;/server.go | 填业务。常驻服务等待取消、关闭并回收资源。单次命令写一次结果、向外传递失败原因 |
| internal/&lt;service&gt;/server_test.go | 自动生成回滚、关闭或单次调用测试。升级时审查测试差异，已有文件不会自动替换 |

## 本地证据与回退

Invar `e0eb332bc9e3484a16db9671be4330ba4d5a8dcc`，发布模块 v1.3.0，手工参考 `1772f7476b080ce9ffbaae2d43e47580ba925149`。首轮结果保留在 [verification.md](verification.md)。本轮使用 [check.py](../examples/echo/check.py) 和 [只改四个填写文件的补丁](../examples/echo/invar-fill.patch)。补丁每段带原始文件摘要，须先对照生成计划中的 fillSlots 和文件摘要。复测从 Invar 根目录运行其 docs/providers/replay.py 的 app 阶段，参数和环境见该目录 README。

- 第一版 `7059e65d2fbb022cd9e45a013aaf9b7830b57946`。内容摘要 `c0e995a05d441e7c3294f48caefd7fdee2eb801ba13e9fb19d7e4aedd70e6892`。
- 第二版 `9740017116faecf112cf129bf8e658785ef4108d`。摘要 `05004b1dfc16eaea7056509827fb5e676bc67edfa023a45fc290d674947acdf5`。新增 errors.Is 检查，验证 InitHost 失败原因保留。后续 `06e52731f0d1a4f4b9af1df111214ad031fbf6b5` 仅整理导出指南末尾空行，另在无锁的独立消费者用 local-app 重跑两种入口及相同断言，退出 0。样例补丁来自 `9de8c5af6e405762c488af321eadf58c519a3e14`。
- 三次实际运行覆盖第一版断开来源、指定升级和回退。服务均返回 HTTP 200，SIGTERM 退出 0，可重绑。文件、环境、CLI、默认值、非法值和端口占用符合约定。单次命令一次输出 once，失败时输出 task failed 并退出 1。回退恢复原声明、锁和生成测试文件，业务、模块版本和绑定不变。
- 独立应用选中 Kubernetes v0.33.1。联合消费者按 v0.37.0 运行，生成的 NewApp 通过 RunContext 启动 API 和 Manager。调用方管理 SIGINT 和 log.Sync。注册、状态收敛和关闭通过，未见重复注册问题。混合版本未单独重跑全部 A2 参数组合。

有接口变化时一并更新导出模板、兼容声明、卡片、行为参考和补丁。先用工作区检查，再固定修订升级并重放上述用例。原路径保留，别给旧标签补文件。组织路径、跨 Go 版本降级、无缓存公网分发均待单独验证。
