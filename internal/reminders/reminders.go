package reminders

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	toast "git.sr.ht/~jackmordaunt/go-toast/v2"
	"ilm-studio/internal/db"
)

var (
	mu                 sync.Mutex
	stopCh             chan struct{}
	lastChromeReminder time.Time
	cachedIconPath     string
)

func InitIcon(embeddedIcon []byte) {
	if len(embeddedIcon) == 0 {
		return
	}
	if dir, err := db.UserDataDir(); err == nil {
		p := filepath.Join(dir, "icon.png")
		if _, err := os.Stat(p); err != nil {
			_ = os.WriteFile(p, embeddedIcon, 0644)
		}
		cachedIconPath = p
	}
}

func sendNotification(title, body string) {
	if runtime.GOOS != "windows" {
		return
	}
	n := toast.Notification{
		AppID: "Ilm Studio",
		Title: title,
		Body:  body,
		Icon:  cachedIconPath,
		Audio: toast.Default,
	}
	_ = n.Push()
}

func isChromeRunning() bool {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("tasklist", "/FI", "IMAGENAME eq chrome.exe", "/NH")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	} else {
		cmd = exec.Command("sh", "-c", "pgrep -x chrome || pgrep -x google-chrome || pgrep -x chromium")
	}
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	s := strings.ToLower(string(out))
	if runtime.GOOS == "windows" {
		return strings.Contains(s, "chrome.exe")
	}
	return strings.TrimSpace(s) != ""
}

func TriggerLaunchReminder() {
	settings, err := db.GetSettings()
	if err != nil || !settings.LaunchReminderEnabled {
		return
	}
	stats, err := db.GetStats()
	if err != nil {
		return
	}
	reviews, _ := db.GetDueReviews()
	dueCount := 0
	for _, r := range reviews {
		if r.IsDue {
			dueCount++
		}
	}
	remaining := settings.DailyGoalMinutes - stats.TodayMinutes
	if remaining < 0 {
		remaining = 0
	}

	title := "Ilm Studio — Daily Study Target"
	var body string
	if remaining == 0 {
		body = fmt.Sprintf("Alhamdulillah! Today's %dm study target completed. Active streak: %d days.", settings.DailyGoalMinutes, stats.CurrentStreak)
	} else {
		body = fmt.Sprintf("Today's Focus: %dm / %dm (%dm remaining).", stats.TodayMinutes, settings.DailyGoalMinutes, remaining)
	}
	if dueCount > 0 {
		body += fmt.Sprintf(" %d lecture review(s) due today!", dueCount)
	}
	sendNotification(title, body)
}

func StartChromeMonitor() {
	mu.Lock()
	if stopCh != nil {
		close(stopCh)
	}
	ch := make(chan struct{})
	stopCh = ch
	mu.Unlock()

	go func() {
		ticker := time.NewTicker(25 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ch:
				return
			case <-ticker.C:
				checkChromeReminder()
			}
		}
	}()
}

func StopChromeMonitor() {
	mu.Lock()
	defer mu.Unlock()
	if stopCh != nil {
		close(stopCh)
		stopCh = nil
	}
}

func checkChromeReminder() {
	settings, err := db.GetSettings()
	if err != nil || !settings.ChromeReminderEnabled {
		return
	}
	hours := settings.ReminderIntervalHours
	if hours <= 0 {
		hours = 1
	}
	interval := time.Duration(hours) * time.Hour

	mu.Lock()
	since := time.Since(lastChromeReminder)
	lastWasZero := lastChromeReminder.IsZero()
	mu.Unlock()

	if !lastWasZero && since < interval {
		return
	}

	stats, err := db.GetStats()
	if err != nil || stats.TodayMinutes >= settings.DailyGoalMinutes {
		return
	}

	if !isChromeRunning() {
		return
	}

	mu.Lock()
	lastChromeReminder = time.Now()
	mu.Unlock()

	remaining := settings.DailyGoalMinutes - stats.TodayMinutes
	if remaining < 0 {
		remaining = 0
	}
	title := "Study Before Browsing — Ilm Studio"
	body := fmt.Sprintf("Remember your daily lecture! You have %dm remaining to reach today's %dm goal.", remaining, settings.DailyGoalMinutes)
	sendNotification(title, body)
}
