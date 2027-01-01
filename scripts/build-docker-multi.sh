#!/bin/bash
set -euo pipefail

# 多平台（linux/amd64 + linux/arm64）合并 manifest 的镜像，两种产物：
#   默认        —— 本地 OCI 归档 release/<VERSION>/techfunway-contract-<VERSION>-docker-multiarch.oci.tar
#   PUSH=1      —— 同一份合并 manifest 推到 Docker Hub（techfunways/contract 的
#                 :v<版本> 与 :latest），需先 docker login 且账号能写该命名空间
#   SKIP_OCI=1  —— 跳过本地归档（只推送时用，不重打已随发行目录分发的归档）
# 也支持 --push 作为 PUSH=1 的等价参数。两个开关都不开时与历史行为完全一致：
# 只导出本地归档，不碰任何远端（未经用户确认不推送）。

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

PUSH="${PUSH:-0}"
SKIP_OCI="${SKIP_OCI:-0}"
for arg in "$@"; do
  [ "$arg" = "--push" ] && PUSH=1
done

IMAGE="techfunways/contract"
VERSION="$(cat VERSION | tr -d '\n')"
# VERSION 文件本身带 v 前缀（如 v0.2.1），而镜像版本 tag 的口径是 v<版本>；
# 这里归一成恰好一个 v。2026-10-11 发版实测：直接写 v${VERSION} 会打出
# techfunways/contract:vv0.2.1，多了一层 v。
VERSION_TAG="${VERSION}"
case "${VERSION_TAG}" in
  v*) ;;
  *) VERSION_TAG="v${VERSION_TAG}" ;;
esac
BUILD_TIME="$(date +%Y-%m-%dT%H:%M:%S)"
GIT_COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")"
OUTPUT_DIR="release/${VERSION}"
OUTPUT_FILE="${OUTPUT_DIR}/techfunway-contract-${VERSION}-docker-multiarch.oci.tar"

if ! command -v docker >/dev/null 2>&1; then
  echo "Error: Docker is required to build the multi-platform image."
  exit 1
fi

# 用 daemon 内置 buildkit（builder 名叫 default）出 OCI 归档。这个 builder 只属于
# `default` context：机器上装了 OrbStack / colima 之类并把它设成当前 context 时，
# buildx 就在当前 context 里找 builder，报
#   ERROR: use `docker --context=default buildx` to switch to context "default"
# 于是显式把 docker 命令钉到 default context（它通常也指向同一个 daemon socket）。
# 2027-01-01 合同管家发版实测踩到。
DOCKER="docker"
if [ "$(docker context show 2>/dev/null || true)" != "default" ] && docker --context default version >/dev/null 2>&1; then
  DOCKER="docker --context default"
fi

mkdir -p "$OUTPUT_DIR"
if [ "${SKIP_OCI}" != "1" ]; then
  rm -f "$OUTPUT_FILE"
fi

# 先用 daemon（其拉取走 daemon 代理配置）把两架构的基础镜像内容全部物化到
# 本地：buildkit 的 blob/token 请求不走代理，网络上 Docker Hub 直连被污染时
# 会取不到内容导致整个 solve 失败；内容齐了 kit 就只用本地，不再要 token。
# 网络畅通的机器上这一步等价于预热，无副作用。
echo "Materializing base images for linux/amd64 + linux/arm64..."
for ARCH in amd64 arm64; do
  for BASE_IMAGE in node:20-alpine golang:1.26-alpine alpine:3.20; do
    $DOCKER run --platform "linux/${ARCH}" --rm "${BASE_IMAGE}" true >/dev/null 2>&1 \
      || $DOCKER pull --platform "linux/${ARCH}" "${BASE_IMAGE}" >/dev/null
  done
done

# 用默认 builder（daemon 内置 buildkit）直接导出 OCI 归档：
# 一个归档同时携带两种架构的合并 manifest。
if [ "${SKIP_OCI}" != "1" ]; then
  echo "Building ${IMAGE}:${VERSION_TAG} for linux/amd64,linux/arm64..."
  echo "Writing local OCI image archive (no registry push): ${OUTPUT_FILE}"
  $DOCKER buildx build \
    --builder default \
    --platform linux/amd64,linux/arm64 \
    --build-arg "VERSION=${VERSION}" \
    --build-arg "BUILD_TIME=${BUILD_TIME}" \
    --build-arg "GIT_COMMIT=${GIT_COMMIT}" \
    -t "${IMAGE}:${VERSION_TAG}" \
    -t "${IMAGE}:latest" \
    --output "type=oci,dest=${OUTPUT_FILE}" \
    .
  echo "Multi-platform OCI image archive completed: ${OUTPUT_FILE}"
  echo "Load it on a target with: docker load -i ${OUTPUT_FILE}"
fi

# PUSH=1：把同一份 amd64+arm64 合并 manifest 推到 Docker Hub
if [ "${PUSH}" = "1" ]; then
  echo "Pushing ${IMAGE}:${VERSION_TAG} and ${IMAGE}:latest (linux/amd64 + linux/arm64)..."
  $DOCKER buildx build \
    --builder default \
    --platform linux/amd64,linux/arm64 \
    --build-arg "VERSION=${VERSION}" \
    --build-arg "BUILD_TIME=${BUILD_TIME}" \
    --build-arg "GIT_COMMIT=${GIT_COMMIT}" \
    -t "${IMAGE}:${VERSION_TAG}" \
    -t "${IMAGE}:latest" \
    --push \
    .
  echo "Pushed to Docker Hub: ${IMAGE}:${VERSION_TAG} / ${IMAGE}:latest"
fi
