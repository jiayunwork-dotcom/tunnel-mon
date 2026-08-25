# tunnel-mon — Go 隧道施工多传感器监测与告警 HTTP 服务

tunnel-mon 是隧道施工监测命令行工具：多传感器读数对阈值分级（normal / warning / alarm）、连续上升趋势检测、append-only 历史日志与阈值变更可重放 replay。

## 构建 / 运行 / 测试

```text
go build ./...
go run . check -monitoring data/readings.csv -thresholds data/thresholds.csv -format text
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
