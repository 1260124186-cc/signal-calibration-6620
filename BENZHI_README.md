# signal-calibration-6620 Docker 交付说明

## 项目概览
- Signal Calibration Service is a small Go HTTP service used by laboratory
- Go module: `github.com/example/signal-calibration`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/calibrationd
```

## Docker 构建

```bash
./build_benzhi_docker.sh signal-calibration-6620-benzhi linux/amd64
docker run --rm -it signal-calibration-6620-benzhi bash
```

## 环境

- 基础镜像: `golang:1.23`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `100`, `101`, `8080`
