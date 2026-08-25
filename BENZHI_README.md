# exhibit-pulse__001 Docker 交付说明

基于 Go 实现的博物馆展陈协调 API 服务，基于 Go 实现的博物馆展陈协调服务，管理展品状态、展厅环境和轮换计划发布。

## 项目概览
- Exhibit Pulse 是一个面向博物馆展陈团队的 Go 后端服务，用于维护展品目录、展厅条件和展陈轮换计划。策展人可以登记展品与展厅，编排轮换计划，组织同行复核，并在现场完成安装确认。
- Go module: `example.com/exhibit-pulse`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/exhibit-pulse
```

## Docker 构建

```bash
./build_benzhi_docker.sh exhibit-pulse__001-benzhi linux/amd64
docker run --rm -it exhibit-pulse__001-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8080`, `18085`
