#!/usr/bin/env bash
set -euo pipefail

OUT_DIR="${1:-./tmp_ui_dump}"
mkdir -p "$OUT_DIR"

if ! command -v adb >/dev/null 2>&1; then
  echo "ERROR: adb not found. Please install Android SDK platform-tools or export PATH=\$HOME/Library/Android/sdk/platform-tools:\$PATH"
  exit 1
fi

echo "==> Checking connected Android devices..."
adb devices

VER=$(adb shell getprop ro.build.version.release | tr -d '\r')
WECOM=$(adb shell dumpsys package com.tencent.wework | grep -m1 versionName | tr -d '\r' || true)
echo "==> Android version: $VER | WeCom: ${WECOM:-not_detected}"

echo "==> Dumping UI hierarchy XML..."
adb shell uiautomator dump /sdcard/dockbridge_ui.xml
adb pull /sdcard/dockbridge_ui.xml "$OUT_DIR/wecom_ui.xml"

echo "==> Capturing screen..."
adb exec-out screencap -p > "$OUT_DIR/wecom_screen.png"

echo "==> Done! Saved:"
ls -lh "$OUT_DIR/wecom_ui.xml" "$OUT_DIR/wecom_screen.png"
