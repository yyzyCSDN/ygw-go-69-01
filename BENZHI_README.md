基于 Go 实现的港口堆场自动化轨道吊调度系统项目，一款港口设备调度服务，完成贝位任务分配、箱位盘点、防撞互锁、司机接管与大车定位校准。

# YardCraneDispatch

YardCraneDispatch 管理集装箱堆场内的轨道吊作业：中控登记提箱与收箱任务，
按箱位与吊机状态分配任务，轨道吊沿固定轨道移动到目标贝位取放箱；同轨道
相邻轨道吊由防撞模块保持安全距离；司机可临时接管轨道吊；大车定位通过
校准序列维护精确停位。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/server -addr 127.0.0.1:8091 -dir ./data
```

启动后访问 http://127.0.0.1:8091/ 打开调度控制台页面。

## HTTP 接口

- `POST /api/v1/tasks` 登记作业任务
- `POST /api/v1/allocate` 触发一次任务分配
- `POST /api/v1/bays/relocate` 箱区贝位调整
- `POST /api/v1/inventory/writeback` 箱位盘点结果回写
- `POST /api/v1/cranes/move` 下发轨道吊移动指令
- `POST /api/v1/handover/takeover` 司机接管轨道吊
- `POST /api/v1/handover/release` 司机交还轨道吊
- `POST /api/v1/pos/calibrate` 大车定位校准回写
- `GET /api/v1/status` 调度运行状态
- `GET /healthz` 健康检查

## 存储布局

数据目录包含 `tasks.json`、`bays.json`、`snapshot.snap`，服务重启时从
最近快照恢复任务与箱位状态。
