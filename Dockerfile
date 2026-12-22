ARG VERSION=dev
ARG BUILD_TIME=unknown
ARG GIT_COMMIT=unknown

FROM node:20-alpine AS frontend-builder
WORKDIR /app/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS backend-builder
ARG VERSION
ARG BUILD_TIME
ARG GIT_COMMIT
# Go 模块代理：默认官方 proxy.golang.org 在部分网络环境会超时，可用 --build-arg 换成可达镜像。
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}
# CGO（mattn/go-sqlite3）需要 C 编译器与 musl 头文件；git 供 GOPROXY 不可用时的 VCS 回退
RUN apk add --no-cache gcc musl-dev git
WORKDIR /app/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
# 输出必须避开 server/contract/ —— 那是业务源码目录。
# 写 -o contract 时 Go 会把二进制落成 server/contract/server，
# 后面 COPY /app/server/contract 拷到的是源码目录，镜像里就没有可执行文件，
# 启动直接报 exec: "./contract": stat ./contract: no such file or directory。
RUN CGO_ENABLED=1 GOOS=linux go build \
	  -ldflags "-X smallgo/server/version.Version=${VERSION} -X smallgo/server/version.BuildTime=${BUILD_TIME} -X smallgo/server/version.GitCommit=${GIT_COMMIT} -X smallgo/server/version.AppName=contract" \
	  -o /app/contract .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
RUN adduser -D -u 1000 appuser
WORKDIR /app
COPY --from=backend-builder /app/contract ./contract
COPY --from=frontend-builder /app/web/dist ./static/dist
RUN mkdir -p /app/data && chown -R appuser:appuser /app
USER appuser
EXPOSE 8911
VOLUME ["/app/data"]
HEALTHCHECK --interval=30s --timeout=3s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8911/api/version || exit 1
ENTRYPOINT ["./contract"]
CMD ["-data-dir", "/app/data", "-web-dir", "./static/dist"]
