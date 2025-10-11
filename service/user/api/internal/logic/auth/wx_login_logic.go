package auth

import (
	"context"

	"demo_service/user/api/internal/svc"
	"demo_service/user/api/internal/types"
	"demo_service/user/rpc/login/loginer"

	"github.com/zeromicro/go-zero/core/logx"
)

type WxLoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWxLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WxLoginLogic {
	return &WxLoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WxLoginLogic) WxLogin(req *types.WxLoginReq) (resp *types.WxLoginResp, err error) {
	// todo: add your logic here and delete this line
	// 手动代码开始
	r, err := l.svcCtx.Login.WxLogin(l.ctx, &loginer.WxLoginReq{
		Code: req.Code,
	})

	logx.Infof("login api rsp: %+v", r)

	if err != nil {
		logx.Error(err)
		return nil, err
	}

	rsp := &types.WxLoginResp{
		Base: types.BaseResponse{
			Code: int(r.Base.Code),
			Message:  r.Base.Msg,
		},
	}

	if r.Base.Code != 0 {
		logx.Errorf("login failed, return code: %d, message: %s", r.Base.Code, r.Base.Msg)
		return rsp, nil
	}

	rsp.Data = types.WxLoginData{
		Token:  r.Data.Token,
		OpenId: r.Data.OpenId,
		UserId: r.Data.UserId,
		IsNew:  r.Data.IsNew,
	}

	return rsp, nil
}
