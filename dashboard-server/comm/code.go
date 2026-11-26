package comm

import "github.com/zjutjh/mygo/kit"

var CodeOK = kit.NewCode(0, "成功")
var CodeCorrectAnswer = kit.NewCode(0, "答案正确")

// 系统错误码
var (
	CodeUnknownError           = kit.NewCode(10000, "未知错误")
	CodeThirdServiceError      = kit.NewCode(10001, "三方服务错误")
	CodeDatabaseError          = kit.NewCode(10002, "数据库错误")
	CodeRedisError             = kit.NewCode(10003, "Redis错误")
	CodeMiddlewareServiceError = kit.NewCode(10004, "中间件服务错误")
)

// 业务通用错误码
var (
	CodeNotLoggedIn        = kit.NewCode(20000, "用户未登录")
	CodeLoginExpired       = kit.NewCode(20001, "登录过期，请重新登录")
	CodePermissionDenied   = kit.NewCode(20002, "用户无权限")
	CodeParameterInvalid   = kit.NewCode(20003, "参数非法")
	CodeDataParseError     = kit.NewCode(20004, "数据解析异常")
	CodeDataNotFound       = kit.NewCode(20005, "数据不存在")
	CodeDataConflict       = kit.NewCode(20006, "数据冲突")
	CodeServiceMaintenance = kit.NewCode(20007, "系统维护中")
	CodeTooFrequently      = kit.NewCode(20008, "操作过于频繁/未获得锁")
	CodeUserExist          = kit.NewCode(20009, "用户已存在")
)

// 业务错误码 从 30000 开始
var (
	CodeWrongAnswer            = kit.NewCode(30000, "答案错误")
	CodeProblemNotFound        = kit.NewCode(30001, "题目不存在")
	CodeSubmitDuplicate        = kit.NewCode(30002, "你已提交过此题")
	CodeContainerNotRegistered = kit.NewCode(30003, "容器未注册或未绑定")
	CodeTierMismatch           = kit.NewCode(30004, "题目层级与容器不匹配")
	CodeCooldown               = kit.NewCode(30005, "提交过于频繁，请稍后再试")
	CodeJudgeTimeout           = kit.NewCode(30006, "判题超时")
	CodeAdvancedLocked         = kit.NewCode(30007, "basic 未通关，advanced 未解锁")
	CodeContainerLimit         = kit.NewCode(30008, "容器数量已达上限")
	CodeContainerUnavailable   = kit.NewCode(30009, "容器创建或启动失败")
	CodeAuthFailed             = kit.NewCode(30010, "用户名或口令错误")
	CodeAccountLocked          = kit.NewCode(30011, "尝试次数过多，账号已锁定")
	CodePasscodeInvalid        = kit.NewCode(30012, "口令格式非法")
	CodeJudgeBusy              = kit.NewCode(30013, "系统繁忙，请稍后再试")
	CodeContainerCreating      = kit.NewCode(30014, "容器创建中，请稍候")
)
