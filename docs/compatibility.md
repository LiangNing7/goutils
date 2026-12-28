# goutils v1.3.0 接入约定

基线为 `github.com/LiangNing7/goutils v1.3.0`（`d43ea4f1e973cfd5f402807130ab230274acfaf4`，Go 1.24.0，MIT）。下文的 `pkg/` 均相对该模块。每个消费者只用一种路径。普通服务直接用 `pkg/app`，业务可选 `pkg/log`、`pkg/errorsx`、`pkg/options` 等，无需运行集群、etcd 或控制面。

## 建立入口

```go
// app 来自 github.com/LiangNing7/goutils/pkg/app
func NewApp(name string, shortDesc string, opts ...Option) *App
type Option func(*App)
func WithOptions(opts any) Option
type RunFunc func() error
func WithRunFunc(run RunFunc) Option
type RunFuncWithContext func(ctx context.Context) error
func WithRunFuncWithContext(run RunFuncWithContext) Option
func (a *App) Command() *cobra.Command
func (a *App) Run()
func (a *App) RunContext(ctx context.Context) int
```

- 传入初始化好默认值的指针。分组时实现 `app.NamedFlagSetOptions` 的 `Flags() cliflag.NamedFlagSets`（`k8s.io/component-base/cli/flag`），扁平参数时实现 `app.FlagSetOptions` 的 `AddFlags(*pflag.FlagSet)`（`github.com/spf13/pflag`）。两者都要有 `Complete() error` 和 `Validate() error`。同时满足时先选分组版。缺方法仍能传给 WithOptions，但可能漏注册参数。用编译期接口断言。
- `pkg/options.IOptions` 是可组合的子配置，方法为 `AddFlags(*pflag.FlagSet, ...string)` 和 `Validate() []error`。在外层选项里调用它们并用 `errors.Join(errs...)` 汇总。保持旧的扁平键、标签和前缀。勿重复定义 config、version 和 component-base 的日志参数。
- 默认 Cobra 不拒绝位置参数，加 `WithDefaultValidArgs()` 可拒绝它们。默认回调返回 nil，若同时提供两种回调，只运行带 context 的那个。`WithSilence()` 跳过启动信息，仍会初始化日志并输出错误。app 已空导入根包 `go.uber.org/automaxprocs`。
- 用户参数解析后，启动配置读取，版本检查，Viper 绑定 flags 并 Unmarshal，依次调用可用的 Complete、Validate，初始化日志，运行可选 HealthCheckFunc，最后调用业务回调。任一步返回的错误阻止后续调用；读取文件的特殊行为见下文。生成器无需重复这些步骤。

## 参数和错误行为

默认提供 `--config/-c`、`--version`。显式文件优先，否则按应用名查当前目录，带连字符的名字还查 `~/.<第一段>` 和 `/etc/<第一段>`。对已注册键，未自行设置 Viper 覆盖项时，显式 CLI > 非空环境变量 > 配置文件 > flag 默认值。环境前缀取 NewApp 的 name，名称和键大写，连字符和键中的点转下划线。例如 `echo-service --listen` 对应 `ECHO_SERVICE_LISTEN` 和 YAML 的 `listen`。使用匹配的 `mapstructure` 标签。仅设置未绑定的环境键不能保证 Unmarshal 能识别它。

`WithNoConfig()` 跳过注册文件参数和此处的自动环境配置。v1.3.0 的 ReadInConfig 失败（包括显式文件缺失、语法错误）仅写 debug 日志，可能继续用默认值。要求严格文件检查的应用需另做适配。应使用能解码但无法通过 Validate 的值验证拒绝启动。`WithWatchConfig()` 仅对实现 `app.ConfigReloader` 的选项启用，重载候选取自新文件，独立完成校验和发布，不重放启动参数。配置、Cobra 初始化钩子及日志有进程级状态，独立进程测不同输入。

`Run()` 捕获 SIGINT/SIGTERM，调用 RunContext，执行 `log.Sync()` 后 `os.Exit(code)`，main 的 defer 无法完成清理。`RunContext(ctx)` 由调用方安排信号和刷新，正常路径返回 0，参数、校验、健康检查、启动或业务错误由 component-base CLI 输出诊断并返回 1。两者的 `--version[=raw]` 都会在回调前打印版本并直接退出 0。需检查错误链时用 `Command().ExecuteContext(ctx)` 获取 error，这条路径跳过 cli.Run 的参数规范化、日志钩子和退出码转换。

## 两种调用顺序

1. **daemon-two-phase** 由入口创建 opts，调用 `app.NewApp("echo-service", "Echo", app.WithOptions(opts), app.WithDefaultValidArgs(), app.WithSilence(), app.WithRunFuncWithContext(run(opts))).Run()`。在 run 返回的函数里将校验后的选项转为配置，调用 cfg.NewServer(ctx)，然后 server.Run(ctx)。创建阶段若失败就地释放已分配资源。运行阶段向调用方报告真实监听地址，遇到取消用独立有超时的上下文 Shutdown，超时强制 Close，等待服务协程退出，保留意外服务错误。默认健康检查会额外启动后台服务，默认地址 0.0.0.0:20250，不能代替上述就绪和关闭协议。
2. **oneshot-command** 也用 WithOptions、WithDefaultValidArgs、WithSilence，改用 `app.WithRunFunc(func() error { return task(opts) })`。回调执行一次后返回，失败用 `%w` 保留原因。无需监听、后台循环或自行调用 os.Exit。需要取消时可直接选 context 回调。

样例 A 约定：echo-service 默认或显式监听 127.0.0.1:0，stdout 输出 `LISTEN 127.0.0.1:<实际端口>`，GET /healthz 得 200 和 ok，SIGTERM 后返回 0 并释放端口。listen 值 bad 须报错且不监听。echo-once 正常 stdout 一行 `once`，--fail 失败含 `task failed`。

## 框架可复用范围

- 日志用 `log.Infow(msg, kv...)`、`log.Errorw(err, msg, kv...)`，可选 `app.WithLoggerContextExtractor(map[string]func(context.Context) string)` 和 `log.W(ctx)`。默认 info、console、stdout。app 从 log.disable-caller、disable-stacktrace、level、format、output-paths 读取设置，不自动注册业务日志选项，也不读取 log.enable-color。app 已初始化日志。
- 错误用 `errorsx.New(code, reason, format, args...)`、`WithCause`、`FromError`、`Is/As/Unwrap`。接收 With 系列返回的副本。ErrorX.Error 不展开 cause，需要面向 CLI 展示的原因应显式包含在消息中。API 状态映射归框架。
- `options.NewLogsOptions()`、`NewMetricsOptions()` 可输出 Kubernetes 原生配置。由框架核对 component-base 版本与默认值、处理 feature gates、日志冲突、指标注册、组件校验和应用配置。goutils 的 log.*、LogsOptions 的 logs.* 与 log.flush-frequency 以及 cli.Run 的日志参数分开处理。鉴权策略、存储、注册和管理器生命周期留在上层。

## 模块策略和回退

本轮持续维护旧路径，代价是组织名与 import 前缀不同，需确保旧地址能被 Go 解析，保留版本和修复渠道。仓库转移前单独验证权限、重定向和无缓存下载。即使 Git 转移成功，仍保持原 module、历史标签和自引用。组织路径 `github.com/norastack/goutils` 只作未来预演，没有真实可取版本前不生成正式依赖。

若决定改名，先盘点公开类型和模块图，在隔离分支同时改 module 与自引用，验证新版本可下载和独立构建，再按框架、范式、产品的依赖顺序切换。跨路径的 App、Option、ErrorX 等具名类型身份不同，双实例还可能重复注册全局 flag。一个消费者连同传递依赖一次切齐，避免用 replace 伪造兼容。为尚未迁移的使用方保留旧路径补丁线，至少到所有受支持消费者完成迁移与回退演练，停更日期另行协商。失败时恢复整组旧导入、go.mod、go.sum、生成配置和依赖版本，GOWORK=off 重建并复跑 A 及受影响的控制面测试。保留历史标签，仓库迁移和发布另行决策。
