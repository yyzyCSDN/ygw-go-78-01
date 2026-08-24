基于 Go 实现的轨道交通信号联锁系统项目，一款铁路信号安全控制服务，完成进路办理、道岔转辙、信号开放、区段占用与进路解锁管理。

# RailSignalInterlocking

RailSignalInterlocking 是车站咽喉区的联锁控制服务。值班员办理进路后，联锁机检查道岔位置、轨道区段空闲与敌对进路互斥，满足条件才转辙、锁闭并开放信号；列车占用并出清后进路自动或人工解锁。任何一步不满足都保持信号关闭。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/railx -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## HTTP 接口

- `POST /api/v1/routes` 办理进路
- `POST /api/v1/routes/{id}/cancel` 取消进路
- `GET /api/v1/routes` 查询进路状态
- `GET /api/v1/sections` 查询区段占用
- `GET /api/v1/signals` 查询信号机
- `POST /api/v1/signals/upgrade` 信号机改造并刷新敌对关系
- `POST /api/v1/emergency` 紧急关闭全部信号
- `POST /api/v1/trains/occupy` 列车占用区段
- `POST /api/v1/trains/clear` 列车出清区段
- `GET /healthz` 健康检查

## 状态机

- 进路：idle -> setting -> locked -> occupied -> clearing -> idle
- 道岔：normal -> moving -> reverse -> locked -> normal
- 区段：clear -> occupied -> locked
