package logic

import (
	"context"

	"user_rpc/internal/svc"
	"user_rpc/user_rpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type WxLoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewWxLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WxLoginLogic {
	return &WxLoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *WxLoginLogic) WxLogin(in *user_rpc.WxLoginReq) (*user_rpc.WxLoginResp, error) {
	// todo: add your logic here and delete this line

	return &user_rpc.WxLoginResp{}, nil
}
