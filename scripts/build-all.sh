#!/bin/bash
set -e

# 全平台编译打包——产物格式对齐家族 release/<VERSION>/ 发行目录规范：
#   techfunway-contract-<VERSION>-{linux,macos}-{amd64,arm64}.tar.gz
#   techfunway-contract-<VERSION>-windows-amd64.zip
#   techfunway-contract_<VERSION>_{amd64,arm64}.fpk（由 build-fnpack.sh 产出）
#   docker-compose.yml（镜像 tag 钉死为当前版本）/ docker-compose.latest.yml
#   CHANGELOG.md / images/screenshots → screenshots/ + screenshots-<VERSION>.zip

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

APP_NAME="contract"
PACKAGE_PREFIX="techfunway-contract"
VERSION=$(cat VERSION | tr -d '\n')
BUILD_TIME=$(date +%Y-%m-%dT%H:%M:%S)
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS="-X smallgo/server/version.Version=${VERSION} -X smallgo/server/version.BuildTime=${BUILD_TIME} -X smallgo/server/version.GitCommit=${GIT_COMMIT} -X smallgo/server/version.AppName=${APP_NAME}"

echo "Building frontend..."
cd web && npm ci && npm run build && cd ..

echo "Copying frontend..."
rm -rf server/static/dist
# server/static 在全新检出上并不存在（整体不入库，只有构建会生成它），不先建
# 目录 cp 会把整个发行链打断：目标父目录不存在时报「No such file directory」。
mkdir -p server/static
cp -r web/dist server/static/dist

BUILD_DIR="release/${VERSION}"
rm -rf ${BUILD_DIR}
mkdir -p ${BUILD_DIR}

PLATFORMS=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
  "windows/amd64"
)

for PLATFORM in "${PLATFORMS[@]}"; do
  IFS="/" read -r GOOS GOARCH <<< "$PLATFORM"
  # 产物文件名里的系统名：Go 的 GOOS 叫 darwin，但用户只认 macos，
  # 产物一律写成 macos（2026-12-02 用户定调，全部应用统一）。
  LABEL="${GOOS/darwin/macos}"
  OUTPUT_NAME="${PACKAGE_PREFIX}-${VERSION}-${LABEL}-${GOARCH}"

  echo "Building ${OUTPUT_NAME}..."

  if [ "$GOOS" = "linux" ]; then
    # 本机 zig cc 交叉编译，**不再用 Docker 编译 Go**（2026-12-06 用户定调）：
    # Apple Silicon 上 docker --platform linux/amd64 走 QEMU，go build 会随机 SIGSEGV。
    # Docker 只用于镜像构建（build-docker*）。
    if [ -z "${ZIG:-}" ]; then
      for cand in "$ROOT_DIR"/../tmp/tools/zig-*/zig "$HOME/tools/zig/zig" "$(command -v zig 2>/dev/null || true)"; do
        if [ -x "$cand" ]; then ZIG="$cand"; break; fi
      done
    fi
    if [ -z "${ZIG:-}" ] || [ ! -x "$ZIG" ]; then
      echo "错误：未找到 zig（brew install zig，或设 ZIG=/path/to/zig）" >&2
      exit 1
    fi
    export GOCACHE="${GOCACHE:-$ROOT_DIR/../tmp/tools/go-build-cache}"
    export ZIG_GLOBAL_CACHE_DIR="${ZIG_GLOBAL_CACHE_DIR:-$ROOT_DIR/../tmp/tools/zig-cache}"
    export ZIG_LOCAL_CACHE_DIR="${ZIG_LOCAL_CACHE_DIR:-$ROOT_DIR/../tmp/tools/zig-cache-local}"
    mkdir -p "$GOCACHE" "$ZIG_GLOBAL_CACHE_DIR" "$ZIG_LOCAL_CACHE_DIR"
    case "$GOARCH" in
      amd64) ZIG_TARGET="x86_64-linux-musl" ;;
      arm64) ZIG_TARGET="aarch64-linux-musl" ;;
      *) echo "错误：不支持的 Linux 架构：$GOARCH" >&2; exit 1 ;;
    esac
    ( cd "$ROOT_DIR/server" && \
      CGO_ENABLED=1 GOOS=linux GOARCH="$GOARCH" CC="$ZIG cc -target $ZIG_TARGET" \
        go build -ldflags "${LDFLAGS} -extldflags -static" -o "${APP_NAME}-linux-${GOARCH}" . )
    cd "$ROOT_DIR"
    mv "server/${APP_NAME}-linux-${GOARCH}" "server/${OUTPUT_NAME}"
  elif [ "$GOOS" = "windows" ]; then
    # Windows 也必须开 CGO：SQLite 驱动是 mattn/go-sqlite3，没有纯 Go 实现。交叉编译
    # 时 CGO_ENABLED 默认是 0，编出来的是官方 stub——程序能启动，一碰数据库就报
    # "go-sqlite3 requires cgo to work"。改用 mingw-w64 编真正的 CGO 二进制。
    if ! command -v x86_64-w64-mingw32-gcc >/dev/null 2>&1; then
      echo "错误：未找到 x86_64-w64-mingw32-gcc，请先安装：brew install mingw-w64"
      exit 1
    fi
    cd server
    CGO_ENABLED=1 GOOS=$GOOS GOARCH=$GOARCH CC=x86_64-w64-mingw32-gcc \
      go build -ldflags "${LDFLAGS} -extldflags -static" -o ${OUTPUT_NAME}.exe .
    cd "$ROOT_DIR"
  else
    cd server
    CGO_ENABLED=1 GOOS=$GOOS GOARCH=$GOARCH go build -ldflags "${LDFLAGS}" -o ${OUTPUT_NAME} .
    cd "$ROOT_DIR"
  fi

  mkdir -p ${BUILD_DIR}/${OUTPUT_NAME}

  # 包内可执行文件统一叫 contract / contract.exe，前端静态资源放 www/
  if [ "$GOOS" = "windows" ]; then
    cp server/${OUTPUT_NAME}.exe ${BUILD_DIR}/${OUTPUT_NAME}/contract.exe
    rm server/${OUTPUT_NAME}.exe
    # Windows 用户不熟悉命令行：包内带上交互式配置与启停脚本（app-setup 规范）。
    if [ -d scripts/windows ]; then
      cp scripts/windows/启动.bat scripts/windows/setup.bat scripts/windows/停止.bat scripts/windows/使用说明.txt "${BUILD_DIR}/${OUTPUT_NAME}/"
      # bat 必须 CRLF，否则 Windows 下 rem 注释与换行会串行。
      python3 - "${BUILD_DIR}/${OUTPUT_NAME}" <<'PY'
from pathlib import Path
import sys
for name in ['启动.bat', 'setup.bat', '停止.bat']:
    p = Path(sys.argv[1]) / name
    data = p.read_bytes().replace(b'\r\n', b'\n').replace(b'\n', b'\r\n')
    p.write_bytes(data)
PY
    fi
  else
    cp server/${OUTPUT_NAME} ${BUILD_DIR}/${OUTPUT_NAME}/contract
    rm server/${OUTPUT_NAME}
    if [ -d scripts/unix ]; then
      cp scripts/unix/*.sh "${BUILD_DIR}/${OUTPUT_NAME}/"
      chmod +x "${BUILD_DIR}/${OUTPUT_NAME}"/*.sh
    fi
  fi

  cp -r server/static/dist ${BUILD_DIR}/${OUTPUT_NAME}/www

  cd "${ROOT_DIR}/${BUILD_DIR}"
  if [ "$GOOS" = "windows" ]; then
    # 中文文件名（启动.bat / 使用说明.txt）必须带 UTF-8 标志位，否则 Windows
    # 资源管理器解压出来是乱码；Info-ZIP 的 zip 不置这个标志，改用 Python。
    python3 "${ROOT_DIR}/scripts/mkzip.py" . "${OUTPUT_NAME}"
  else
    COPYFILE_DISABLE=1 tar czf ${OUTPUT_NAME}.tar.gz ${OUTPUT_NAME}
  fi
  cd "$ROOT_DIR"

  rm -rf ${BUILD_DIR}/${OUTPUT_NAME}

  echo "Built ${OUTPUT_NAME}"
done

# 截图与更新日志随发行目录分发，版本目录自包含
if [ -d images/screenshots ]; then
  mkdir -p "${BUILD_DIR}/screenshots"
  cp images/screenshots/* "${BUILD_DIR}/screenshots/"
  (cd "${BUILD_DIR}" && zip -qr "screenshots-${VERSION}.zip" screenshots)
  echo "Copied screenshots and screenshots-${VERSION}.zip"
fi
[ -f CHANGELOG.md ] && cp CHANGELOG.md "${BUILD_DIR}/CHANGELOG.md"

# 部署 compose 文件随发行产物分发；版本文件中的镜像 tag 替换为当前版本，
# 拷贝到目标主机后 docker compose up -d 即可运行；latest 文件原样分发。
sed "s|techfunways/contract:latest|techfunways/contract:${VERSION}|" deploy/docker-compose.yml > "${BUILD_DIR}/docker-compose.yml"
cp deploy/docker-compose.latest.yml "${BUILD_DIR}/docker-compose.latest.yml"
echo "Copied docker-compose.yml and docker-compose.latest.yml"

# 目录说明：告诉用户每个文件是什么、哪个能装飞牛（2026-12-02 实测有用户
# 把 docker-multiarch.oci.tar 当飞牛安装包导入，报「格式错误」）。
if [ -f "${ROOT_DIR}/scripts/RELEASE-README.txt" ]; then
  cp "${ROOT_DIR}/scripts/RELEASE-README.txt" "${BUILD_DIR}/"
fi

echo "All builds completed in ${BUILD_DIR}/"
