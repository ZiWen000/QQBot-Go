# qq-bot-platform

基于 Golang + go-zero + GORM + MySQL 8.0 + Redis 7 + NapCat + OneBot v11 的 QQ Bot 平台。

当前版本支持登录态、好友/群列表、历史消息同步，以及通过 OpenAI-compatible API 自动回复私聊和群聊 `@Bot` 消息。回复模式可通过 HTTP 在运行时切换，默认关闭。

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
├── go.mod
├── go.sum
├── qqbot.go
├── qqbot.api
├── docker-compose.yml
├── sql
│   └── init.sql
├── etc
│   └── qqbot-api.yaml
└── internal
    ├── bot
    ├── config
    ├── entity
    ├── handler
    ├── llm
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

如果已经存在 MySQL 数据卷，需要手动执行升级后的幂等脚本：

```powershell
Get-Content .\sql\init.sql | docker compose exec -T mysql mysql -uroot -proot
```

## 配置 NapCat

先在 NapCat 中扫码登录你自己的 QQ 账号，并开启 OneBot HTTP API。

编辑：

```text
etc/qqbot-api.yaml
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

同时在 NapCat 的 OneBot 网络配置中增加 HTTP 事件上报：

```text
POST http://127.0.0.1:8888/api/v1/onebot/events
```

NapCat 在 Docker 中而 Go 服务在宿主机时，使用：

```text
http://host.docker.internal:8888/api/v1/onebot/events
```

推荐将 OneBot 消息格式配置为消息段数组。代码同时兼容常见的 CQ 码文本 `@` 格式。

## 配置 AI 与回复策略

AI 接口必须兼容 OpenAI `POST /chat/completions`。编辑 `etc/qqbot-api.yaml`：

```yaml
AI:
  BaseURL: https://api.openai.com/v1
  APIKeyEnv: QQBOT_AI_API_KEY
  Model: gpt-4o-mini
  TimeoutSeconds: 30
  SystemPrompt: 你是一个通过 QQ 与用户交流的 AI 助手。回答要准确、简洁。

Bot:
  DefaultReplyMode: "off"
  ControlTokenEnv: QQBOT_CONTROL_TOKEN
  PrivateUserAllowlist:
    - "好友QQ号"
  PrivateUserBlocklist: []
  GroupAllowlist:
    - "QQ群号"
  UserRateLimitPerMinute: 5
  GroupRateLimitPerMinute: 10
  ContextMessageCount: 20
  MaxReplyRunes: 1000
```

白名单为空时，对应场景不会自动回复。黑名单优先级高于私聊白名单。API Key 和控制令牌只从环境变量读取，不要写入 YAML：

```powershell
$env:QQBOT_AI_API_KEY = "你的AI API Key"
$env:QQBOT_CONTROL_TOKEN = "一段足够长的随机字符串"
```

兼容本地无鉴权模型服务时，`QQBOT_AI_API_KEY` 可以为空，但 `AI.BaseURL` 和 `AI.Model` 必须配置。

## 启动 Go 服务

```bash
go mod tidy
go run qqbot.go -f etc/qqbot-api.yaml
```

默认监听：

```text
http://127.0.0.1:8888
```

## AI 回复模式

| mode | 行为 |
| --- | --- |
| `off` | 全部关闭，默认值 |
| `private` | 只回复私聊白名单用户 |
| `group_at` | 只在群白名单中被 `@` 时回复 |
| `all` | 同时开启私聊与群聊 `@` 回复 |

查看当前模式：

```powershell
curl.exe http://127.0.0.1:8888/api/v1/bot/reply-mode `
  -H "Authorization: Bearer $env:QQBOT_CONTROL_TOKEN"
```

切换模式：

```powershell
curl.exe -X PUT http://127.0.0.1:8888/api/v1/bot/reply-mode `
  -H "Authorization: Bearer $env:QQBOT_CONTROL_TOKEN" `
  -H "Content-Type: application/json" `
  -d '{"mode":"all"}'
```

如果没有配置 `QQBOT_CONTROL_TOKEN`，模式控制接口只接受本机回环地址请求。生产或局域网部署必须配置令牌。

消息处理链路：

```text
NapCat事件上报 -> 原始事件幂等入库 -> 模式/白名单/@判断
-> Redis分钟限流 -> MySQL最近上下文 -> AI API
-> OneBot发送私聊或群聊@回复 -> 审计日志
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

### 6. 模拟私聊事件

先把示例 `user_id` 加入 `PrivateUserAllowlist` 并开启 `private` 或 `all`：

```powershell
curl.exe -X POST http://127.0.0.1:8888/api/v1/onebot/events `
  -H "Content-Type: application/json" `
  -d '{"time":1710000000,"self_id":123456789,"post_type":"message","message_type":"private","message_id":10001,"user_id":111222333,"raw_message":"你好","message":[{"type":"text","data":{"text":"你好"}}],"sender":{"user_id":111222333,"nickname":"测试用户"}}'
```

真实联调时由 NapCat 自动上报，不需要手动调用此接口。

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

查看 AI 与 Bot 审计日志：

```sql
select * from llm_call_log order by id desc limit 20;
select * from bot_reply_log order by id desc limit 20;
select * from operation_audit_log order by id desc limit 20;
```

## 关键日志

控制台会输出关键链路日志，例如：

```text
[OneBotClient] call action = get_login_info
[OneBotClient] response body = ...
[ReceiveOneBotEventLogic] json.Unmarshal called, postType = message ...
[RateLimiter] allow checked, scope = user ...
[OpenAIClient] Chat response received, status = 200
[BotDispatcher] reply sent, messageType = private ...
[HistorySyncService] start sync friend history, userID = ...
[MessageRepository] duplicate message, selfID = ... messageID = ...
[MessageRepository] InsertIfNotExists success, messageID = ...
```

## 验收标准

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
11. `PUT /api/v1/bot/reply-mode` 能切换四种模式，并写入操作审计。
12. 私聊只对白名单用户触发，群聊只在白名单群 `@Bot` 时触发。
13. 重复事件不会重复调用 AI，超过限流不会继续调用 AI。
14. AI 调用和 OneBot 回复结果可在审计表中查询。

## 测试

```bash
go test ./...
```

单元测试覆盖回复模式、白名单策略、OneBot `@` 识别、提示词构造和 OpenAI-compatible 客户端。
