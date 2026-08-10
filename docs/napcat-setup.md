# NapCat 接入说明

项目同时使用 NapCat 暴露的 OneBot HTTP API 和 HTTP 事件上报。

## 前置条件

1. 在 NapCat 中扫码登录你自己的 QQ 账号。
2. 开启 OneBot HTTP API。
3. 确认 HTTP API 地址，例如 `http://127.0.0.1:3000`。
4. 如果启用了 access token，把 token 写入 `etc/qqbot-api.yaml`。
5. 配置 HTTP 事件上报地址为 `http://127.0.0.1:8888/api/v1/onebot/events`。

## Go 服务配置

```yaml
NapCat:
  BaseURL: http://127.0.0.1:3000
  AccessToken: ""
```

`BaseURL` 是 OneBot HTTP API 地址，不是 NapCat WebUI 地址。

NapCat 在 Docker 内、Go 服务在宿主机时，事件上报地址使用 `http://host.docker.internal:8888/api/v1/onebot/events`。推荐使用消息段数组格式，以便稳定识别群聊 `@Bot`。

## 验证顺序

1. 启动 MySQL 和 Redis。
2. 启动 Go 服务。
3. 调用 `/api/v1/onebot/login-info` 确认登录态。
4. 调用 `/api/v1/onebot/friends` 和 `/api/v1/onebot/groups` 确认联系人可读取。
5. 调用历史同步接口。
6. 查询 MySQL `message` 表确认入库和幂等。
7. 配置 AI、白名单和环境变量，将回复模式切换为 `private`、`group_at` 或 `all`。
8. 使用白名单好友私聊，或在白名单群中 `@` 当前 QQ 账号验证回复。
