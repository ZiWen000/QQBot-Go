# 架构说明

第一阶段只实现 NapCat/OneBot HTTP 事件接收和消息入库，不实现大模型、后台管理、WebSocket 或插件系统。

## 调用链路

1. NapCat 收到用户授权 QQ Bot 账号的私聊或群聊消息。
2. NapCat 通过 HTTP POST 推送 OneBot v11 事件到 `/api/v1/onebot/events`。
3. Handler 读取原始 JSON 字节。
4. Logic 解析 `post_type`，忽略非 `message` 事件。
5. Service 基于 `self_id + message_id` 做幂等。
6. Repository 使用 GORM 写入 MySQL `message` 表。
7. 系统保存完整 `raw_event`，为后续图片、语音、文件、@ 等消息扩展保留原始数据。

## 分层职责

- `handler`：HTTP 入口，读取 raw body，返回统一响应。
- `logic`：解析 JSON，判断事件类型，编排 service。
- `service`：消息幂等、实体构造、业务规则。
- `repository`：封装 GORM 数据库操作。
- `entity`：数据库表映射。
- `domain`：OneBot 事件结构。
- `svc`：依赖初始化和注入。
