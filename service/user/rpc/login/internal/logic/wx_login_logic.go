package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"demo_service/user/rpc/login/internal/models"
	"demo_service/user/rpc/login/internal/svc"
	"demo_service/user/rpc/login/login_pb"

	"github.com/golang-jwt/jwt/v4"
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
	var rsp login_pb.WxLoginResp
	rsp.Base = &login_pb.BaseResponse{
		Code: 0,
		Msg: "success",
	}

	logx.Infof("rpc rsp: %+v", &rsp)

	// 1. 使用code向微信服务器换取session_key和openid
    wxResp, err := l.getWxUserInfo(in.Code)
    if err != nil {
		rsp.Base = &login_pb.BaseResponse{
            Code:    500,
            Msg: "微信授权失败",
        }
        return &rsp, nil
    }

    if wxResp.ErrCode != 0 {
		rsp.Base = &login_pb.BaseResponse{
            Code:    400,
            Msg: wxResp.ErrMsg,
        }
        return &rsp, nil
    }

    // 2. 检查用户是否存在，不存在则创建
    userId, isNew, err := l.handleUser(wxResp.OpenId)
    if err != nil {
		rsp.Base = &login_pb.BaseResponse{
            Code:    500,
            Msg: "用户处理失败",
        }
        return &rsp, nil
    }

    // 3. 生成JWT token
    token, err := l.generateJWTToken(userId, wxResp.OpenId)
    if err != nil {
		rsp.Base = &login_pb.BaseResponse{
            Code:    500,
            Msg: "Token生成失败",
        }
        return &rsp, nil
    }

	rsp.Data = &login_pb.WxLoginData{
        Token:  token,
        OpenId: wxResp.OpenId,
        UserId: userId,
        IsNew:  isNew,
    }

	return &rsp, nil
}


// 向微信服务器获取用户信息
func (l *WxLoginLogic) getWxUserInfo(code string) (*WxAuthResponse, error) {
    appId := l.svcCtx.Config.WxConfig.AppId
    appSecret := l.svcCtx.Config.WxConfig.AppSecret
    
    url := fmt.Sprintf("https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
        appId, appSecret, code)

    resp, err := http.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var wxResp WxAuthResponse
    if err := json.NewDecoder(resp.Body).Decode(&wxResp); err != nil {
        return nil, err
    }

    return &wxResp, nil
}

// 处理用户逻辑（查找或创建用户）
func (l *WxLoginLogic) handleUser(openId string) (userId int64, isNew bool, err error) {
    // 这里需要根据你的数据库模型来实现
    // 示例逻辑：
    // 1. 根据openId查找用户
    // 2. 如果不存在则创建新用户
    // 3. 返回用户ID和是否为新用户
    
	var user models.UserModel
	l.svcCtx.Gdb.First(&user, "open_id = ?", openId)
	if user.ID == 0 {
		// 新用户
		isNew = true
		// 创建新用户
		return 0, true, nil
	}
    
    return user.ID, false, nil
}

// JWT Claims 结构
type JwtClaims struct {
	UserId int64  `json:"user_id"`
	OpenId string `json:"open_id"`
	jwt.RegisteredClaims
}

// 生成JWT token
func (l *WxLoginLogic) generateJWTToken(userId int64, openId string) (string, error) {
	// 获取JWT配置
	secret := l.svcCtx.Config.JwtAuth.AccessSecret
	expire := l.svcCtx.Config.JwtAuth.AccessExpire

	// 创建Claims
	claims := JwtClaims{
		UserId: userId,
		OpenId: openId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expire) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "login-rpc",
			Subject:   fmt.Sprintf("user:%d", userId),
			ID:        fmt.Sprintf("%d_%s_%d", userId, openId, time.Now().Unix()),
		},
	}

	// 创建token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	
	// 使用密钥签名token
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		l.Logger.Errorf("JWT token generation failed: %v", err)
		return "", fmt.Errorf("failed to generate token: %v", err)
	}

	l.Logger.Infof("JWT token generated successfully for user: %d", userId)
	return tokenString, nil
}

// // 可选：解析JWT token的辅助函数
// func (l *WxLoginLogic) parseJWTToken(tokenString string) (*JwtClaims, error) {
// 	secret := l.svcCtx.Config.JwtAuth.AccessSecret
	
// 	token, err := jwt.ParseWithClaims(tokenString, &JwtClaims{}, func(token *jwt.Token) (interface{}, error) {
// 		// 验证签名方法
// 		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
// 			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
// 		}
// 		return []byte(secret), nil
// 	})

// 	if err != nil {
// 		return nil, err
// 	}

// 	if claims, ok := token.Claims.(*JwtClaims); ok && token.Valid {
// 		// 检查token是否过期
// 		if claims.ExpiresAt.Before(time.Now()) {
// 			return nil, fmt.Errorf("token expired")
// 		}
// 		return claims, nil
// 	}

// 	return nil, fmt.Errorf("invalid token")
// }

// // 验证JWT token是否有效
// func (l *WxLoginLogic) validateJWTToken(tokenString string) (bool, int64, string, error) {
// 	claims, err := l.parseJWTToken(tokenString)
// 	if err != nil {
// 		return false, 0, "", err
// 	}
	
// 	return true, claims.UserId, claims.OpenId, nil
// }