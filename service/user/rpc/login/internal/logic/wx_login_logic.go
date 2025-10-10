package logic

import (
	"context"
	"fmt"

	"demo_service/user/rpc/login/internal/svc"
	"demo_service/user/rpc/login/login_pb"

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

func (l *WxLoginLogic) WxLogin(in *login_pb.WxLoginReq) (*login_pb.WxLoginResp, error) {
	// todo: add your logic here and delete this line
	fmt.Println("start wx login")

	return &login_pb.WxLoginResp{}, nil
}
