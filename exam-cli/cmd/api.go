package cmd

import (
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"

	"exam-cli/conf"
)

var client = resty.New().SetTimeout(20 * time.Second)

func requireConfig() bool {
	if conf.Pick().Token == "" {
		fmt.Println("当前环境缺少 EXAM_TOKEN，请通过比赛网关登录后重试。")
		return false
	}
	return true
}

func printError(message string, err error) {
	if err != nil {
		fmt.Printf("%s：%v\n", message, err)
	} else {
		fmt.Println(message)
	}
}
