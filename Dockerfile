ARG AGENT_VERSION=1011.1
ARG AGENT_IMAGE=docker.io/xinhchen/bkeagent:$AGENT_VERSION

# 第一阶段：构建 Go 应用
FROM --platform=$BUILDPLATFORM golang:1.24 AS build

# 重新声明构建参数（每个FROM都需要重新声明）
ARG COMMIT=222222
ARG VERSION=latest
ARG SOURCE_DATE_EPOCH
ARG TARGETARCH
ARG TARGETOS

# 设置私有仓库认证
RUN git config --global url."https://xuyouhong:jg2jQTVrKVmA3oEgDJn1tyyL@gitcode.com/".insteadof "https://gitcode.com/"
RUN go env -w GOPRIVATE=gitcode.com,gopkg.openfuyao.cn

# 构建参数（使用已声明的ARG）
ENV GOLDFLAGS="-w -s \
    -X gopkg.openfuyao.cn/cluster-api-provider-bke/version.GitCommitID=$COMMIT \
    -X gopkg.openfuyao.cn/cluster-api-provider-bke/version.Version=$VERSION \
    -X gopkg.openfuyao.cn/cluster-api-provider-bke/version.Architecture=$TARGETARCH \
    -X gopkg.openfuyao.cn/cluster-api-provider-bke/version.BuildTime=$SOURCE_DATE_EPOCH"

WORKDIR /src

# 分层构建优化

COPY cluster-api-provider-bke/go.mod cluster-api-provider-bke/go.sum ./
COPY bkeagent/ /bkeagent
RUN ls /
RUN go mod download

COPY cluster-api-provider-bke/ ./
# 静态编译
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -ldflags "${GOLDFLAGS}" -o /go/bin/app ./

# 第二阶段：准备 agent (amd64)
FROM --platform=linux/amd64 $AGENT_IMAGE AS agent_linux_amd64

# 第三阶段：准备 agent (arm64)
FROM --platform=linux/arm64 $AGENT_IMAGE AS agent_linux_arm64

# 最终阶段
FROM scratch AS release

# 重新声明目标架构参数
ARG TARGETARCH

# 复制主程序
COPY --from=build --chmod=555 /go/bin/app ./manager

# 复制bkeagent
COPY --from=agent_linux_amd64 --chmod=555 /bkeagent ./bkeagent_linux_amd64
COPY --from=agent_linux_arm64 --chmod=555 /bkeagent ./bkeagent_linux_arm64

# 其他文件
COPY --link cluster-api-provider-bke/hack/bkeagent.service.tmpl ./

ENTRYPOINT ["/manager"]
