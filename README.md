# hellogrpc-example

演示 protobuf 跨文件引用时，Go import path 如何落到生成代码里。

本例中：

- `helloworld/v1/greeter.proto` 使用文件内 `option go_package = "..."`
- `common/v1/types.proto` **不写** `go_package`，改由命令行 `M<proto>=<import path>` 指定

## 目录结构

```text
proto/
  common/v1/types.proto          # 无 go_package；靠 M 映射
  helloworld/v1/greeter.proto    # go_package = .../gen/helloworld/v1;helloworldv1
                                 # import "common/v1/types.proto"
gen/                             # protoc 生成目录
cmd/
  server/main.go
  client/main.go
```

`greeter.proto` 引用 `common.v1.User` / `common.v1.Timestamp`。生成后可在 `gen/helloworld/v1/greeter.pb.go` 中看到：

```go
import (
    commonv1 "github.com/chaleaoch/hellogrpc/gen/common/v1"
)
```

这条 import path 来自生成命令里的：

```text
Mcommon/v1/types.proto="github.com/chaleaoch/hellogrpc/gen/common/v1;commonv1"
```

分号前是 Go import path，分号后是包名。

## 依赖工具

```bash
# protoc
# https://grpc.io/docs/protoc-installation/

# Go 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 确保 $HOME/go/bin 在 PATH 中
export PATH="$(go env GOPATH)/bin:$PATH"
```

## 生成命令

在仓库根目录执行：

```bash
protoc \
  -I proto \
  --go_out=. \
  --go_opt=module=github.com/chaleaoch/hellogrpc \
  --go_opt=Mcommon/v1/types.proto="github.com/chaleaoch/hellogrpc/gen/common/v1;commonv1" \
  --go-grpc_out=. \
  --go-grpc_opt=module=github.com/chaleaoch/hellogrpc \
  --go-grpc_opt=Mcommon/v1/types.proto="github.com/chaleaoch/hellogrpc/gen/common/v1;commonv1" \
  proto/common/v1/types.proto \
  proto/helloworld/v1/greeter.proto
```

说明：

- `-I proto`：让 `import "common/v1/types.proto"` 能解析
- `Mcommon/v1/types.proto=...`：给没有 `go_package` 的 `types.proto` 指定 Go import path / 包名（`M` 左侧是 import 路径，不是磁盘上的 `proto/...` 前缀）
- **分号 `;` 必须加引号**，否则 bash 会把它当成命令分隔符，报 `commonv1: command not found`
- `--go_opt=module=...` / `--go-grpc_opt=module=...`：按 import path 去掉 module 前缀后落到 `gen/...` 目录
- 生成结果：
  - `gen/common/v1/types.pb.go`
  - `gen/helloworld/v1/greeter.pb.go`
  - `gen/helloworld/v1/greeter_grpc.pb.go`

拉取 Go 依赖：

```bash
go mod tidy
```

## 运行

终端 1：

```bash
go run ./cmd/server
```

终端 2：

```bash
go run ./cmd/client
```

预期输出类似：

```text
SayHello => Hello, Alice! (user=Alice, at=...)
SayHelloStream => Hello, Alice! #1
SayHelloStream => Hello, Alice! #2
SayHelloStream => Hello, Alice! #3
```
