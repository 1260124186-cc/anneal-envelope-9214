# anneal-envelope-9214 Docker 交付说明

## 项目概览
- Anneal Envelope is a Go HTTP service used by materials lab operators to assess whether a submitted heat-treatment curve stays inside the approved envelope for a metal alloy. It kee
- Go module: `github.com/example/anneal-envelope`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/annealenveloped
```

## Docker 构建

```bash
./build_benzhi_docker.sh anneal-envelope-9214-benzhi linux/amd64
docker run --rm -it anneal-envelope-9214-benzhi bash
```

## 环境

- 基础镜像: `golang:1.23`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `20`, `30`, `300`, `8092`
