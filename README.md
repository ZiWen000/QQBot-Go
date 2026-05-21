# qq-bot-platform

基于 Golang + go-zero + NapCat + OneBot v11 的 QQ Bot 消息接入平台。第一阶段只实现最小可运行闭环：接收 OneBot HTTP 事件、解析 `post_type=message`、基于 `self_id + message_id` 幂等入库 MySQL，并保留完整 `raw_event`。

本项目只处理用户自己授权登录的 QQ Bot 账号收到的事件，不读取本地 QQ 聊天数据库，不 Hook 客户端，不绕过 QQ 安全机制。

## 目录结构

```text
.
├── README.md
├── SKILL.md
├── docker-compose.yml
├── sql
│   └── init.sql
├── docs
│   ├── architecture.md
│   ├── api.md
│   └── napcat-setup.md
└── qqbot
    ├── go.mod
    ├── qqbot.go
    ├── qqbot.api
    ├── etc
    │   └── qqbot-api.yaml
    └── internal
        ├── config
        ├── domain
        ├── entity
        ├── handler
        ├── logic
        ├── repository
        ├── service
        ├── svc
        └── types
```

## 初始化项目

```bash
mkdir qq-bot-platform
cd qq-bot-platform
```

当前仓库已经包含第一阶段代码，如果你就在本项目根目录，直接执行后续命令即可。

## 启动依赖

```bash
docker compose up -d
```

MySQL 默认连接信息：

```text
host: 127.0.0.1
port: 3306
database: qq_bot_platform
user: root
password: qqbot123
```

Redis 默认监听：

```text
127.0.0.1:6379
```

## 安装 goctl

```bash
go install github.com/zeromicro/go-zero/tools/goctl@latest
```

## 创建 go-zero 服务

```bash
goctl api new qqbot
```

当前仓库已经手写并保留了 raw body 读取逻辑。后续如果重新执行生成命令，需要确认 `qqbot/internal/handler/receiveoneboteventhandler.go` 仍然读取原始 body。

## 重新生成 api 代码

```bash
cd qqbot
goctl api go -api qqbot.api -dir .
```

## 整理依赖

```bash
cd qqbot
go mod tidy
```

## 启动服务

```bash
cd qqbot
go run qqbot.go -f etc/qqbot-api.yaml
```

服务默认监听：

```text
http://127.0.0.1:8888
```

启动成功后，控制台会看到类似日志：

```text
[main] config loaded, file = etc/qqbot-api.yaml
[ServiceContext] gorm.Open called
[ServiceContext] DB initialized
[MessageRepository] initialized
[MessageService] initialized
[main] starting server at 0.0.0.0:8888
```

## curl 测试：群聊消息

```bash
curl -X POST http://127.0.0.1:8888/api/v1/onebot/events \
  -H "Content-Type: application/json" \
  -d '{
    "time": 1710000000,
    "self_id": 123456789,
    "post_type": "message",
    "message_type": "group",
    "sub_type": "normal",
    "message_id": 10001,
    "group_id": 987654321,
    "user_id": 111222333,
    "raw_message": "你好，机器人",
    "message": "你好，机器人",
    "sender": {
      "user_id": 111222333,
      "nickname": "测试用户",
      "card": "测试群名片",
      "role": "member"
    }
  }'
```

预期响应：

```json
{
  "code": 0,
  "msg": "success"
}
```

## curl 测试：私聊消息

```bash
curl -X POST http://127.0.0.1:8888/api/v1/onebot/events \
  -H "Content-Type: application/json" \
  -d '{
    "time": 1710000100,
    "self_id": 123456789,
    "post_type": "message",
    "message_type": "private",
    "sub_type": "friend",
    "message_id": 10002,
    "user_id": 111222333,
    "raw_message": "私聊测试",
    "message": "私聊测试",
    "sender": {
      "user_id": 111222333,
      "nickname": "测试用户"
    }
  }'
```

## curl 测试：忽略 notice 事件

```bash
curl -X POST http://127.0.0.1:8888/api/v1/onebot/events \
  -H "Content-Type: application/json" \
  -d '{
    "time": 1710000200,
    "self_id": 123456789,
    "post_type": "notice",
    "notice_type": "group_increase",
    "group_id": 987654321,
    "user_id": 111222333
  }'
```

预期响应：

```json
{
  "code": 0,
  "msg": "ignored"
}
```

## 数据库验证

```sql
select * from message order by id desc limit 5;
```

确认：

1. `raw_event` 保存完整原始 JSON。
2. `raw_message` 和 `message_text` 都保存原始文本。
3. 群聊消息有 `group_id`，私聊消息 `group_id` 为空字符串。

## 幂等验证

重复执行同一个 curl，`message` 表中不应该插入重复记录：

```sql
select self_id, message_id, count(*) as cnt
from message
group by self_id, message_id
having cnt > 1;
```

预期无结果。

## NapCat 上报地址

Go 服务在本机运行时：

```text
http://127.0.0.1:8888/api/v1/onebot/events
```

NapCat 在 Docker 内、Go 服务在宿主机时：

```text
http://host.docker.internal:8888/api/v1/onebot/events
```

NapCat 在另一台机器时：

```text
http://192.168.x.x:8888/api/v1/onebot/events
```

建议验证顺序：

1. 先用 curl 模拟事件测试。
2. 再配置 NapCat 上报地址。
3. 最后在 QQ 群或私聊发送真实消息验证。

## 第一阶段验收标准

1. `docker compose up -d` 能启动 MySQL 和 Redis。
2. Go 服务能正常启动在 8888 端口。
3. `POST /api/v1/onebot/events` 能接收原始 JSON。
4. `post_type != message` 的事件会被忽略并返回 `ignored`。
5. `post_type = message` 的事件会被解析并入库。
6. `message` 表中 `self_id + message_id` 唯一。
7. 重复推送同一条 `message_id` 不会重复入库。
8. `raw_event` 保存完整原始 JSON。
9. `raw_message` 保存到 `raw_message` 和 `message_text`。
10. 控制台能看到关键 `fmt.Println` 调试日志。
