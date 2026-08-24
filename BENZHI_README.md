# roastcraft-batch-lab-yq

基于 Go 实现的烘焙批次质量追踪与风味校准工作台 Web 项目，一款Web 应用，这是一个面向小型咖啡烘焙工作室的全栈工艺质量系统，它把生豆批次、烘焙过程节点、休息期、杯测意见、缺陷标签、质量决策和烘焙曲线版本连接起来，帮助烘焙师解释每一批咖啡为什么合格、返工或需要复测。

项目源代码、依赖描述和评测专用 Docker 文件共同构成自包含任务；不依赖本机预编译二进制。

## 标准构建、运行和测试命令

```bash
go build ./...
go run ./cmd/server
go test ./...
```

## 前端标准命令

```bash
cd web
npm install
npm run build
```
## 评测容器

评测专用 Dockerfile 为 `benzhi.Dockerfile`，构建脚本为 `build_benzhi_docker.sh`。

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh my-go-task linux/arm64
./build_benzhi_docker.sh my-go-task linux/amd64
docker run -it my-go-task:latest
```
