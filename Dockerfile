# Build the manager binary
#FROM ccr.ccs.tencentyun.com/oldcc/golang:1.19.5-buster as builder
#
#WORKDIR /workspace
#
#COPY ./ ./
## Build
#ARG TARGETARCH
#ARG TARGETOS
#
#ARG BUILD_TIME
#ARG COMMIT_ID
#ARG VERSION
#
#RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
#    go build  \
#    -ldflags="-s -w \
#              -X main.gitCommitId=${COMMIT_ID}  \
#              -X main.architecture=${TARGETOS}/${TARGETARCH} \
#              -X main.buildTime=${BUILD_TIME} \
#              -X main.version=${VERSION}" \
#    -o manager .

FROM registry.cn-hangzhou.aliyuncs.com/bocloud/busybox:1.35
ARG TARGETARCH

WORKDIR /
COPY bin/manager-${TARGETARCH} ./manager
COPY bin/bkeagent* ./
COPY hack/bkeagent.service.tmpl ./
ENTRYPOINT ["/manager"]