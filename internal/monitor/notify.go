package monitor

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// NotifyDesktop dispatches a non-blocking native OS desktop notification without CGO dependencies.
func NotifyDesktop(title, message string) {
	safeTitle := sanitizeNotifyText(title)
	safeMsg := sanitizeNotifyText(message)

	go func() {
		switch runtime.GOOS {
		case "darwin":
			script := fmt.Sprintf(`display notification %q with title %q`, safeMsg, safeTitle)
			_ = exec.Command("osascript", "-e", script).Run()
		case "linux":
			if path, err := exec.LookPath("notify-send"); err == nil {
				_ = exec.Command(path, "-a", "LAN Radar", "--", safeTitle, safeMsg).Run()
			}
		case "windows":
			ps := fmt.Sprintf(
				`[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null; `+
					`$t = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02); `+
					`$t.GetElementsByTagName('text')[0].AppendChild($t.CreateTextNode('%s')) | Out-Null; `+
					`$t.GetElementsByTagName('text')[1].AppendChild($t.CreateTextNode('%s')) | Out-Null; `+
					`$toast = [Windows.UI.Notifications.ToastNotification]::new($t); `+
					`[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('LAN Radar').Show($toast)`,
				escapePS(safeTitle), escapePS(safeMsg),
			)
			_ = exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps).Run()
		}
	}()
}

func sanitizeNotifyText(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}

func escapePS(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
