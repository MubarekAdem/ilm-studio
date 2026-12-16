package tray

import (
	"fmt"
	"runtime"

	"fyne.io/systray"
	"ilm-studio/internal/db"
)

func Start(iconICO, iconPNG []byte, onShow func(), onQuit func()) {
	go func() {
		systray.Run(func() {
			if runtime.GOOS == "windows" && len(iconICO) > 0 {
				systray.SetIcon(iconICO)
			} else if len(iconPNG) > 0 {
				systray.SetIcon(iconPNG)
			}
			systray.SetTitle("Ilm Studio")
			systray.SetTooltip("Ilm Studio (عِلم ستوديو) — Islamic Lecture Study")

			mOpen := systray.AddMenuItem("Open Ilm Studio", "Show and focus Ilm Studio")
			mStats := systray.AddMenuItem("Today's Study Progress", "Daily goal progress")
			mStats.Disable()
			systray.AddSeparator()
			mQuit := systray.AddMenuItem("Quit Ilm Studio", "Close Ilm Studio completely")

			refreshStats := func() {
				stats, err1 := db.GetStats()
				settings, err2 := db.GetSettings()
				if err1 == nil && err2 == nil {
					mStats.SetTitle(fmt.Sprintf("Today: %dm / %dm", stats.TodayMinutes, settings.DailyGoalMinutes))
				}
			}
			refreshStats()

			for {
				select {
				case <-mOpen.ClickedCh:
					refreshStats()
					if onShow != nil {
						onShow()
					}
				case <-mQuit.ClickedCh:
					if onQuit != nil {
						onQuit()
					}
					systray.Quit()
					return
				}
			}
		}, func() {})
	}()
}

func Stop() {
	systray.Quit()
}
