package register

import (
	"fmt"
	"time"

	"github.com/zjutjh/mygo/config"
	"github.com/zjutjh/mygo/feishu"
	"github.com/zjutjh/mygo/foundation/kernel"
	"github.com/zjutjh/mygo/kit"
	"github.com/zjutjh/mygo/ndb"
	"github.com/zjutjh/mygo/nlog"

	"app/comm"
	"app/register/generate"
	"app/service/app"
	"app/service/container"
	"app/service/cooldown"
	"app/service/failguard"
	"app/service/judge"
	"app/service/problem"
	"app/service/setting"
	"app/service/store"
)

func Boot() kernel.BootList {
	return kernel.BootList{
		// 基础引导器
		feishu.Boot(),   // 飞书Bot (消息提醒)
		nlog.Boot(),     // 业务日志
		generate.Boot(), // 导入生成代码

		// Client引导器
		ndb.Boot(), // DB

		// 业务引导器
		BizConfBoot(),
		AppBoot(),
	}
}

// BizConfBoot 初始化应用业务配置引导器
func BizConfBoot() func() error {
	return func() error {
		comm.BizConf = &comm.BizConfig{}
		if err := config.Pick().UnmarshalKey("biz", comm.BizConf); err != nil {
			return fmt.Errorf("%w: 解析应用业务配置错误: %w", kit.ErrDataUnmarshal, err)
		}
		if comm.BizConf.Judge.Timeout <= 0 {
			comm.BizConf.Judge.Timeout = 10 * time.Second
		}
		if comm.BizConf.Judge.Cooldown <= 0 {
			comm.BizConf.Judge.Cooldown = 3 * time.Second
		}
		if comm.BizConf.Judge.MaxConcurrency <= 0 {
			comm.BizConf.Judge.MaxConcurrency = 10
		}
		if comm.BizConf.Judge.OutputLimit <= 0 {
			comm.BizConf.Judge.OutputLimit = 64 * 1024
		}
		if comm.BizConf.Container.CreateTimeout <= 0 {
			comm.BizConf.Container.CreateTimeout = 45 * time.Second
		}
		return nil
	}
}

// AppBoot 应用定制引导器
func AppBoot() func() error {
	return func() error {
		st := store.New(ndb.Pick())
		if err := st.Migrate(); err != nil {
			return fmt.Errorf("数据库迁移失败: %w", err)
		}

		reg, err := problem.Load(comm.BizConf.ChallengesDir)
		if err != nil {
			return fmt.Errorf("加载题目失败: %w", err)
		}

		setMgr, err := setting.New(st, comm.BizConf)
		if err != nil {
			return fmt.Errorf("加载动态配置失败: %w", err)
		}

		a := &app.App{
			Store:      st,
			Problems:   reg,
			Cooldown:   cooldown.New(comm.BizConf.Judge.Cooldown),
			FailGuard:  failguard.New(5, 5*time.Minute, 15*time.Minute),
			Settings:   setMgr,
			Containers: container.New(st, setMgr, comm.BizConf.Container.CreateTimeout),
			Judge:      judge.New(comm.BizConf.Judge.Timeout, comm.BizConf.Judge.MaxConcurrency, comm.BizConf.Judge.OutputLimit),
			Conf:       comm.BizConf,
		}
		app.Set(a)
		nlog.Pick().Infof("已加载题目 %d 道，basic %d 道", len(reg.All()), reg.BasicCount())
		return nil
	}
}
