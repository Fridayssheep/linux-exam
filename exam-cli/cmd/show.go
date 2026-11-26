package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"exam-cli/comm"
	"exam-cli/conf"
)

var showCmd = &cobra.Command{
	Use:   "show <problem_id>",
	Short: "查看题面",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if !requireConfig() {
			return
		}
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil || id <= 0 {
			fmt.Println("题目编号非法")
			return
		}
		var resp comm.Response[comm.Problem]
		_, err = client.R().
			SetQueryParam("token", conf.Pick().Token).
			SetResult(&resp).
			Get(fmt.Sprintf("%s/api/problem/%d", conf.Pick().APIBaseURL, id))
		if err != nil {
			printError("题面获取失败", err)
			return
		}
		if resp.Code != 0 {
			fmt.Println(resp.Message)
			return
		}
		p := resp.Data
		fmt.Printf("[%d] %s（%s，%d 分）\n\n%s\n", p.ID, p.Name, p.Tier, p.Score, p.Description)
	},
}

func init() { rootCmd.AddCommand(showCmd) }
