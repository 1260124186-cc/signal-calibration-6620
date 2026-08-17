# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.23，当前 Docker 验证平台为 `linux/arm64`，容器内工具链为 `go1.23.12`。

```bash
docker build -f benzhi.Dockerfile -t go-signal-calibration__004-bug:20260817 .
```

## 环境构建与编译

镜像构建成功，容器内执行 `go build ./...` 成功。

## 故障触发步骤

```bash
docker run --rm go-signal-calibration__004-bug:20260817 sh -c 'go test -race ./... -run TestConcurrentCalibrationAccounting -count=20'
```

## 实际错误输出

```text
WARNING: DATA RACE
--- FAIL: TestConcurrentCalibrationAccounting (0.11s)
    testing.go:1399: race detected during execution of test
FAIL
FAIL    github.com/example/signal-calibration/internal
FAIL
```

## 期望行为

并行标定、统计读取和最近结果读取应能同时执行，且 `-race` 不应报告数据竞争。
