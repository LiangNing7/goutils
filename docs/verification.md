# 普通消费者本地验证

## 版本、环境和用法

- 库和手工消费者固定到 `1772f7476b080ce9ffbaae2d43e47580ba925149`。基线为 `github.com/LiangNing7/goutils v1.3.0`，解析到 `d43ea4f1e973cfd5f402807130ab230274acfaf4`，`h1:Ypa2B4cNXK66UtK9TwipXwvmeVMgEAraCUwRKe5dLCM=`。首次在私有空缓存中通过公开模块代理下载并校验。后续构建复用本地模块缓存。
- 库和 `example.org/echo` 均声明 Go 1.24.0，实用 go1.24.0 linux/amd64，WSL Debian。Go 1.27.1 是主机工具链，不能用它的结果代替最低版本。两版生产文件、根 go.mod 和 go.sum 相同。复核命令为 `git diff v1.3.0 1772f747 -- go.mod go.sum pkg ':!**/*_test.go'`。
- 命令从库根执行。设置 GOWORK=off，使用私有 GOPATH、GOMODCACHE、GOCACHE。仓库只读模式为 -mod=readonly。主机原缓存不可写时，首次运行在建锁阶段失败。无需修改缓存所有者或关闭模块校验。
- 本机采用 go-tool-guarded 独占共享锁，go test 通过 go-test-guarded 复用已持有的锁。每批前查 MemAvailable、vmstat 1 6 后五行 si/so 和 memory PSI，低于 3 GiB、连续换页或压力超限时延后。实读 scope 的 memory.high / memory.max / memory.swap.max 为 805306368 / 1073741824 / 0。GOMAXPROCS=2，GOMEMLIMIT=512MiB，-p=1，-parallel=1。主机出现连续换页时停止本批，低于 2 GiB 也停止。早期无写权限、等待锁超时和资源中止都未产生测试断言结论。后续批次使用 GOGC=25 和 -ldflags=-w 降低构建压力。

## 基线与回归

在 `git archive v1.3.0` 解出的临时目录按下面两组运行，最后一行在候选根目录运行。每条退出 0。新增用例 TestGroupedOptionsLifecycle 通过了对分组 HTTP 和日志参数、校验失败短路、health 顺序、context 回调优先级及错误链的检查。

```sh
go test -count=1 -p=1 -parallel=1 ./pkg/errorsx ./pkg/log
go test -count=1 -p=1 -parallel=1 ./pkg/app ./pkg/options
go test -count=1 -p=1 -parallel=1 ./pkg/app
```

```text
ok  	github.com/LiangNing7/goutils/pkg/errorsx	0.006s
ok  	github.com/LiangNing7/goutils/pkg/log	0.039s
ok  	github.com/LiangNing7/goutils/pkg/app	0.191s
ok  	github.com/LiangNing7/goutils/pkg/options	0.082s
ok  	github.com/LiangNing7/goutils/pkg/app	0.191s
```

## A1、A2 与配置恢复

Linux 下按 [echo 说明](../examples/echo/README.md)用同一套输入。命令已在仓库根目录运行，每次重新建立临时 modfile 的副本，产物和配置随该批清理。测试脚本固定为 `cff6bb7918fba8c6f18ebf897784c876fafdebc3` 中的 check.py。输出中的 reason 是已在子进程输出中匹配到的片段。每组均覆盖有效文件 → 非法值 bad → 恢复 `listen: 127.0.0.1:0`，以及环境和 CLI 冲突。恢复行用相同的 GET /healthz，端口每次由内核独立分配。端口占用由验证进程保持另一个回环监听器模拟。

### 发布基线

`bash examples/echo/verify.sh published` 退出 0。

```text
go version go1.24.0 linux/amd64
github.com/LiangNing7/goutils v1.3.0
k8s.io/apimachinery v0.33.1
k8s.io/client-go v0.33.1
k8s.io/component-base v0.33.1
github.com/spf13/pflag v1.0.6
github.com/spf13/cobra v1.8.1
github.com/spf13/viper v1.20.1
echo-service packages=717
echo-once packages=716
A1 default LISTEN 127.0.0.1:42214 GET /healthz=200 ok SIGTERM=0 rebind=ok
A1 file LISTEN 127.0.0.1:41566 GET /healthz=200 ok SIGTERM=0 rebind=ok
A2 echo-service --config input.yaml exit=1 reason='listen'
A2 env>file LISTEN 127.0.0.1:41544 GET /healthz=200 ok SIGTERM=0 rebind=ok
A1 restored LISTEN 127.0.0.1:41866 GET /healthz=200 ok SIGTERM=0 rebind=ok
A2 echo-service -c input.yaml exit=1 reason='listen'
A2 flag>env LISTEN 127.0.0.1:40836 GET /healthz=200 ok SIGTERM=0 rebind=ok
A2 echo-service --listen bad exit=1 reason='listen'
A2 echo-service --listen 127.0.0.1:43156 exit=1 reason='listen'
A2 echo-once  exit=0 reason=''
A2 stdout=once count=1
A2 echo-once --fail exit=1 reason='task failed'
```

### 本地候选

`bash examples/echo/verify.sh local` 退出 0。

```text
go version go1.24.0 linux/amd64
github.com/LiangNing7/goutils v1.3.0 (local checkout)
k8s.io/apimachinery v0.33.1
k8s.io/client-go v0.33.1
k8s.io/component-base v0.33.1
github.com/spf13/pflag v1.0.6
github.com/spf13/cobra v1.8.1
github.com/spf13/viper v1.20.1
echo-service packages=717
echo-once packages=716
A1 default LISTEN 127.0.0.1:42524 GET /healthz=200 ok SIGTERM=0 rebind=ok
A1 file LISTEN 127.0.0.1:41558 GET /healthz=200 ok SIGTERM=0 rebind=ok
A2 echo-service --config input.yaml exit=1 reason='listen'
A2 env>file LISTEN 127.0.0.1:41138 GET /healthz=200 ok SIGTERM=0 rebind=ok
A1 restored LISTEN 127.0.0.1:40554 GET /healthz=200 ok SIGTERM=0 rebind=ok
A2 echo-service -c input.yaml exit=1 reason='listen'
A2 flag>env LISTEN 127.0.0.1:41786 GET /healthz=200 ok SIGTERM=0 rebind=ok
A2 echo-service --listen bad exit=1 reason='listen'
A2 echo-service --listen 127.0.0.1:40794 exit=1 reason='listen'
A2 echo-once  exit=0 reason=''
A2 stdout=once count=1
A2 echo-once --fail exit=1 reason='task failed'
```

### 恢复发布基线

`bash examples/echo/verify.sh published` 退出 0。

```text
go version go1.24.0 linux/amd64
github.com/LiangNing7/goutils v1.3.0
k8s.io/apimachinery v0.33.1
k8s.io/client-go v0.33.1
k8s.io/component-base v0.33.1
github.com/spf13/pflag v1.0.6
github.com/spf13/cobra v1.8.1
github.com/spf13/viper v1.20.1
echo-service packages=717
echo-once packages=716
A1 default LISTEN 127.0.0.1:42368 GET /healthz=200 ok SIGTERM=0 rebind=ok
A1 file LISTEN 127.0.0.1:41290 GET /healthz=200 ok SIGTERM=0 rebind=ok
A2 echo-service --config input.yaml exit=1 reason='listen'
A2 env>file LISTEN 127.0.0.1:41452 GET /healthz=200 ok SIGTERM=0 rebind=ok
A1 restored LISTEN 127.0.0.1:41996 GET /healthz=200 ok SIGTERM=0 rebind=ok
A2 echo-service -c input.yaml exit=1 reason='listen'
A2 flag>env LISTEN 127.0.0.1:40666 GET /healthz=200 ok SIGTERM=0 rebind=ok
A2 echo-service --listen bad exit=1 reason='listen'
A2 echo-service --listen 127.0.0.1:43198 exit=1 reason='listen'
A2 echo-once  exit=0 reason=''
A2 stdout=once count=1
A2 echo-once --fail exit=1 reason='task failed'
```

**结果**　三轮 A1、A2 均通过。参数覆盖顺序、非法配置、启动端口冲突、命令执行次数和退出码一致。R1 可引用上述三组同请求输出。测试涉及临时配置和回环 HTTP，无持久数据，存储读回及备份恢复不适用。候选与发布版是相同的库生产实现，结论限于同版重建、恢复依赖来源和配置恢复，未进行程序跨版降级。
