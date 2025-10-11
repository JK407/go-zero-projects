package logic

import (
	"context"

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

// 微信授权响应结构
type WxAuthResponse struct {
    AccessToken  string `json:"access_token"`
    ExpiresIn    int    `json:"expires_in"`
    RefreshToken string `json:"refresh_token"`
    OpenId       string `json:"openid"`
    Scope        string `json:"scope"`
    UnionId      string `json:"unionid"`
    SessionKey   string `json:"session_key"`
    ErrCode      int    `json:"errcode"`
    ErrMsg       string `json:"errmsg"`
}

func (l *WxLoginLogic) WxLogin(in *login_pb.WxLoginReq) (*login_pb.WxLoginResp, error) {
	// todo: add your logic here and delete this line

	return &login_pb.WxLoginResp{
		Base: &login_pb.BaseResponse{
			Code:    200,
			Msg: "success",
		},
	}, nil
}


// // 向微信服务器获取用户信息
// func (l *WxLoginLogic) getWxUserInfo(code string) (*WxAuthResponse, error) {
//     appId := l.svcCtx.Config.WxConfig.AppId
//     appSecret := l.svcCtx.Config.WxConfig.AppSecret
    
//     url := fmt.Sprintf("https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
//         appId, appSecret, code)

//     resp, err := http.Get(url)
//     if err != nil {
//         return nil, err
//     }
//     defer resp.Body.Close()

//     var wxResp WxAuthResponse
//     if err := json.NewDecoder(resp.Body).Decode(&wxResp); err != nil {
//         return nil, err
//     }

//     return &wxResp, nil
// }

// // 处理用户逻辑（查找或创建用户）
// func (l *WxLoginLogic) handleUser(openId string) (userId int64, isNew bool, err error) {
//     // 这里需要根据你的数据库模型来实现
//     // 示例逻辑：
//     // 1. 根据openId查找用户
//     // 2. 如果不存在则创建新用户
//     // 3. 返回用户ID和是否为新用户
    
//     // 伪代码示例
//     user, err := l.svcCtx.UserModel.FindByOpenId(l.ctx, openId)
//     if err != nil {
//         // 用户不存在，创建新用户
//         newUser := &model.User{
//             OpenId: openId,
//             // 其他字段...
//         }
//         result, err := l.svcCtx.UserModel.Insert(l.ctx, newUser)
//         if err != nil {
//             return 0, false, err
//         }
//         return result.LastInsertId(), true, nil
//     }
    
//     return user.Id, false, nil
// }

// // 生成JWT token
// func (l *WxLoginLogic) generateJWTToken(userId int64, openId string) (string, error) {
//     // 使用 go-zero 的 JWT 工具生成 token
//     // 具体实现根据你的JWT配置
//     return "your-jwt-token", nil
// }