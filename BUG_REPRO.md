# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.23，当前 Docker 验证平台为 `linux/arm64`，容器内工具链为 `go1.23.12`。

```bash
docker build -f benzhi.Dockerfile -t go-signal-calibration__001-bug:20260817 .
```

## 环境构建与编译

镜像构建成功，容器内执行 `go build ./...` 成功。

## 故障触发步骤

```bash
docker run --rm go-signal-calibration__001-bug:20260817 sh -c 'go test ./... -run TestCancelledCalibrationStagesStopBeforeWork -count=20'
```

## 实际错误输出

```text
--- FAIL: TestCancelledCalibrationStagesStopBeforeWork (0.00s)
    context_contract_test.go:25: Resolve() error = <nil>, want context.Canceled
FAIL
FAIL    github.com/example/signal-calibration/internal
FAIL
```

## 期望行为

已经取消的标定请求不应继续产生正常结论，调用方应收到取消结果。
