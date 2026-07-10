# NapCat 接入说明

第一阶段使用 NapCat 暴露的 OneBot HTTP API。

## 前置条件

1. 在 NapCat 中扫码登录你自己的 QQ 账号。
2. 开启 OneBot HTTP API。
3. 确认 HTTP API 地址，例如 `http://127.0.0.1:3000`。
4. 如果启用了 access token，把 token 写入 `qqbot/etc/qqbot-api.yaml`。

## Go 服务配置

```yaml
NapCat:
  BaseURL: http://127.0.0.1:3000
  AccessToken: ""
```

`BaseURL` 是 OneBot HTTP API 地址，不是 NapCat WebUI 地址。

## 验证顺序

1. 启动 MySQL 和 Redis。
2. 启动 Go 服务。
3. 调用 `/api/v1/onebot/login-info` 确认登录态。
4. 调用 `/api/v1/onebot/friends` 和 `/api/v1/onebot/groups` 确认联系人可读取。
5. 调用历史同步接口。
6. 查询 MySQL `message` 表确认入库和幂等。
