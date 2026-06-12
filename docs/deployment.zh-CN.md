# KunTunet 中文部署文档

本文档说明如何部署 KunTunet 的 TCP 内网穿透 MVP。

## 1. 部署拓扑

```text
公网用户
  |
  | 访问 公网服务器:9000
  v
公网服务器
  - 运行 kuntunet-server
  - 监听控制端口 7000
  - 监听映射端口 9000
  |
  | 客户端主动连接公网服务器:7000
  | TLS + 多路复用 stream
  v
内网机器
  - 运行 kuntunet-client
  - 转发到 127.0.0.1:8080
```

示例目标：把内网机器的 `127.0.0.1:8080` 暴露成公网服务器的 `0.0.0.0:9000`。

## 2. 前置条件

需要准备：

- 一台有公网 IP 的服务器，用来运行 `kuntunet-server`。
- 一台内网机器，用来运行 `kuntunet-client`。
- 公网服务器防火墙放行控制端口和映射端口，例如 `7000` 和 `9000`。
- 服务端和客户端使用同一个 `token`，或服务端使用 token 文件管理多个 agent token。

注意：公网部署建议启用 TLS，并使用 token 文件管理 agent token 的过期时间和撤销状态。仅测试环境建议使用明文连接。

## 3. 构建或选择发布包

推荐使用 Makefile 一键生成 macOS、Linux、Windows 发布包：

```bash
make package-all
```

生成后会得到：

```text
dist/macos/kuntunet_0.1.0_darwin_arm64.tar.gz
dist/macos/kuntunet_0.1.0_darwin_amd64.tar.gz
dist/linux/kuntunet_0.1.0_linux_amd64.tar.gz
dist/linux/kuntunet_0.1.0_linux_arm64.tar.gz
dist/windows/kuntunet_0.1.0_windows_amd64.zip
dist/*/*.sha256
```

如果只是本地构建当前平台：

```bash
make build
```

如果要构建 Linux x86_64 二进制但不打包：

```bash
make build-linux
```

也可以按平台单独打包：

```bash
make package-macos
make package-linux
make package-windows
```

## 4. 部署服务端

把 Linux 发布包上传到公网服务器：

```bash
scp dist/linux/kuntunet_0.1.0_linux_amd64.tar.gz root@你的公网服务器:/tmp/
```

登录公网服务器后解压并安装服务端二进制：

```bash
cd /tmp
tar -xzf kuntunet_0.1.0_linux_amd64.tar.gz
install -m 0755 kuntunet_0.1.0_linux_amd64/bin/kuntunet-server /usr/local/bin/kuntunet-server
```

启动服务端，测试环境可以使用静态 token：

```bash
/usr/local/bin/kuntunet-server -control 0.0.0.0:7000 -token YOUR_SECRET_TOKEN
```

生产环境建议使用 TLS 和 token 文件：

```bash
/usr/local/bin/kuntunet-server \
  -control 0.0.0.0:7000 \
  -token-file /etc/kuntunet/tokens.json \
  -tls-cert /etc/kuntunet/server.crt \
  -tls-key /etc/kuntunet/server.key \
  -metrics 127.0.0.1:9100 \
  -log-level info
```

正常启动后会看到类似日志：

```text
level=info control listener ready addr=[::]:7000
level=info kuntunet server listening addr=[::]:7000 tls=true
```

服务端参数说明：

- `-control`：客户端连接服务端的控制地址，公网部署通常使用 `0.0.0.0:7000`。
- `-token`：服务端和客户端共享的认证 token。
- `-token-file`：JSON token 文件，支持多个 agent token、过期时间和撤销状态。
- `-tls-cert` / `-tls-key`：启用 TLS。
- `-metrics`：暴露 Prometheus 文本格式指标。
- `-log-level`：日志级别，支持 `debug`、`info`、`warn`、`error`。

token 文件示例：

```json
{
  "tokens": [
    {
      "token": "YOUR_AGENT_TOKEN",
      "agent_id": "office-devbox",
      "project_id": "default",
      "expires_at": "2027-01-01T00:00:00Z",
      "revoked": false
    }
  ]
}
```

## 5. 部署客户端

把 Linux 发布包上传到内网机器：

```bash
scp dist/linux/kuntunet_0.1.0_linux_amd64.tar.gz root@你的内网机器:/tmp/
```

登录内网机器后解压并安装客户端二进制：

```bash
cd /tmp
tar -xzf kuntunet_0.1.0_linux_amd64.tar.gz
install -m 0755 kuntunet_0.1.0_linux_amd64/bin/kuntunet-client /usr/local/bin/kuntunet-client
```

下面示例中：

- `PUBLIC_SERVER_IP` 表示你的公网服务器 IP 或域名。
- `YOUR_SECRET_TOKEN` 表示服务端和客户端共享的认证 token，请替换成足够复杂的随机字符串。

假设内网服务监听在 `127.0.0.1:8080`，启动客户端：

```bash
/usr/local/bin/kuntunet-client \
  -server PUBLIC_SERVER_IP:7000 \
  -token YOUR_SECRET_TOKEN \
  -name web \
  -remote 0.0.0.0:9000 \
  -local 127.0.0.1:8080
```

启用 TLS、metrics 和自动重连参数：

```bash
/usr/local/bin/kuntunet-client \
  -server PUBLIC_SERVER_IP:7000 \
  -token YOUR_AGENT_TOKEN \
  -tls \
  -tls-ca /etc/kuntunet/ca.crt \
  -name web \
  -remote 0.0.0.0:9000 \
  -local 127.0.0.1:8080 \
  -reconnect-min 1s \
  -reconnect-max 30s \
  -heartbeat 30s \
  -metrics 127.0.0.1:9101 \
  -log-level info
```

正常连接后会看到类似日志：

```text
level=info connecting server=PUBLIC_SERVER_IP:7000
level=info connected server=PUBLIC_SERVER_IP:7000 tls=true
level=info tunnel ready tunnel=web remote=0.0.0.0:8080 local=127.0.0.1:8080
level=info agent running
```

当外部用户访问远端端口时，客户端还会打印类似日志：

```text
level=info forwarding start request_id=1 tunnel=web remote=0.0.0.0:8080 local=127.0.0.1:8080
level=info forwarding closed request_id=1 tunnel=web inbound_bytes=123 outbound_bytes=456
```

客户端参数说明：

- `-server`：公网服务端的控制地址。
- `-token`：必须和服务端一致。
- `-name`：隧道名称，同一个服务端内不要重复。
- `-remote`：服务端要监听的公网映射端口。
- `-local`：内网机器上的本地服务地址。
- `-tls`：启用 TLS 连接服务端。
- `-tls-ca`：指定服务端证书 CA。
- `-tls-server-name`：覆盖 TLS 校验使用的 ServerName。
- `-tls-insecure-skip-verify`：跳过证书校验，仅建议临时排障。
- `-reconnect-min` / `-reconnect-max`：指数退避重连范围。
- `-heartbeat`：心跳间隔。
- `-metrics`：暴露 metrics。
- `-log-level`：日志级别。

## 6. 使用配置文件启动客户端

也可以使用 JSON 配置文件。示例：

```json
{
  "server_addr": "PUBLIC_SERVER_IP:7000",
  "token": "YOUR_SECRET_TOKEN",
  "client_id": "office-devbox",
  "tls": true,
  "tls_ca": "/etc/kuntunet/ca.crt",
  "tls_server_name": "kuntunet.example.com",
  "tls_insecure_skip_verify": false,
  "reconnect_min": "1s",
  "reconnect_max": "30s",
  "heartbeat": "30s",
  "tunnels": [
    {
      "name": "web",
      "remote_addr": "0.0.0.0:9000",
      "local_addr": "127.0.0.1:8080"
    }
  ]
}
```

保存为 `/etc/kuntunet/client.json` 后启动：

```bash
/usr/local/bin/kuntunet-client -config /etc/kuntunet/client.json
```

## 7. 验证连通性

在内网机器确认本地服务可访问：

```bash
curl http://127.0.0.1:8080
```

在任意能访问公网服务器的机器上验证远端端口：

```bash
curl http://PUBLIC_SERVER_IP:9000
```

如果是非 HTTP 的 TCP 服务，可以用 `nc` 测试：

```bash
nc -vz PUBLIC_SERVER_IP 9000
```

## 8. systemd 托管服务端

发布包里已经包含 systemd 模板：

```text
kuntunet_0.1.0_linux_amd64/systemd/kuntunet-server.service
kuntunet_0.1.0_linux_amd64/env/server.env.example
```

复制模板：

```bash
mkdir -p /etc/kuntunet
install -m 0644 /tmp/kuntunet_0.1.0_linux_amd64/env/server.env.example /etc/kuntunet/server.env
install -m 0644 /tmp/kuntunet_0.1.0_linux_amd64/systemd/kuntunet-server.service /etc/systemd/system/kuntunet-server.service
```

编辑 `/etc/kuntunet/server.env`，把 `KUNTUNET_TOKEN` 改成真实 token。

也可以手动创建服务文件。

创建 `/etc/systemd/system/kuntunet-server.service`：

```ini
[Unit]
Description=KunTunet Server
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/kuntunet-server -control 0.0.0.0:7000 -token YOUR_SECRET_TOKEN
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

启动并设置开机自启：

```bash
systemctl daemon-reload
systemctl enable --now kuntunet-server
systemctl status kuntunet-server
```

查看日志：

```bash
journalctl -u kuntunet-server -f
```

## 9. systemd 托管客户端

发布包里已经包含 systemd 模板：

```text
kuntunet_0.1.0_linux_amd64/systemd/kuntunet-client.service
```

创建配置目录：

```bash
mkdir -p /etc/kuntunet
```

把客户端配置保存到 `/etc/kuntunet/client.json`。

创建 `/etc/systemd/system/kuntunet-client.service`：

```ini
[Unit]
Description=KunTunet Client
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/kuntunet-client -config /etc/kuntunet/client.json
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

启动并设置开机自启：

```bash
systemctl daemon-reload
systemctl enable --now kuntunet-client
systemctl status kuntunet-client
```

查看日志：

```bash
journalctl -u kuntunet-client -f
```

## 10. 常见问题

### 客户端连不上服务端

检查：

- 公网服务器安全组或防火墙是否放行 `7000`。
- 客户端的 `-server` 是否写成公网 IP 或可解析域名。
- 服务端是否已经启动。
- 服务端和客户端 token 是否一致。

### 外部访问公网端口失败

检查：

- 公网服务器是否放行映射端口，例如 `9000`。
- 客户端是否已经成功连接服务端。
- `-remote` 是否监听在 `0.0.0.0:9000`，而不是只监听 `127.0.0.1:9000`。
- 服务端上该端口是否被其他程序占用。

### 连接建立了但没有返回数据

检查：

- 内网机器本地服务是否正在监听 `-local` 指定地址。
- 如果本地服务只监听 `127.0.0.1`，客户端也应该配置 `127.0.0.1:端口`。
- 如果本地服务监听在容器里，需要确认容器端口已经映射到宿主机。

### 多个隧道怎么配

在 JSON 配置的 `tunnels` 里增加多个条目：

```json
{
  "server_addr": "PUBLIC_SERVER_IP:7000",
  "token": "YOUR_SECRET_TOKEN",
  "client_id": "office-devbox",
  "tunnels": [
    {
      "name": "web",
      "remote_addr": "0.0.0.0:9000",
      "local_addr": "127.0.0.1:8080"
    },
    {
      "name": "ssh",
      "remote_addr": "0.0.0.0:2222",
      "local_addr": "127.0.0.1:22"
    }
  ]
}
```

然后访问：

```bash
curl http://PUBLIC_SERVER_IP:9000
ssh -p 2222 user@PUBLIC_SERVER_IP
```

## 11. 停止服务

手动启动时按 `Ctrl+C` 停止。

systemd 启动时执行：

```bash
systemctl stop kuntunet-server
systemctl stop kuntunet-client
```

## 12. 安全建议

- 使用长度足够的随机 token。
- 公网服务器只开放必要端口。
- 不要把敏感内网服务直接暴露给公网。
- 生产环境建议后续增加 TLS、访问控制、限流和审计日志。
