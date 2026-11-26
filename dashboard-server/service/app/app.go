package app

import (
	"app/comm"
	"app/service/container"
	"app/service/cooldown"
	"app/service/failguard"
	"app/service/judge"
	"app/service/problem"
	"app/service/setting"
	"app/service/store"
)

type App struct {
	Store      *store.Store
	Problems   *problem.Registry
	Cooldown   *cooldown.Manager
	FailGuard  *failguard.Manager
	Settings   *setting.Manager
	Containers *container.Service
	Judge      *judge.Service
	Conf       *comm.BizConfig
}

var current *App

func Set(a *App) { current = a }

func Pick() *App { return current }
