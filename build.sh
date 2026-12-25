#!/bin/bash

set -e

run_step() {
  local step_name="$1"
  shift

  echo "running: ${step_name}..."

  if "$@"; then
    echo "success: ${step_name} 성공"
  else
    echo "warning: ${step_name} 실패" >&2
    exit 1
  fi
}

ROOT_DIR="$(pwd)"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "$STAGE_DIR"' EXIT

run_ssg() {
  if [ "$1" = "production" ]; then
    (cd "$STAGE_DIR" && APP_ENV=production ./ssg)
  else
    (cd "$STAGE_DIR" && ./ssg)
  fi
}

echo "-- 빌드 시작 --"

mkdir -p "$STAGE_DIR/public"

run_step "sass 컴파일" pnpm sass "layout/styles:$STAGE_DIR/public/styles" --style=compressed

run_step "esbuild 컴파일" pnpm esbuild layout/js/main.ts --bundle --outfile="$STAGE_DIR/public/js/main.js" --minify --target=es2017

run_step ".nojekyll 파일 생성" touch "$STAGE_DIR/public/.nojekyll"

run_step "robots.txt 파일 복사" cp layout/robots.txt "$STAGE_DIR/public/robots.txt"

if [ -d assets ]; then
  run_step "assets 디렉토리 복사" cp -r assets/ "$STAGE_DIR/public/assets"
fi

run_step "favicons 디렉토리 복사" cp -r layout/favicons "$STAGE_DIR/public/favicons"

ln -s "$ROOT_DIR/content" "$STAGE_DIR/content"
ln -s "$ROOT_DIR/layout" "$STAGE_DIR/layout"

run_step "go 바이너리 빌드" go build -o "$STAGE_DIR/ssg" .

if [ "$1" = "production" ]; then
  run_step "프로덕션 모드로 go 실행" run_ssg production
else
  run_step "개발 모드로 go 실행" run_ssg
fi

mkdir -p public
run_step "public 디렉토리 동기화" rsync -rc --delete "$STAGE_DIR/public/" public/

echo "-- 빌드 완료 --"
