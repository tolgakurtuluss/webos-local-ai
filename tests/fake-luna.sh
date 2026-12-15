#!/bin/sh
for a; do uri_prev="$uri"; uri="$a"; done
[ -n "$LOGF" ] && echo "$*" >> "$LOGF"
case "$uri_prev" in
*master/getVolume) echo '{"volumeStatus":{"volume":6,"muteStatus":false},"returnValue":true}' ;;
*master/volumeUp|*master/volumeDown) echo '{"volume":6,"returnValue":true}' ;;
*master/setVolume) echo '{"returnValue":false,"errorText":"Unknown method"}' ;;
*com.webos.audio/setVolume|*com.webos.audio/setMute) echo '{"returnValue":true}' ;;
*getAllInputStatus) echo '{"devices":[{"id":"HDMI_1","port":1,"appId":"com.webos.app.hdmi1","label":"PS5"},{"id":"HDMI_2","port":2,"appId":"com.webos.app.hdmi2","label":"HDMI 2"}],"returnValue":true}' ;;
*listApps) echo '{"apps":[{"id":"youtube.leanback.v4","title":"YouTube","visible":true},{"id":"netflix","title":"Netflix","visible":true},{"id":"com.palm.app.settings","title":"Settings","visible":false},{"id":"com.webos.app.hdmi1","title":"HDMI1","visible":false}],"returnValue":true}' ;;
*applicationManager/launch) echo '{"returnValue":true}' ;;
*getForegroundAppInfo) echo '{"appId":"youtube.leanback.v4","returnValue":true}' ;;
*createToast) echo '{"toastId":"x","returnValue":true}' ;;
*turnOffScreen) echo '{"state":"Screen Off","returnValue":true}' ;;
*turnOnScreen) echo '{"state":"Active","returnValue":true}' ;;
*) echo '{"returnValue":false,"errorText":"unknown"}' ;;
esac
