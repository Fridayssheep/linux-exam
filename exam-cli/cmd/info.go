package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"exam-cli/comm"
	"exam-cli/conf"
)

var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "查看账号、容器和答题进度",
	Run: func(cmd *cobra.Command, args []string) {
		if !requireConfig() {
			return
		}
		var resp comm.Response[comm.InfoData]
		_, err := client.R().
			SetBody(map[string]string{"token": conf.Pick().Token}).
			SetResult(&resp).
			Post(conf.Pick().APIBaseURL + "/api/user/info")
		if err != nil {
			printError("信息获取失败", err)
			return
		}
		if resp.Code != 0 {
			fmt.Println(resp.Message)
			return
		}
		d := resp.Data
		fmt.Printf("账号：%s\n", d.Username)
		fmt.Printf("总分：%d（基础 %d / 高阶 %d）\n", d.TotalScore, d.BasicScore, d.AdvancedScore)
		fmt.Printf("基础阶段：%s\n", yesNo(d.BasicCompleted, "已通关", "进行中"))
		for _, c := range d.Containers {
			fmt.Printf("容器：[%s] %s（%s）\n", c.Tier, c.DockerName, c.Status)
		}
		fmt.Println("题目进度：")
		for _, p := range d.AllProblems {
			fmt.Printf(" - [%d] [%s] %s（%d 分）%s\n", p.ID, p.Tier, p.Name, p.Score, yesNo(p.Solved, "已完成", ""))
		}
	},
}

func yesNo(ok bool, yes, no string) string {
	if ok {
		return yes
	}
	return no
}

func init() { rootCmd.AddCommand(infoCmd) }
