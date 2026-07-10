# qq-bot-platform

基于 Golang + go-zero + GORM + MySQL 8.0 + Redis 7 + NapCat + OneBot v11 的 QQ Bot 平台第一阶段。

第一阶段目标是通过 NapCat 已授权扫码登录的 QQ 账号，调用 OneBot HTTP API 获取登录态、好友列表、群列表、指定好友最近 N 条私聊历史、指定群最近 N 条群聊历史，并把历史消息幂等写入 MySQL。

## 边界说明

本项目不实现 QQ 登录协议，不保存 QQ 密码，不读取本地 QQ 数据库，不 Hook QQ 客户端，不破解、抓包或绕过 QQ 安全机制。

NapCat 负责扫码登录用户自己的 QQ 账号。Go 服务只调用 NapCat 暴露的 OneBot HTTP API，历史消息同步能力依赖 NapCat 和 QQ 侧实际可获取范围，不承诺完整导出全部历史记录。

## 技术栈

- Golang
- go-zero
- GORM
- MySQL 8.0
- Redis 7
- Docker Compose
- NapCat OneBot HTTP API

## 目录结构

```text
.
├── README.md
├── docker-compose.yml
├── sql
│   └── init.sql
└── qqbot
    ├── go.mod
    ├── qqbot.go
    ├── qqbot.api
    ├── etc
    │   └── qqbot-api.yaml
    └── internal
        ├── config
        ├── entity
        ├── handler
        ├── logic
        ├── onebot
        ├── repository
        ├── service
        ├── svc
        └── types
```

## 启动 MySQL / Redis

```bash
docker compose up -d
```

MySQL 默认信息：

```text
host: 127.0.0.1
port: 3306
database: qq_bot
user: root
password: root
```

初始化脚本：

```text
sql/init.sql
```

如果你之前已经用旧库名启动过容器，需要删除旧 volume 后重新启动，或者手动执行 `sql/init.sql`。

## 配置 NapCat

先在 NapCat 中扫码登录你自己的 QQ 账号，并开启 OneBot HTTP API。

编辑：

```text
qqbot/etc/qqbot-api.yaml
```

关键配置：

```yaml
NapCat:
  BaseURL: http://127.0.0.1:3000
  AccessToken: ""
```

注意：`NapCat.BaseURL` 是 OneBot HTTP API 地址，不是 NapCat WebUI 地址。

如果 NapCat 配置了 access token：

```yaml
NapCat:
  BaseURL: http://127.0.0.1:3000
  AccessToken: your_token
```

服务会自动加请求头：

```text
Authorization: Bearer your_token
```

## 启动 Go 服务

```bash
cd qqbot
go mod tidy
go run qqbot.go -f etc/qqbot-api.yaml
```

默认监听：

```text
http://127.0.0.1:8888
```

## 接口验证

### 1. 获取登录态

```bash
curl http://127.0.0.1:8888/api/v1/onebot/login-info
```

预期返回：

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "user_id": 123456789,
    "nickname": "xxx"
  }
}
```

### 2. 获取好友列表

```bash
curl http://127.0.0.1:8888/api/v1/onebot/friends
```

### 3. 获取群列表

```bash
curl http://127.0.0.1:8888/api/v1/onebot/groups
```

### 4. 同步指定好友最近 N 条私聊历史

```bash
curl -X POST http://127.0.0.1:8888/api/v1/history/friend/sync \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "123456789",
    "count": 20
  }'
```

预期返回：

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "synced_count": 20
  }
}
```

### 5. 同步指定群最近 N 条群聊历史

```bash
curl -X POST http://127.0.0.1:8888/api/v1/history/group/sync \
  -H "Content-Type: application/json" \
  -d '{
    "group_id": "987654321",
    "count": 20
  }'
```

`count <= 0` 时默认 20，`count > 100` 时限制为 100。

## 数据库验证

查询最近消息：

```sql
select id, self_id, message_id, message_seq, message_type, group_id, user_id,
       target_id, raw_message, source_type, message_time
from message
order by id desc
limit 20;
```

确认 `raw_event` 已保存：

```sql
select message_id, length(raw_event) as raw_event_len
from message
order by id desc
limit 20;
```

幂等验证：重复调用同一个同步接口，不应该出现重复记录。

```sql
select self_id, message_id, count(*) as cnt
from message
group by self_id, message_id
having cnt > 1;
```

预期无结果。

## 关键日志

控制台会输出关键链路日志，例如：

```text
[OneBotClient] call action = get_login_info
[OneBotClient] response body = ...
[HistorySyncService] start sync friend history, userID = ...
[MessageRepository] duplicate message, selfID = ... messageID = ...
[MessageRepository] InsertIfNotExists success, messageID = ...
```

## 第一阶段验收标准

1. `docker compose up -d` 能启动 MySQL 和 Redis。
2. `go run qqbot.go -f etc/qqbot-api.yaml` 能启动服务。
3. `GET /api/v1/onebot/login-info` 能返回当前登录 QQ。
4. `GET /api/v1/onebot/friends` 能返回好友列表。
5. `GET /api/v1/onebot/groups` 能返回群列表。
6. `POST /api/v1/history/friend/sync` 能同步指定好友最近 N 条消息。
7. `POST /api/v1/history/group/sync` 能同步指定群最近 N 条消息。
8. `message` 表能看到同步后的记录。
9. 重复调用同步接口不会重复插入。
10. 控制台能看到关键 `fmt.Println` 调试日志。
