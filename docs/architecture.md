# 架构说明

当前版本采用企业级单体分层架构，同时支持 NapCat OneBot HTTP API 主动调用、HTTP 事件上报、消息入库和 AI 自动回复。不实现 WebSocket、后台管理或插件系统。

## 调用链路

1. 用户在 NapCat 中扫码登录自己的 QQ 账号。
2. Go 服务通过 `NapCat.BaseURL` 调用 OneBot HTTP API。
3. `/api/v1/onebot/login-info` 调用 `get_login_info`。
4. `/api/v1/onebot/friends` 调用 `get_friend_list`。
5. `/api/v1/onebot/groups` 调用 `get_group_list`。
6. `/api/v1/history/friend/sync` 调用 `get_login_info` 和 `get_friend_msg_history`，写入 MySQL。
7. `/api/v1/history/group/sync` 调用 `get_login_info` 和 `get_group_msg_history`，写入 MySQL。
8. NapCat 将消息事件 POST 到 `/api/v1/onebot/events`。
9. 服务幂等入库后执行回复模式、白名单、`@Bot` 和 Redis 限流判断。
10. 服务读取 MySQL 最近上下文，调用 OpenAI-compatible API。
11. 私聊调用 `send_private_msg`；群聊调用 `send_group_msg` 并 `@` 触发者。
12. AI 调用、Bot 回复和模式变更分别写入审计表。

## 分层职责

- `handler`：HTTP 入口，解析请求，调用 logic，返回响应。
- `logic`：参数校验、调用 service 或 onebot client、组装统一响应。
- `service`：历史消息同步、事件入库和模式控制业务编排。
- `repository`：封装 GORM 数据库操作和幂等插入。
- `entity`：数据库表映射。
- `onebot`：NapCat OneBot HTTP API 客户端和接口封装。
- `bot`：回复模式、白名单、限流和回复调度。
- `llm`：AI 客户端接口、OpenAI-compatible 实现和提示词构造。
- `svc`：依赖初始化和注入。
