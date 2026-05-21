# NapCat 接入说明

第一阶段推荐先用 curl 验证 Go 服务，再配置 NapCat HTTP 上报。

## 上报地址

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

## 验证顺序

1. 使用 README 中的 curl 命令模拟群聊和私聊事件。
2. 查询 MySQL `message` 表，确认消息已入库。
3. 重复发送同一条 `self_id + message_id`，确认不会重复入库。
4. 配置 NapCat HTTP 上报地址。
5. 在 Bot 所在群聊或私聊中发送真实消息验证。
