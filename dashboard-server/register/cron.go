package register

import (
	"github.com/robfig/cron/v3"

	"app/service/app"
)

func CronWithHTTPServer(c *cron.Cron) {
	_, _ = c.AddFunc("@every 1m", func() {
		a := app.Pick()
		if a == nil {
			return
		}
		a.Cooldown.Cleanup()
		a.FailGuard.Cleanup()
	})
}

func Cron(c *cron.Cron) {
	// 业务定时任务 (独立运行)
}
