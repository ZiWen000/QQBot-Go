# 架构说明

第一阶段只实现 NapCat OneBot HTTP API 主动调用和历史消息入库，不实现大模型回复、Bot 自动回复、WebSocket、后台管理或插件系统。

## 调用链路

1. 用户在 NapCat 中扫码登录自己的 QQ 账号。
2. Go 服务通过 `NapCat.BaseURL` 调用 OneBot HTTP API。
3. `/api/v1/onebot/login-info` 调用 `get_login_info`。
4. `/api/v1/onebot/friends` 调用 `get_friend_list`。
5. `/api/v1/onebot/groups` 调用 `get_group_list`。
6. `/api/v1/history/friend/sync` 调用 `get_login_info` 和 `get_friend_msg_history`，写入 MySQL。
7. `/api/v1/history/group/sync` 调用 `get_login_info` 和 `get_group_msg_history`，写入 MySQL。

## 分层职责

- `handler`：HTTP 入口，解析请求，调用 logic，返回响应。
- `logic`：参数校验、调用 service 或 onebot client、组装统一响应。
- `service`：历史消息同步业务编排。
- `repository`：封装 GORM 数据库操作和幂等插入。
- `entity`：数据库表映射。
- `onebot`：NapCat OneBot HTTP API 客户端和接口封装。
- `svc`：依赖初始化和注入。
