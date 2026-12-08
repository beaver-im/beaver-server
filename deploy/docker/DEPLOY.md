# Beaver IM · 三机 Docker Compose 部署手册

> 适用：3 台**不同厂商、不在同一内网**的服务器，跑一套完整 Beaver IM。
> 技术路线：WireGuard 组内网 → Docker Compose + `network_mode: host` + etcd 服务发现（已开用户名密码认证）。
> Kubernetes / K3s 版本见 `../k8s/`，本文件只管 Compose。

---

## 0. 先理解两件事

**第一件：三台机器不在一个网里。**
所以第一步不是装 Docker，是先用 WireGuard 把它们拉进 `10.66.0.0/24`（见第 3 节）。
之后所有配置里写的 IP 都是 `10.66.0.x`，不是公网 IP。

**第二件：所有业务容器都是 `network_mode: host`**（不建 docker 网络、不做端口映射）。
含义只有一条，但决定了后面所有配置怎么写：

> **配置里的 `127.0.0.1` 只在「容器所在的那台机器」内有效。**
> 跨机器调用必须写对方的 WireGuard 地址。

基础设施容器（MySQL / Redis / etcd / RocketMQ）走 bridge + `ports:` 映射，
所以 A、C 两台机器访问 B 机的基础设施时，写 `10.66.0.12:3306` 这种形式。

### 0.1 每台机器必须设置 POD_IP（服务发现广播地址）

业务容器监听 `0.0.0.0`，但**注册进 etcd 的地址不能是 `0.0.0.0`，也不能让程序猜网卡 IP**
（猜到云厂商内网 IP，例如 `10.0.24.6`，其它厂商的机器就路由不到）。
这是标准做法：Kubernetes 用 Downward API 把 `status.podIP` 注入环境变量；
Consul 也单独提供 `-advertise`，因为"可路由地址不一定能绑定"。

本仓的做法与之一致：每台机器在启动前导出本机可达 IP，compose 会透传给所有业务容器：

```bash
# A 机
export POD_IP=10.66.0.11
# B 机
export POD_IP=10.66.0.12
# C 机
export POD_IP=10.66.0.13
```

`POD_IP` 用于 etcd / go-zero 服务注册（**有则必用**，覆盖 yaml 里写的 host）；监听仍推荐 `0.0.0.0:端口`。
未设置 `POD_IP` 时：用 yaml 里非 `0.0.0.0` 的 host（如 config.sh 填的 WireGuard IP），再否则才网卡探测（本地开发）。

---

## 1. 机器分工

| 代号 | 机器 | 规格 | 角色 | 跑什么 |
|---|---|---|---|---|
| **A** | 自己的 | 2C2G | edge | `open_api`(21900)、`social_api`(22100)、`office_api`(22400) |
| **B** | 亲哥 | 4C8G | core | 基础设施（MySQL/Redis/etcd/RocketMQ）+ 15 个 core 服务 + `gateway` |
| **C** | 网友赞助 | 4C8G | app | `agent_api`(22300)、`call_api`(21800)、`admin_api`(40000)、LiveKit、OpenSearch |

**为什么这么分**

- core 的 15 个服务之间 RPC 调用最密集，全放 B 机走 loopback，延迟最低、排障最简单。
- 基础设施跟 core 同机，避免跨机连库抖动；B 机 4C8G 也扛得住。
- 增值服务是独立进程，挂了不影响 IM 主链路（登录/收发消息），所以拆到 A、C。
- A 机只有 2C2G，只放最轻的 open / social / office。
- LiveKit（音视频）和 OpenSearch（检索/日志）最吃 CPU 和内存，都放 C 的 4C8G。

---

## 2. 端口总表

### 2.1 必须对外（安全组 / 防火墙放行）

| 机器 | 端口 | 用途 |
|---|---|---|
| B | `20800/tcp` | **gateway**，全站唯一 HTTP 入口 |
| C | `7880/tcp`、`7881/tcp`、`50000-50050/udp` | LiveKit 音视频 |
| B | `80/443` | 如果要上 Nginx / Caddy 做 TLS 终结 |

### 2.2 只对集群内部（走 WireGuard 内网，10.66.0.0/24）

| 机器 | 端口 | 用途 | 来源 |
|---|---|---|---|
| B | `3306/tcp` | MySQL | A、C |
| B | `6379/tcp` | Redis | A、C（LiveKit 也要） |
| B | `2379/tcp` | etcd（服务发现） | A、C |
| B | `9876/tcp`、`10911/tcp` | RocketMQ namesrv / broker | A、C |
| C | `9200/tcp` | OpenSearch（agent 向量检索） | B（agent 若在 C 则本机） |

> 这些都绑在 WireGuard 网卡上（`10.66.0.x`），公网不需要放行。
> 云厂商安全组只放行 UDP `51820`（WireGuard）和 2.1 里的业务端口即可。

### 2.3 业务端口（host 网络，同机直连，不用对外）

| 服务 | 端口 | 机器 | 服务 | 端口 | 机器 |
|---|---|---|---|---|---|
| `account_api` | 20100 | B | `account_rpc` | 30100 | B |
| `relation_api` | 20200 | B | `relation_rpc` | 30200 | B |
| `message_api` | 20300 | B | `message_rpc` | 30300 | B |
| `ws_api` | 20400 | B | `asset_rpc` | 30600 | B |
| `push_api` | 20500 | B | `notification_rpc` | 31000 | B |
| `asset_api` | 20600 | B | | | |
| `gateway_api` | 20800 | B | | | |
| `notification_api` | 21000 | B | | | |
| `platform_api` | 21600 | B | | | |
| `datasync_api` | 21700 | B | | | |
| `open_api` | 21900 | **A** | `social_api` | 22100 | **A** |
| `office_api` | 22400 | **A** | `call_api` | 21800 | **C** |
| `agent_api` | 22300 | **C** | `admin_api` | 40000 | **C** |

---

## 3. 先组网：WireGuard 把三台机器拉进一个内网

三台机器来自三个厂商，**互相看不到对方的内网**。后面所有配置都写 `10.66.0.x`，
所以必须先把这层网建起来，否则只能拿公网 IP 互连（延迟高、端口暴露、云厂商 NAT 还会给你埋坑）。

规划：

| 机器 | WireGuard 地址 |
|---|---|
| A | `10.66.0.11` |
| B | `10.66.0.12` |
| C | `10.66.0.13` |

### 3.1 每台机器生成密钥

三台都执行：

```bash
yum install -y wireguard-tools || apt install -y wireguard
mkdir -p /etc/wireguard && chmod 700 /etc/wireguard
wg genkey | tee /etc/wireguard/private.key | wg pubkey > /etc/wireguard/public.key
chmod 600 /etc/wireguard/private.key
echo "私钥: $(cat /etc/wireguard/private.key)"
echo "公钥: $(cat /etc/wireguard/public.key)"
```

把三台的**公钥**和**公网 IP** 记下来，填进下面两张表。

### 3.2 写 `/etc/wireguard/wg0.conf`

三台结构一样，只是 `Address` 和「对端」不同。以 **A 机** 为例：

```ini
[Interface]
Address = 10.66.0.11/24
ListenPort = 51820
PrivateKey = <A 的私钥>

[Peer]
# B
PublicKey = <B 的公钥>
Endpoint = <B 公网IP>:51820
AllowedIPs = 10.66.0.12/32
PersistentKeepalive = 25

[Peer]
# C
PublicKey = <C 的公钥>
Endpoint = <C 公网IP>:51820
AllowedIPs = 10.66.0.13/32
PersistentKeepalive = 25
```

B 机把 `Address` 换成 `10.66.0.12/24`，两个 Peer 写 A 和 C；
C 机换成 `10.66.0.13/24`，Peer 写 A 和 B。**其余不变。**

> `PersistentKeepalive = 25` 必须加。三台都在 NAT 后面时，不加会「刚连上就断」。

### 3.3 起服务并验证

```bash
systemctl enable --now wg-quick@wg0
wg show                     # 看 handshake 是否 recent
ping -c 3 10.66.0.12        # A 上 ping B
ping -c 3 10.66.0.13        # A 上 ping C
```

三台互 ping 都通，再往下做。

---

## 4. 三台机器共同前置

每台都执行一遍。

```bash
# 1) 时区（日志、消息时间戳全靠它）
timedatectl set-timezone Asia/Shanghai

# 2) Docker + compose 插件
curl -fsSL https://get.docker.com | sh
systemctl enable --now docker
docker compose version     # 必须能看到 v2.x

# 3) IM 是长连接服务，调内核参数
cat >> /etc/sysctl.conf <<'EOF'
net.core.somaxconn = 32768
net.ipv4.tcp_max_syn_backlog = 16384
net.ipv4.ip_local_port_range = 10000 65000
fs.file-max = 1048576
EOF
sysctl -p

# 4) 当前 shell 的句柄上限
ulimit -n 1048576
```

> 业务容器都是 `network_mode: host`，会直接监听宿主机所有网卡，
> WireGuard 的 `10.66.0.x` 天然可达，不需要额外配 Docker 网络。

---

## 5. B 机：先起基础设施

```bash
git clone <你的仓库> beaver
cd beaver/beaver-server/docker
```

**先改密码**，再启动。打开 `docker-compose.yml`，改这几处：

| 位置 | 默认值 | 改成 |
|---|---|---|
| `mysql` → `MYSQL_ROOT_PASSWORD` | `123456` | 强密码 |
| `redis` → `command --requirepass` | `123456` | 强密码 |
| `etcd-init` → `ETCD_ROOT_PASSWORD` | `root123456` | 强密码 |
| `etcd-init` → `ETCD_PASSWORD` | `beaver123456` | 强密码 |

改完启动：

```bash
docker compose up -d
docker compose ps
```

> **LiveKit 不在 B 机起。** 这份 compose 里虽然有 `livekit` 服务，但按分工它跑在 C 机，
> 所以 B 机执行：
> ```bash
> docker compose up -d mysql redis etcd etcd-init rocketmq-namesrv rocketmq-broker rocketmq-init
> ```
> 到 C 机再单独 `docker compose up -d livekit`（LiveKit 的 Redis 地址指向 `10.66.0.12:6379`）。

### 5.1 etcd 认证是怎么开的

`etcd-init` 是个一次性容器，分三阶段：

```sh
# 1) 探活：先带 root 凭据（认证已开时），失败再裸探活（首次启动）
until etcdctl --user=root:<root密码> endpoint health || etcdctl endpoint health; do sleep 2; done

# 2) 裸调用建运维账号并开启认证
etcdctl user add root:<root密码>
etcdctl user grant-role root root
etcdctl auth enable

# 3) 带 root 凭据建业务账号 + 最小权限角色
etcdctl --user=root:<root密码> user add beaver:<业务密码>
etcdctl --user=root:<root密码> role add serviceRW
etcdctl --user=root:<root密码> role grant-permission serviceRW --prefix=true readwrite /services/
etcdctl --user=root:<root密码> user grant-role beaver serviceRW
```

`root` 是运维账号；`beaver` 是业务账号，**只授 `serviceRW`，仅 `/services/` 前缀可读写**。
源码里自定义注册和 go-zero 服务发现用的都是 `/services/<服务名>/<addr>` 这一套 key
（`common/etcd/etcd.go` 与各业务仓同名文件），新增服务不用改授权。

`etcd-init` 跑完退出、状态 `Exited (0)` 是**正常现象**，不是崩溃；脚本幂等，重建容器后再跑也不会卡住。
数据落在挂载的 `./etcd`（容器内 `/etcd-data`），清库才需要 `docker compose down -v`。

### 5.2 验证 etcd 认证

```bash
docker compose logs etcd-init | tail -20
```

带账号应该通：

```bash
docker run --rm --network host quay.io/coreos/etcd:v3.4.13 \
  etcdctl --endpoints=http://127.0.0.1:2379 \
  --user beaver:beaver123456 endpoint health
```

不带账号应该被拒：

```bash
docker run --rm --network host quay.io/coreos/etcd:v3.4.13 \
  etcdctl --endpoints=http://127.0.0.1:2379 get /services --prefix
# 预期：etcdserver: user name is empty 或 authentication failed
```

两条都符合预期，才继续往下走。

### 5.3 MinIO（asset_api 依赖）

基础设施 compose 里**没有** MinIO。`asset_api` 的文件上传依赖它，
要么单独起一个 MinIO 容器，要么用云厂商对象存储（S3 兼容）。
部署前先在 B 机把 MinIO 跑起来，拿到 `Endpoint / AccessKey / SecretKey / Bucket`，
下一步填进配置。

---

## 6. B 机：core 15 个服务

```bash
cd beaver/beaver-server/deploy/docker
cp config.yaml config_prod.yaml
vi config_prod.yaml
```

`config_prod.yaml` 里所有 `REPLACE_ME_*` 都要填。按分组对照：

| 分组 | 填什么 | 举例（B_IP = 10.66.0.12） |
|---|---|---|
| `etcd` | B 机 IP + etcd 账号密码 | `10.66.0.12:2379` / `beaver` / 你的密码 |
| `bind` | **本机** WireGuard IP（B 机就是 `10.66.0.12`） | `Host: 10.66.0.12` / `ListenOn: 10.66.0.12` |
| `mysql` | DSN 前缀 | `root:密码@tcp(10.66.0.12:3306)/beaver` |
| `redis` | B 机 IP + 密码 | `10.66.0.12:6379` / 你的密码 |
| `rocketmq` | namesrv + AK/SK | `10.66.0.12:9876` |
| `minio` | MinIO 四件套 | `Endpoint: 10.66.0.12:9000` 等 |
| `smtp` | 邮件服务器 | 没有就留空占位 |
| `qiniu` | 七牛访问域名 | 不用就留空 |
| `addresses` | **A、C 两台机器的 IP** | 见下 |
| `jwt` | 三套票的密钥 | `openssl rand -hex 16` 生成，加前缀如 `beaver-jwt-user-<32hex>` |
| `assertion` | 网关断言 JWKS + 私钥 | ES256 密钥对；KeyID / JWKS / PEM 三处必须互相对应 |

> `bind` 这一组别跳过。源码配置里是 `Host: 0.0.0.0` / `ListenOn: 0.0.0.0`，
> 服务注册到 etcd 时，`0.0.0.0` 会被自动替换成**本机第一张网卡**的 IP ——
> 多网卡机器上这通常是云厂商内网 IP，另外两台机器根本路由不到。
> 直接填本机的 WireGuard IP，注册进去的就是 `10.66.0.12:30100`，确定可达。

`addresses` 分组是跨机器的关键，必须指向真实机器：

```yaml
- name: 开放平台 open_api 地址
  new: "http://10.66.0.11:21900"
- name: 社交 social 地址
  new: "http://10.66.0.11:22100"
- name: AI（ai_api + agent_api 同端口）地址
  new: "http://10.66.0.13:22300"
- name: 推送 push_api 地址
  new: "http://10.66.0.12:20500"
```

生成产物并启动：

```bash
./config.sh --config config_prod.yaml
cd dist
./start.sh
```

`dist/` 结构：一个根 `docker-compose.yaml` + 按服务拆分的配置目录 + `static/`。

单服务操作：

```bash
./start.sh gateway_api ws_api     # 只起这两个
./stop.sh  gateway_api            # 只停这个
./update.sh 3.0.6                 # 全量换镜像版本
```

---

## 7. A / C 机：增值服务

增值服务在各自的独立仓库里，每个仓库一套 `deploy/`（`docker/` 放 Compose 套件，`k8s/` 放 K8s 清单）。以 A 机的 open 为例：

```bash
git clone <beaver-server-open 仓库> beaver-open
cd beaver-open/deploy/docker
cp config.yaml config_prod.yaml
vi config_prod.yaml
```

填法与 core 一致，**所有基础设施地址都指向 B 机**：

| 分组 | 值 |
|---|---|
| `etcd` | `10.66.0.12:2379` + `beaver` / 密码 |
| `bind` | **本机** WireGuard IP（A 机 `10.66.0.11`，C 机 `10.66.0.13`） |
| `mysql` | `root:密码@tcp(10.66.0.12:3306)/beaver_open` |
| `redis` | `10.66.0.12:6379` + 密码 |
| `rocketmq` | `10.66.0.12:9876` |

然后：

```bash
./config.sh --config config_prod.yaml
cd dist && ./start.sh
```

### 7.1 各机器分别部署什么

| 机器 | 仓库 | 服务 | 端口 |
|---|---|---|---|
| A | `beaver-server-open` | `open_api` | 21900 |
| A | `beaver-server-social` | `social_api` | 22100 |
| A | `beaver-server-online` | `office_api` | 22400 |
| C | `beaver-server-ai` | `agent_api` | 22300 |
| C | `beaver-server-call` | `call_api` | 21800 |
| C | `beaver-server-backend` | `admin_api` | 40000 |
| C | 主仓 `docker/` | `livekit` | 7880 / 7881 / 50000-50050udp |
| C | 独立 compose | `opensearch` + `opensearch-dashboards` | 9200 / 5601 |

### 7.2 S2S 密钥必须跨仓配对

这是最容易踩的坑：**A/C 上的服务要和 B 上的 core 互相验签**，
两边密钥必须逐字一致，否则表现为 `401 / signature mismatch`。

| 一端 | 另一端 |
|---|---|
| core `account.yaml` → `S2S.Clients.<client>.ClientSecret` | 增值仓 `RemoteProxy.account.ClientSecret` |
| core `message.yaml` → `S2S.Clients.agent` | ai 仓 `RemoteProxy.message.ClientSecret` |
| 增值仓 `S2S.Secret` | core `RemoteProxy.<服务>.ClientSecret` |

改任何一边，另一边必须同步改，然后两边都重新 `./config.sh` + 重启。

---

## 8. 验证清单

按顺序打勾，哪一步不过就停在哪一步。

```bash
# 1) 基础设施在跑
cd beaver-server/docker && docker compose ps

# 2) etcd 认证生效
docker compose logs etcd-init | tail -5

# 3) core 服务全部 Up
cd ../deploy/docker/dist && docker compose ps

# 4) 服务有没有注册进 etcd
docker run --rm --network host quay.io/coreos/etcd:v3.4.13 \
  etcdctl --endpoints=http://10.66.0.12:2379 --user beaver:密码 \
  get /services --prefix --keys-only

# 5) 端口在听
ss -lntp | grep -E '20100|20300|20800'

# 6) 网关通
curl -i http://10.66.0.12:20800/beaver/api/account/auth_public/...

# 7) 单个服务日志
docker logs -f account_api
```

第 4 步应该能看到 `/services/account_api/...`、`/services/gateway_api/...` 这类 key。
看不到就说明注册失败，先看该服务日志里有没有 `上送etcd地址成功`。

---

## 9. 常见坑

| 现象 | 原因 | 处理 |
|---|---|---|
| 服务起来了，RPC 全连不上 | 业务账号权限不够 | `beaver` 只有 `serviceRW`（`/services/` 前缀）。用 `etcdctl --user root:密码 user grant-role beaver serviceRW` 恢复 |
| `user name is empty` / `authentication failed` | 配置里 etcd 的 `User`/`Pass` 没填或填错 | 检查 `config_prod.yaml` 的 `etcd` 三条规则都填了 |
| 跨机调不通，同机能通 | 配置里还是 `127.0.0.1` | 全部换成真实 IP，重新 `./config.sh` |
| 服务都起来了，但 A/C 调 B 的服务超时 | 注册进 etcd 的是云厂商内网 IP，不是 WireGuard IP | `config_prod.yaml` 的 `bind` 两条规则填本机 `10.66.0.x`，重新 `./config.sh` 后重启。用 `etcdctl get /services --prefix` 确认注册地址是 `10.66.0.x` |
| `etcd-init` 状态 Exited | 一次性初始化容器，正常 | 不用管，看日志有没有 `etcd auth initialized` |
| `etcd-init` 一直卡着不退出 | 认证已开，重跑了 `etcd-init`，health 检查没带凭证 | `docker compose down -v` 清 etcd 数据卷重来，或直接忽略这个容器 |
| 改了密码但服务连不上 | `etcd-init` 只在首次生效，已认证后不会重建用户 | 用 root 账号手动 `etcdctl user add` / `user grant-role`，或清空 etcd 数据卷重来 |
| asset 上传 500 | MinIO 没起 / 配置不对 | 见 5.3 |

---

## 10. 和 K8s 版本的关系

- `deploy/docker/` —— 本文件描述的这一套，当前优先。
- `deploy/k8s/` —— 同一批镜像的 K8s 清单，**草稿状态**：
  - ConfigMap 里的 `${VAR}` 目前没有任何代码做展开，apply 前必须用 `envsubst` 或 Helm 渲染。
  - 服务发现用 go-zero 原生 `k8s://beaver/<svc>:<port>`，不依赖 etcd。
  - 等 Compose 这套跑稳了再动。
