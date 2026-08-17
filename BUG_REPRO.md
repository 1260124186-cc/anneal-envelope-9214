# 修复前故障复现（Docker）

## 项目与标准命令

Anneal Envelope 是一个 Go 1.23 退火曲线评估服务。容器内使用以下命令验证失败原因是否能够被调用方可靠识别：

```bash
go test ./... -run TestFailureChainRetainsThermalCauses -count=1
```

## 环境构建与编译

当前验证平台为 `linux/arm64`。在项目根目录执行：

```bash
docker build -f benzhi.Dockerfile -t go-anneal-envelope__001-bug:20260817 .
docker run --rm go-anneal-envelope__001-bug:20260817 go build ./...
```

镜像构建成功，容器内 `go build ./...` 也成功。

## 故障触发步骤

执行：

```bash
docker run --rm go-anneal-envelope__001-bug:20260817 go test ./... -run TestFailureChainRetainsThermalCauses -count=1
```

## 实际错误输出

```text
?   	github.com/example/anneal-envelope/cmd/annealenveloped	[no test files]
?   	github.com/example/anneal-envelope/internal/audit	[no test files]
?   	github.com/example/anneal-envelope/internal/domain	[no test files]
?   	github.com/example/anneal-envelope/internal/evaluator	[no test files]
?   	github.com/example/anneal-envelope/internal/profile	[no test files]
?   	github.com/example/anneal-envelope/internal/recipe	[no test files]
ok  	github.com/example/anneal-envelope/internal/httpapi	0.002s [no tests to run]
--- FAIL: TestFailureChainRetainsThermalCauses (0.00s)
    --- FAIL: TestFailureChainRetainsThermalCauses/unknown_alloy (0.00s)
        service_test.go:88: errors.Is(assess anneal profile: resolve recipe "cu": unknown alloy recipe, unknown alloy recipe) = false
    --- FAIL: TestFailureChainRetainsThermalCauses/invalid_sequence (0.00s)
        service_test.go:88: errors.Is(assess anneal profile: normalize profile points: invalid anneal profile, invalid anneal profile) = false
    --- FAIL: TestFailureChainRetainsThermalCauses/thermal_jump (0.00s)
        service_test.go:88: errors.Is(assess anneal profile: evaluate ramp at minute 5: thermal ramp exceeds recipe limit, thermal ramp exceeds recipe limit) = false
    --- FAIL: TestFailureChainRetainsThermalCauses/excessive_peak (0.00s)
        service_test.go:88: errors.Is(assess anneal profile: evaluate peak 990.0: profile peak exceeds recipe limit, profile peak exceeds recipe limit) = false
FAIL
FAIL	github.com/example/anneal-envelope/internal/service	0.001s
FAIL
```

## 期望行为

未知合金、非法点序列、升温过快和峰值过高等不同失败条件应保持可识别的错误类别，使上游调用方能够稳定区分响应类型。
