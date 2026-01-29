package summary

import (
	"game/utils"
	"log"
)

func RunCronReport() {
	cm := utils.NewCronManager()
	defer cm.Stop()

	tasks := make(map[string]utils.TaskExecutor)
	for key, item := range Dispatch {
		tasks[key] = item
	}
	if utils.Prefix == "fbt" {
		cm.RegisterTasks("report", tasks, "0 * * * *", []string{"hour"})
	} else {
		cm.RegisterTasks("report", tasks, "*/10 * * * *", []string{"hour"})
	}

	if err := cm.Start(); err != nil {
		log.Fatal("Failed to start cron manager:", err)
	}

	// 等待信号
	cm.Wait()
}
