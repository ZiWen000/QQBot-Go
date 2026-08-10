# API 说明

## POST /api/v1/onebot/events

接收 NapCat 上报的原始 OneBot 事件。消息会先按 `self_id + message_id` 幂等入库，再决定是否触发 AI。NapCat 配置了 access token 时，请求必须携带相同的 Bearer Token。

## GET /api/v1/bot/reply-mode

返回当前运行时回复模式。

## PUT /api/v1/bot/reply-mode

请求：

```json
{
  "mode": "all"
}
```

允许值为 `off`、`private`、`group_at`、`all`。配置 `QQBOT_CONTROL_TOKEN` 后，请求必须携带 `Authorization: Bearer <token>`；未配置时只允许本机调用。

## GET /api/v1/onebot/login-info

调用 NapCat `get_login_info`，返回当前登录 QQ 账号。

## GET /api/v1/onebot/friends

调用 NapCat `get_friend_list`，返回好友列表。

## GET /api/v1/onebot/groups

调用 NapCat `get_group_list`，返回群列表。

## POST /api/v1/history/friend/sync

请求：

```json
{
  "user_id": "123456789",
  "count": 20
}
```

流程：

1. 调用 `get_login_info` 获取 `self_id`。
2. 调用 `get_friend_msg_history` 获取最近 N 条私聊历史。
3. 按 `self_id + message_id` 幂等写入 `message` 表。

## POST /api/v1/history/group/sync

请求：

```json
{
  "group_id": "987654321",
  "count": 20
}
```

流程：

1. 调用 `get_login_info` 获取 `self_id`。
2. 调用 `get_group_msg_history` 获取最近 N 条群聊历史。
3. 按 `self_id + message_id` 幂等写入 `message` 表。

同步接口统一返回：

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "synced_count": 20
  }
}
```
