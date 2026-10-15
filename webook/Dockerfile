# ---------- 阶段一：构建 ----------
FROM golang:1.26-alpine AS builder

WORKDIR /app

# 先复制依赖文件，利用 Docker 缓存
COPY go.mod go.sum ./
RUN go mod download

# 复制源码
COPY . .

# 编译成静态二进制，禁用 CGO
RUN CGO_ENABLED=0 GOOS=linux go build -tags k8s -ldflags="-s -w" -o webook .

# ---------- 阶段二：运行 ----------
FROM alpine:3.20

WORKDIR /app

# 时区数据（日志用得上）
RUN apk add --no-cache tzdata

# 从构建阶段复制二进制
COPY --from=builder /app/webook .

EXPOSE 8080

CMD ["./webook"]