# Echo 独立消费者

`example.org/echo` 是独立的 Go 1.24.0 模块。它只直接依赖已发布的 `github.com/LiangNing7/goutils v1.3.0` 和 pflag。服务负责监听和关闭，一次性命令只执行回调。两者共用 app 的配置、日志和退出机制。测试需 Linux、Python 3、Bash、可写临时目录和回环端口。

## 在 examples/echo 运行

```sh
# 发布版、当前检出、恢复发布版
bash verify.sh published
bash verify.sh local
bash verify.sh published
```

每次均设置 GOWORK=off，使用私有临时 modfile 和输出目录。local 仅在临时副本替换库目录，published 直接解析已发布模块。每次显示选中的依赖、检查编译依赖、构建两个二进制并执行相同断言。切回 published 无需改仓库。单独复现时可用以下命令。

```sh
export GOWORK=off
out=$(mktemp -d)
go build -mod=readonly -o "$out/" ./cmd/echo-service ./cmd/echo-once
python3 check.py "$out/echo-service" "$out/echo-once"
```

第三方生成的项目只需把自己的两个可执行文件传给 `check.py`。脚本不读取生成项目源码，在独立临时目录中写入输入并启动子进程。检查失败返回非零，保留场景或错误信息。直接手测请运行已编译的二进制，向服务进程发信号。

| 检查 | 输入 | 要求 |
| --- | --- | --- |
| A1 | 默认启动，或文件内容 `listen: 127.0.0.1:0` 配合 `--config input.yaml` | stdout 一行 `LISTEN 127.0.0.1:<端口>`。GET /healthz 响应 200 和 ok，SIGTERM 退出 0，原地址可再次监听 |
| A2 配置和恢复 | 将同一文件改成 `listen: bad` 再恢复 | 非法时退出 1，输出含 listen 且没有 LISTEN 行。恢复后再次通过 A1 |
| A2 环境 | 文件 bad，`ECHO_SERVICE_LISTEN=127.0.0.1:0`，`-c input.yaml` | 环境值覆盖文件，通过 A1。对调好坏值后必须拒绝启动 |
| A2 CLI | 非法环境加 `--listen 127.0.0.1:0`，单独再试 `--listen bad` 和已占用端口 | 显式参数覆盖环境。非法值、启动时端口冲突均退出 1，包含 listen，无就绪行 |
| A2 命令 | `echo-once` 和 `echo-once --fail` | 正常 stdout 恰好一行 once，退出 0。失败含 task failed，退出 1，不输出成功行 |

配置文件缺失和语法错误沿用库的宽松读取方式，拒绝启动用例选取可解码但无法通过校验的值。样例无持久数据。见[入口约定](../../docs/compatibility.md)与[依赖清单](../../docs/dependencies.md)。
