# Go + Consul 服务发现 Demo（Docker Compose 一键启动）

这是一个**最小但工程级可用**的服务发现示例，基于：

* Go
* Consul（服务注册 / 健康检查 / 服务发现）
* Docker Compose（一键启动、多实例扩缩容）

你可以通过本项目快速理解并验证：

* 服务如何自动注册到 Consul
* Consul 如何基于健康检查自动剔除实例
* 客户端如何使用 **Watch（阻塞查询）** 感知服务变化，而不是频繁轮询

---

## 一、项目结构

```text
consul-compose-demo/
├── docker-compose.yml        # 一键启动 Consul + 服务
├── service/                  # 被注册的服务
│   ├── main.go
│   └── Dockerfile
├── client/                   # 服务发现客户端（Watch 模式）
│   ├── main.go
│   └── discovery/
│       └── consul.go
```

---

## 二、运行环境要求

* Docker >= 20.x
* Docker Compose v2
* Go >= 1.21（仅用于本地运行 client）

---

## 三、一键启动 Consul + 服务实例

在项目根目录执行：

```bash
docker compose up --build --scale user-service=2
```

启动后你会得到：

* 1 个 Consul Server（Dev 模式）
* 2 个 user-service 实例

Consul UI：

```
http://localhost:8500
```

在 UI 中可以看到：

```
user-service
  ├── user-service-xxxx (passing)
  └── user-service-yyyy (passing)
```

---

## 四、运行 Watch 客户端（查看服务变化）

新开一个终端，在项目根目录执行：

```bash
go run ./client
```

首次启动时，客户端会打印当前可用实例：

```text
service updated: [{172.18.0.3 8080} {172.18.0.4 8080}]
current instances: [{172.18.0.3 8080} {172.18.0.4 8080}]
```

说明：

* 已成功从 Consul 获取服务列表
* 本地缓存已建立
* Watch 已进入阻塞监听状态

---

## 五、验证 Watch 是否生效（关键）

### 1️⃣ 扩容服务

```bash
docker compose up --scale user-service=4
```

客户端**立刻**输出：

```text
service updated: [{...} {...} {...} {...}]
```

说明：

* Consul 服务列表发生变化
* 阻塞 Watch 被唤醒
* 本地缓存被更新

---

### 2️⃣ 缩容服务

```bash
docker compose up --scale user-service=1
```

约 10 秒后（健康检查失败）：

```text
service updated: [{172.18.0.3 8080}]
```

---

### 3️⃣ 强制 Kill 一个实例

```bash
docker ps | grep user-service
docker kill <container_id>
```

客户端输出：

```text
service updated: [{...}]
```

---

## 六、Watch 机制说明（重要）

本项目使用的是 Consul 官方推荐的 **Blocking Query（阻塞查询）**：

* 第一次查询获取服务列表
* 记录 `LastIndex`
* 后续请求携带 `WaitIndex`
* **只有服务发生变化时 Consul 才会返回**

效果：

* ❌ 没有频繁轮询
* ❌ 没有定时打 Consul
* ✅ 近实时更新
* ✅ Consul 压力极低

这是 Envoy、gRPC Resolver、Service Mesh 的同款机制。

---

## 七、常见问题排查

### Q1：客户端没有任何输出？

* 正常现象：**没有变化就不会打印**
* Watch 是阻塞的，不是轮询

---

### Q2：客户端连不上 Consul？

本地运行 client 时，地址必须是：

```go
127.0.0.1:8500
```

而不是：

```text
consul:8500   ❌（仅 Docker 内部可用）
```

---

### Q3：缩容后实例没消失？

* 等待健康检查失败（默认 10s）
* 只会返回 `passing` 状态的实例

---

## 八、你已经掌握了什么

通过这个 Demo，你已经完整跑通：

* Docker 环境下的服务注册
* Consul 健康检查与自动剔除
* 基于 Watch 的服务发现
* 本地缓存 + 并发安全

这是 **Kubernetes 之外** 最常见、最成熟的服务发现模式。

---

## 九、下一步建议（进阶）

在此基础上可以自然演进到：

1. 客户端负载均衡（Round-Robin / Random）
2. 失败实例本地熔断
3. HTTP / gRPC Resolver 封装
4. Consul + Envoy / Traefik 自动路由

如需继续扩展，可以直接在本 Demo 上追加实现。

---

## License

MIT