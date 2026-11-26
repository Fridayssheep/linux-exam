package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"exam-cli/comm"
	"exam-cli/conf"
)

var submitCmd = &cobra.Command{
	Use:   "submit <problem_id>",
	Short: "提交题目，由服务器执行校验",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if !requireConfig() {
			return
		}
		problemID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil || problemID <= 0 {
			fmt.Println("题目编号非法")
			return
		}
		var resp comm.Response[comm.VerifyData]
		_, err = client.R().
			SetBody(map[string]any{"token": conf.Pick().Token, "problem_id": problemID}).
			SetResult(&resp).
			Post(conf.Pick().APIBaseURL + "/api/user/verify")
		if err != nil {
			printError("提交失败", err)
			return
		}
		if resp.Code != 0 {
			fmt.Println(resp.Message)
			return
		}
		if resp.Data.Correct {
			fmt.Printf("校验通过，本题得分 %d。\n", resp.Data.Score)
			return
		}
		fmt.Println(resp.Data.Message)
		if resp.Data.Output != "" {
			fmt.Println(resp.Data.Output)
		}
	},
}

func init() { rootCmd.AddCommand(submitCmd) }
