# v1.3.0 使用方与依赖清单

## 取样范围

只读选定提交的 Go 源文件。按 import 路径统计文件数，斜杠前为普通文件，后为 `_test.go`。一个文件可导入多个包，不按构建标签过滤。符号按该文件的实际导入别名查找，列出代表性的调用和类型。可在样本仓用 `git grep -n '"github.com/LiangNing7/goutils/' <提交> -- '*.go'` 复查，再用 `git show <提交>:<路径>` 查调用。未把工作树差异计入版本。

| 样本 | 提交 | go.mod 中 Go / goutils / component-base / controller-runtime | 命中 Go 文件 |
| --- | --- | --- | ---: |
| Nora 个人目录 | `3a07335cdbb84088db1addd30ce9c9076b293df0` | 1.27.1 / v1.3.0 / v0.37.0 / v0.25.1 | 147 |
| KAI | `e5662c7984b9b625bd47e5606e7195254dd8a8ef` | 1.26.3 / v1.1.5 / v0.36.1 / v0.24.1 | 12 |
| Nexorax | `cb1d214cd7c0d93eb88d3a3eb5349c190308c150` | 1.27.1 / v1.2.0 / v0.37.0 / v0.25.1 | 8 |
| Nora 组织工作树 | `3b359fa27d8d88f08161f7a74b8dc98779b0f03f` | 1.27.1 / v1.3.0 / v0.37.0 / v0.25.1 | 151 |

| pkg 下的包 | Nora 个人 | KAI | Nexorax | Nora 组织 | 代表入口、外部类型和兼容边界 |
| --- | ---: | ---: | ---: | ---: | --- |
| app | 14/0 | 4/0 | 4/0 | 14/0 | NamedFlagSetOptions、NewApp、WithDescription、WithOptions、WithDefaultValidArgs。Nora 有 7 个 WithRunFuncWithContext，Nexorax 有 2 个并用 WithNoConfig，KAI 仍用 2 个 WithRunFunc 及 WithLoggerContextExtractor。保留 Cobra、pflag 和分组参数，测试注册、取消、重载和启动链。 |
| options | 5/7 | 4/0 | — | 5/9 | Nora 组装 HTTP、GRPC、PostgreSQL、TLS、Metrics、JWT，KAI 还需 MySQL、Redis、Etcd。保留 pflag 与原生配置，旧测试覆盖地址、凭据、TLS、健康及本地 OTLP。 |
| errorsx | 65/56 | — | — | 66/57 | Nora 用 New、Code、Reason、FromError、ErrInternal、ErrorX。保留 HTTP 码、GRPCStatus 的 *status.Status、Is/As 及不可变修改器，已有错误链、gRPC 和并发测试。 |
| log | 12/0 | 4/0 | 4/0 | 12/0 | Options、NewOptions、Infow、Errorw、W、NewKratosLogger。Logger 嵌入 Kratos Logger 和 GORM Interface，Field 是 zapcore.Field 别名。保留输出格式和适配，已有并发、上下文和 SQL 参数测试。 |
| version | 3/0 | 1/0 | 2/0 | 4/0 | Get 与 PrintAndExitIfRequested。保留 pflag 绑定与退出码，版本测试涵盖动态版本。 |
| server | — | 3/0 | — | — | KAI 组装 Server、Serve、KratosAppConfig、NewKratosServer、NewEtcdRegistrar。保留 Kratos transport.Server 及 registry.Registrar。RunOrDie 无错误返回，Serve 等待取消。样例直接用 net/http 管理启动失败和关闭。 |
| authz | 1/0 | — | — | 1/0 | Nora 以 *gorm.DB 初始化 NewAuthz，使用 WithAclModel 及 WithAutoLoadPolicyTime。 |
| token | 1/1 | — | — | 1/1 | Nora 用 Init、ParseWithKey、SignWithClaims，保留 jwt.MapClaims。 |
| db | — | 3/0 | — | — | KAI 依赖 MySQLOptions、NewMySQL 及 GORM。 |
| i18n | — | 1/0 | — | — | KAI 用 FromContext 取本地化实例。 |
| store | — | 1/0 | — | — | KAI 依赖 DBProvider。 |
| store/where | — | 2/0 | — | — | KAI 依赖 Where 和 RegisterTenant。 |

未见产品直接导入 validation、util/retry、watch。validation 的 NewValidator、ValidRequired 可按需调用。数据库、认证、授权、缓存、锁、调度和产品存储只记录关联，未做整合或真实后端验证。上述版本为产品声明和源码调查，未构建产品或推断升级通过。

Invar `e308659a7fd2e1a224a30e9c3479d8e22145dec6`（Go 1.27.1）在 `packs/go/cmd-app/pack.yaml` 区分 daemon-two-phase、oneshot-command。其 `references/goutils-app-wiring.md` 指向 NewApp、WithDescription、WithOptions、WithDefaultValidArgs、WithRunFuncWithContext、NamedFlagSetOptions、根包 automaxprocs 及扁平配置兼容。原通用模板自定义 App，main 判断 Run 返回错误。采用 goutils 时必须按[实际入口](compatibility.md)改成无返回值 Run，并保留单次命令的旧回调。

## Kubernetes 依赖怎么处理

基于 v1.3.0 的直接导入逐项检查。`git grep -n '"k8s.io/' v1.3.0 -- 'pkg/*.go'` 可定位到源文件。[架构契约](../.invar/architecture.yaml) 在库根模块登记直接模块，禁止产品和 controlplane 导入，将下列已有 Kubernetes 模块限制在当前使用包。子模块单独做消费者检查。

| 模块 | 直接引用和公开类型 | 处理依据 |
| --- | --- | --- |
| component-base v0.33.1 | app 的 cli.Run、term、cli/flag，公开 Flags 返回 NamedFlagSets。options.LogsOptions 公开 VerbosityLevel、VModuleConfiguration、FormatOptions，Native 返回 *LoggingConfiguration。MetricsOptions.Native 返回 *metrics.Options。 | 保留既有入口。运行期日志和指标的 Kubernetes 配置应用转交框架。若以后分拆，先增加独立适配器并验证旧默认值和 flag，再安排不兼容变更。 |
| client-go v0.33.1 | app/config.go 内部用 util/homedir.HomeDir。 | 只用于默认目录查找。需复测跨系统和 HOME 缺失场景后再考虑替换。 |
| apimachinery v0.33.1 | util/retry 的 Retry、Poll、PollImmediate 都公开 wait.ConditionFunc，测试也导入 wait。watch.Start 只在内部调用 wait.ContextForChannel。 | 保留回调身份、退避和超时，替代方案是新增基于 context 的回调入口。watch 先维持关闭通道和取消语义，不为普通入口改调度器。 |
| utils v0.0.0-20250502105355-0f33e8f1c979 | options.ValidateAddress 用 ParseIPSloppy 和 ParsePort，util/controller.AppendPortIfNeeded 用 ParseIPSloppy。 | 均为实现引用。保留旧 IP 解析及端口 0 语义。 |
| klog/v2 v2.130.1 | db 插件、options 的 Kafka 日志、validation 的注册日志。 | 内部引用，保留原日志级别、格式和去向。pkg/log 本身没有直接导入 klog。 |

`app.WithDefaultHealthCheckFunc` 在包内引用 options，Go 按整个包编译，因此即使未启用默认健康检查，最小 CLI 仍需编译 options 中的日志、指标、数据库和消息客户端相关实现。新建轻量入口或迁移默认健康服务需要单独的行为基线。本轮保持生产文件和根模块不变，既有公开类型不变。导入 SDK、模块图中出现 SDK、实际连接外部系统是三个独立观测项。

测试额外需要可写临时目录、fsnotify、回环端口和本地内存 SQLite。app、options、errorsx、log 的这批回归无需运行数据库、OTLP 后端或集群。log 的 gorm_params_test.go 单独引入 glebarez/sqlite，多个包的测试使用 testify。根 CI 的 readonly 构建、vet、全仓测试和 CGO race 仍按原流程运行，局部分包结果不能代替它们。

## Go 1.24.0 独立消费者实测

Linux amd64，GOWORK=off，无 replace，间接版本见 [go.mod](../examples/echo/go.mod)。在 examples/echo 下分别执行以下命令。

```sh
export GOWORK=off
go list -deps ./cmd/echo-service
go list -deps ./cmd/echo-once
go mod graph | grep '^github.com/LiangNing7/goutils@v1.3.0 '
```

服务 717 个包、单次命令 716 个包（含标准库和自身）。去掉本模块的包后两者与库内 `go list -deps ./pkg/app` 的 715 个包完全一致。两者都编译了 goutils 的 app、log、db、options、util/strings、util/version、version，以及 52 个 k8s.io 下的包。其中 client-go 只用 util/homedir，component-base 引入 CLI、日志和指标，apimachinery 包括 meta/v1、runtime、resource。两个入口都没有 controlplane、产品、k8s.io/apiserver、k8s.io/kubernetes、controller-runtime 或 go.etcd.io 下的包。模块图中仍有 goutils 到 etcd/client/v3 v3.6.0 及上述五个 Kubernetes 模块的边。

库根 `go list -deps ./pkg/log` 返回 214 个包，追加 `-test` 后为 266 个，新增项包括 glebarez/sqlite 和 modernc.org 的 SQLite 依赖。测试依赖不计入普通入口的编译要求。
