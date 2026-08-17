# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.23，当前 Docker 验证平台为 `linux/arm64`，容器内工具链为 `go1.23.12`。

```bash
docker build -f benzhi.Dockerfile -t go-signal-calibration__002-bug:20260817 .
```

## 环境构建与编译

镜像构建成功，容器内执行 `go build ./...` 成功。

## 故障触发步骤

```bash
docker run --rm go-signal-calibration__002-bug:20260817 sh -c 'go test ./... -run TestCalibrationErrorsKeepSentinelIdentity -count=20'
```

## 实际错误输出

```text
--- FAIL: TestCalibrationErrorsKeepSentinelIdentity (0.00s)
    error_contract_test.go:23: Resolve() error = resolve profile for channel "missing": calibration profile not found, want ErrProfileNotFound in chain
FAIL
FAIL    github.com/example/signal-calibration/internal
FAIL
```

## 期望行为

上层调用方应能按错误类型区分缺失配置、标签不完整和重复提交。
