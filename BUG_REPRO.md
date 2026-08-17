# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.23，当前 Docker 验证平台为 `linux/arm64`，容器内工具链为 `go1.23.12`。

```bash
docker build -f benzhi.Dockerfile -t go-signal-calibration__003-bug:20260817 .
```

## 环境构建与编译

镜像构建成功，容器内执行 `go build ./...` 成功。

## 故障触发步骤

```bash
docker run --rm go-signal-calibration__003-bug:20260817 sh -c 'go test ./... -run TestCalibrationBoundariesOwnLabelSlices -count=20'
```

## 实际错误输出

```text
--- FAIL: TestCalibrationBoundariesOwnLabelSlices (0.00s)
    slice_contract_test.go:29: resolved labels = [wet dry], want catalog-owned copy
FAIL
FAIL    github.com/example/signal-calibration/internal
FAIL
```

## 期望行为

读取、结果和历史记录中的标签应保持提交时的值，不应被调用方随后复用的切片修改。
