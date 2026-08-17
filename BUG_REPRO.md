# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.23，当前 Docker 验证平台为 `linux/arm64`，容器内工具链为 `go1.23.12`。

```bash
docker build -f benzhi.Dockerfile -t go-signal-calibration__005-bug:20260817 .
```

## 环境构建与编译

镜像构建成功，容器内执行 `go build ./...` 成功。

## 故障触发步骤

```bash
docker run --rm go-signal-calibration__005-bug:20260817 sh -c 'go test ./... -run TestCalibrationStagesReleaseTrackedResources -count=20'
```

## 实际错误输出

```text
--- FAIL: TestCalibrationStagesReleaseTrackedResources (0.00s)
    cleanup_contract_test.go:25: catalog active resources = 1, want 0
FAIL
FAIL    github.com/example/signal-calibration/internal
FAIL
```

## 期望行为

标定阶段无论成功、失败或取消，都应释放其占用的阶段计数，后续批次不应因遗留计数卡住。
