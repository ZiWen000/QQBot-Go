# API 说明

## 接收 OneBot 事件

`POST /api/v1/onebot/events`

请求体为 NapCat 推送的原始 OneBot JSON 事件。

成功入库响应：

```json
{
  "code": 0,
  "msg": "success"
}
```

非 `message` 事件响应：

```json
{
  "code": 0,
  "msg": "ignored"
}
```

## 第一阶段支持字段

- `time`
- `self_id`
- `post_type`
- `message_type`
- `sub_type`
- `message_id`
- `group_id`
- `user_id`
- `raw_message`
- `message`
- `sender`

第一阶段使用 `raw_message` 作为 `message_text`，`message` 字段暂时用 `interface{}` 接收，后续再扩展 OneBot message segment 解析。
