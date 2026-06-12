# KunTunet

KunTunet 是一个用 Go 实现的 TCP 内网穿透 MVP。它通过一台公网中转服务器，把内网机器上的 TCP 服务暴露到公网端口。

## 架构

```text
外部访问者 -> kuntunet-server 远端端口 -> mux stream -> kuntunet-client -> 内网本地服务
```

客户端会主动连接公网服务端并保持一条长连接。认证通过后，连接会切换为多路复用会话；当外部用户访问服务端的远端端口时，服务端在这条长连接上打开一个 stream，客户端把该 stream 转发到本地服务。

当前版本已支持：

- TLS 加密连接，服务端通过 `-tls-cert` / `-tls-key` 启用，客户端通过 `-tls` / `-tls-ca` 启用。
- 静态 token 或 token 文件认证，token 文件支持过期时间和撤销状态。
- 客户端常驻自动重连、心跳检测和 server 地址轮换。
- 分级日志：`debug`、`info`、`warn`、`error`。
- Prometheus 文本格式 metrics。
- 单连接多 stream 转发，避免每个外部连接都新建 data connection。

## 文档

- [中文部署文档](docs/deployment.zh-CN.md)
- [产品化设计与架构路线图](docs/product-roadmap.zh-CN.md)
- [客户端配置示例](configs/client.example.json)
- [Token 配置示例](configs/tokens.example.json)

## 快速本地体验

启动一个本地 HTTP 服务：

```bash
python3 -m http.server 8080
```

启动中转服务端：

```bash
go run ./cmd/kuntunet-server -control 127.0.0.1:7000 -token secret
```

启动内网客户端：

```bash
go run ./cmd/kuntunet-client \
  -server 127.0.0.1:7000 \
  -token secret \
  -name web \
  -remote 127.0.0.1:9000 \
  -local 127.0.0.1:8080
```

启用 TLS 的示例：

```bash
go run ./cmd/kuntunet-server \
  -control 0.0.0.0:7000 \
  -token-file configs/tokens.example.json \
  -tls-cert server.crt \
  -tls-key server.key \
  -metrics 127.0.0.1:9100
```

```bash
go run ./cmd/kuntunet-client \
  -server PUBLIC_SERVER_IP:7000 \
  -token YOUR_AGENT_TOKEN \
  -tls \
  -tls-ca ca.crt \
  -name web \
  -remote 0.0.0.0:9000 \
  -local 127.0.0.1:8080 \
  -metrics 127.0.0.1:9101
```

访问远端端口：

```bash
curl http://127.0.0.1:9000
```

## 构建

推荐使用 Makefile 构建。当前平台构建：

```bash
make build
```

Linux x86_64 构建：

```bash
make build-linux
```

macOS 构建：

```bash
make build-macos
```

Windows 构建：

```bash
make build-windows
```

构建全部常用平台：

```bash
make build-all
```

产物会输出到 `dist/`，例如：

```text
dist/macos/kuntunet_0.1.0_darwin_arm64/bin/kuntunet-server
dist/macos/kuntunet_0.1.0_darwin_arm64/bin/kuntunet-client
dist/linux/kuntunet_0.1.0_linux_amd64/bin/kuntunet-server
dist/linux/kuntunet_0.1.0_linux_amd64/bin/kuntunet-client
dist/windows/kuntunet_0.1.0_windows_amd64/bin/kuntunet-server.exe
dist/windows/kuntunet_0.1.0_windows_amd64/bin/kuntunet-client.exe
```

一键生成 macOS、Linux、Windows 发布包：

```bash
make package-all
```

也可以按平台单独生成：

```bash
make package-macos
make package-linux
make package-windows
```

发布包示例：

```text
dist/macos/kuntunet_0.1.0_darwin_arm64.tar.gz
dist/macos/kuntunet_0.1.0_darwin_amd64.tar.gz
dist/linux/kuntunet_0.1.0_linux_amd64.tar.gz
dist/linux/kuntunet_0.1.0_linux_arm64.tar.gz
dist/windows/kuntunet_0.1.0_windows_amd64.zip
dist/*/*.sha256
```

查看版本：

```bash
dist/macos/kuntunet_0.1.0_darwin_arm64/bin/kuntunet-client version
```

## 当前范围

当前版本支持 TCP 转发、TLS、token 文件鉴权、自动重连、基础 metrics 和内置多路复用。HTTP 域名路由、UDP、QUIC、Web 管理界面和 P2P NAT 打洞属于后续扩展方向。
