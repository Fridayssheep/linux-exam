package shared

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zjutjh/mygo/foundation/reply"

	"app/comm"
	"app/dao/model"
	"app/service/app"
	"app/service/token"
)

func BadRequest(ctx *gin.Context) {
	reply.Fail(ctx, comm.CodeParameterInvalid)
}

func Bind(ctx *gin.Context, v any) bool {
	if err := ctx.ShouldBindJSON(v); err != nil {
		reply.Fail(ctx, comm.CodeParameterInvalid)
		return false
	}
	return true
}

func GatewayAuth(ctx *gin.Context) bool {
	secret := app.Pick().Conf.Gateway.Secret
	h := ctx.GetHeader("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		reply.Fail(ctx, comm.CodePermissionDenied)
		return false
	}
	got := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	if secret == "" || got != secret {
		reply.Fail(ctx, comm.CodePermissionDenied)
		return false
	}
	return true
}

func AdminAuth(ctx *gin.Context) bool {
	want := app.Pick().Conf.Admin.Token
	got := ctx.GetHeader("X-Admin-Token")
	if want == "" || got != want {
		reply.Fail(ctx, comm.CodePermissionDenied)
		return false
	}
	return true
}

func BearerToken(ctx *gin.Context) (string, bool) {
	h := ctx.GetHeader("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer ")), true
	}
	return "", false
}

func ContainerByToken(ctx *gin.Context, tok string) (*model.Container, bool) {
	if tok == "" {
		reply.Fail(ctx, comm.CodeContainerNotRegistered)
		return nil, false
	}
	c, err := app.Pick().Store.FindContainerByTokenHash(token.Hash(tok))
	if err != nil {
		reply.Fail(ctx, comm.CodeDatabaseError)
		return nil, false
	}
	if c == nil || c.Status == model.ContainerDisabled {
		reply.Fail(ctx, comm.CodeContainerNotRegistered)
		return nil, false
	}
	return c, true
}
