基于 Go 实现的电化学储能电站 BMS 与 PCS 联控平台项目，一款后端 Web 服务，完成电池簇 BMS 状态、PCS 并离网切换、温控降额、均衡充电、并网限额、消防联动与运行审计的联控管理。

## 运行

项目使用 Go 1.23，依赖 `github.com/go-chi/chi/v5` 与 `github.com/google/uuid`，离线构建使用 vendor 目录。

```sh
go build -mod=vendor -o batterystore ./cmd/batterystore
./batterystore -addr :8080 -web-dir web -data-dir data
```

## 页面

- `/racks` 电池簇列表
- `/pcs` PCS 状态
- `/power` 并网功率与配额
- `/alarms` 运行告警与审计

## 测试

```sh
go test -mod=vendor ./...
go vet -mod=vendor ./...
```
