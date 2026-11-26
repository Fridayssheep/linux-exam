package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"syscall"

	"golang.org/x/term"

	"exam-gateway/internal/api"
)

var containerName = regexp.MustCompile(`^exam-(basic|advanced)-u[0-9]+$`)

type config struct {
	apiURL string
	secret string
}

func main() {
	// sshd 的 ForceCommand 会把 -c 和原始命令作为参数传入；全部忽略。
	_ = os.Getenv("SSH_ORIGINAL_COMMAND")
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		fmt.Fprintln(os.Stderr, "比赛终端需要真实 TTY，不支持管道或远程命令。")
		os.Exit(1)
	}
	conf, err := loadConfig("/etc/exam/config")
	if err != nil {
		fmt.Fprintln(os.Stderr, "网关配置不可用，请联系管理员。")
		os.Exit(1)
	}
	client := api.New(conf.apiURL, conf.secret)
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("欢迎来到 Linux 实操赛")
	fmt.Println("请使用比赛账号登录；首次使用会自动注册并创建基础环境。")
	for {
		username, err := prompt(reader, "用户名：")
		if err != nil {
			os.Exit(1)
		}
		if !regexp.MustCompile(`^[A-Za-z0-9_-]{3,20}$`).MatchString(username) {
			fmt.Println("用户名需为 3~20 位字母、数字、下划线或连字符。")
			continue
		}
		exists, err := client.Lookup(username)
		if err != nil {
			fmt.Println("服务暂时不可用：", err)
			continue
		}
		if exists {
			if err := loginExisting(client, username, reader); err != nil {
				fmt.Println(err)
				continue
			}
			return
		}
		if err := registerNew(client, username, reader); err != nil {
			fmt.Println(err)
			continue
		}
		return
	}
}

func loginExisting(client *api.Client, username string, reader *bufio.Reader) error {
	passcode, err := promptSecret(reader, "口令：")
	if err != nil {
		return err
	}
	login, err := client.Login(username, passcode)
	if err != nil {
		return fmt.Errorf("登录失败：%w", err)
	}
	return chooseAndAttach(client, login, reader)
}

func registerNew(client *api.Client, username string, reader *bufio.Reader) error {
	p1, err := promptSecret(reader, "设置比赛口令（6~64 个字符）：")
	if err != nil {
		return err
	}
	p2, err := promptSecret(reader, "再次输入口令：")
	if err != nil {
		return err
	}
	if p1 != p2 {
		return errors.New("两次口令不一致")
	}
	if err := client.Register(username, p1); err != nil {
		return fmt.Errorf("注册失败：%w", err)
	}
	login, err := client.Login(username, p1)
	if err != nil {
		return fmt.Errorf("注册成功，请重新登录：%w", err)
	}
	fmt.Println("注册成功，正在准备基础容器……")
	return chooseAndAttach(client, login, reader)
}

func chooseAndAttach(client *api.Client, login *api.Login, reader *bufio.Reader) error {
	tier := "basic"
	if login.BasicCompleted && len(login.Containers) > 0 {
		fmt.Printf("\n欢迎回来 %s，当前总分 %d（基础 %d / 高阶 %d）。\n", login.Username, login.TotalScore, login.BasicScore, login.AdvancedScore)
		fmt.Println("[1] 基础容器")
		fmt.Println("[2] 高阶容器")
		fmt.Println("[q] 退出")
		choice, err := prompt(reader, "请选择：")
		if err != nil {
			return err
		}
		switch strings.ToLower(choice) {
		case "q", "quit":
			return nil
		case "2":
			tier = "advanced"
		default:
			tier = "basic"
		}
	}
	ctn, err := client.Ensure(login.UserID, tier)
	if err != nil {
		return fmt.Errorf("准备容器失败：%w", err)
	}
	if ctn.Status != "running" || !containerName.MatchString(ctn.DockerName) {
		return errors.New("容器尚未就绪，请重新登录")
	}
	fmt.Printf("\n进入 %s 环境。使用 exam-cli info / show / submit 查看进度和提交。\n", tier)
	fmt.Print("输入 exit 将退出本次 SSH 会话。\n\n")
	client.Session(login.UserID, ctn, "attach")
	return attach(ctn.DockerName)
}

func attach(name string) error {
	docker, err := exec.LookPath("docker")
	if err != nil {
		return err
	}
	env := []string{
		"DOCKER_HOST=unix:///var/run/docker.sock",
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"HOME=/root",
	}
	if v := os.Getenv("TERM"); v != "" {
		env = append(env, "TERM="+v)
	}
	return syscall.Exec(docker, []string{"docker", "exec", "-it", "-u", "exam", "-w", "/home/exam", name, "bash", "-l"}, env)
}

func prompt(r *bufio.Reader, label string) (string, error) {
	fmt.Print(label)
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func promptSecret(r *bufio.Reader, label string) (string, error) {
	fmt.Print(label)
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return "", err
	}
	defer func() { _ = term.Restore(fd, oldState) }()
	var chars []rune
	for {
		var one [1]byte
		n, err := os.Stdin.Read(one[:])
		if err != nil {
			fmt.Println()
			return "", err
		}
		if n == 0 {
			continue
		}
		switch one[0] {
		case '\r', '\n':
			fmt.Print("\r\n")
			return string(chars), nil
		case 3, 4:
			fmt.Println()
			return "", errors.New("输入已取消")
		case 8, 127:
			if len(chars) > 0 {
				chars = chars[:len(chars)-1]
				fmt.Print("\b \b")
			}
		default:
			if one[0] >= 32 {
				chars = append(chars, rune(one[0]))
				fmt.Print("*")
			}
		}
	}
}

func loadConfig(path string) (config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return config{}, err
	}
	conf := config{}
	for _, line := range strings.Split(string(b), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "EXAM_API_URL":
			conf.apiURL = strings.TrimRight(strings.TrimSpace(value), "/")
		case "GATEWAY_SECRET":
			conf.secret = strings.TrimSpace(value)
		}
	}
	if conf.apiURL == "" || conf.secret == "" {
		return config{}, errors.New("缺少 EXAM_API_URL 或 GATEWAY_SECRET")
	}
	return conf, nil
}
