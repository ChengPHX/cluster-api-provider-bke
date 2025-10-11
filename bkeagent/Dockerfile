# syntax=docker/dockerfile:latest

FROM --platform=$BUILDPLATFORM golang:1.24 AS build

ARG COMMIT=222222
ARG VERSION=latest
ARG SOURCE_DATE_EPOCH
ARG TARGETARCH
ARG TARGETOS
ARG GIT_USERNAME=xuyouhong
ARG GIT_TOKEN=jg2jQTVrKVmA3oEgDJn1tyyL

# 设置私有仓库认证（带错误处理）
RUN git config --global url."https://${GIT_USERNAME}:${GIT_TOKEN}@gitcode.com/".insteadof "https://gitcode.com/" && \
    go env -w GOPRIVATE=gitcode.com,gopkg.openfuyao.cn

# 验证网络连接
RUN apt-get update && apt-get install -y curl && \
    echo "Testing gitcode.com access..." && \
    curl -I -u "${GIT_USERNAME}:${GIT_TOKEN}" https://gitcode.com/openFuyao/bkecommon.git || echo "Pre-check completed"

WORKDIR /src

# 分层构建优化
COPY go.mod go.sum ./

# 带重试机制的依赖下载
RUN for i in 1 2 3 4 5; do \
        echo "Download attempt $i..." && \
        go mod download && \
        echo "Download successful" && \
        break; \
    done || \
    (echo "All download attempts failed" && exit 1)

COPY . .

ENV GOLDFLAGS="-w -s \
    -X gopkg.openfuyao.cn/bkeagent/version.GitCommitID=$COMMIT \
    -X gopkg.openfuyao.cn/bkeagent/version.Version=$VERSION \
    -X gopkg.openfuyao.cn/bkeagent/version.Architecture=$TARGETARCH \
    -X gopkg.openfuyao.cn/bkeagent/version.BuildTime=$SOURCE_DATE_EPOCH"

# 静态编译
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -ldflags "${GOLDFLAGS}" -o /go/bin/app ./

FROM scratch AS release
COPY --link --from=build --chmod=555 /go/bin/app ./bkeagent
ENTRYPOINT ["/bkeagent"]