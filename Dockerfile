# 多阶段构建 Go 应用
FROM docker.1ms.run/library/golang:1.21-alpine AS builder

# 安装必要的构建工具
RUN apk add --no-cache git ca-certificates

# 设置工作目录
WORKDIR /app

# 复制 go.mod 文件
COPY go.mod ./

# 下载依赖（如果没有 go.sum 也能工作）
RUN if [ -f go.sum ]; then go mod download; else echo "No go.sum, skipping download"; fi

# 复制源代码
COPY . .

# 编译 Go 应用（禁用 CGO 和 VCS）
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -o demo .

# 使用 Alpine 基础镜像
FROM docker.1ms.run/library/alpine:latest

# 安装 CA 证书（用于 HTTPS 请求）
RUN apk --no-cache add ca-certificates

# 设置工作目录
WORKDIR /root/

# 从构建阶段复制编译好的二进制文件
COPY --from=builder /app/demo .

# 暴露端口
EXPOSE 8080

# 启动应用
CMD ["./demo"]
