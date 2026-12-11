#!/usr/bin/env bash
set -euo pipefail

APK_PATH="${1:-./dist/dockbridge-v0.0.7-debug.apk}"
GATEWAY_URL="${DOCKBRIDGE_GATEWAY_URL:-ws://127.0.0.1:8787/ws/device}"
ROBOT_ID="${DOCKBRIDGE_ROBOT_ID:-android-11-bot}"
AUTH_TOKEN="${DOCKBRIDGE_AUTH_TOKEN:-change-me}"

if [ ! -f "$APK_PATH" ]; then
  echo "ERROR: APK not found at $APK_PATH"
  exit 1
fi

echo "==> 1. Installing APK ($APK_PATH)..."
adb install -r "$APK_PATH" || (adb uninstall ai.corpdock.dockbridge && adb install "$APK_PATH")

echo "==> 2. Injecting DockBridge config into debug SharedPreferences..."
XML="<?xml version=\"1.0\" encoding=\"utf-8\" standalone=\"yes\" ?><map><string name=\"gateway_url\">${GATEWAY_URL}</string><string name=\"robot_id\">${ROBOT_ID}</string><string name=\"auth_token\">${AUTH_TOKEN}</string></map>"
adb shell "run-as ai.corpdock.dockbridge mkdir -p shared_prefs"
printf '%s' "$XML" | adb shell "run-as ai.corpdock.dockbridge sh -c 'cat > shared_prefs/dockbridge_prefs.xml'"

echo "==> 3. Setting up USB reverse tunnel (8787) and enabling AccessibilityService..."
adb reverse tcp:8787 tcp:8787
SVC="ai.corpdock.dockbridge/ai.corpdock.dockbridge.service.WeComAccessibilityService"
adb shell settings delete secure enabled_accessibility_services >/dev/null || true
adb shell am start -n ai.corpdock.dockbridge/.ui.MainActivity >/dev/null
sleep 1
adb shell settings put secure enabled_accessibility_services "$SVC"
adb shell settings put secure accessibility_enabled 1

echo "==> 4. Bringing WeCom to foreground..."
adb shell monkey -p com.tencent.wework -c android.intent.category.LAUNCHER 1 >/dev/null 2>&1 || true
echo "==> Done! Device [$ROBOT_ID] should now be online."
