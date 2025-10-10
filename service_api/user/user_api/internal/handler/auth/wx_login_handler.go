package auth

import (
	"net/http"
	"encoding/json"

	"github.com/zeromicro/go-zero/rest/httpx"
	"user_api/internal/logic/auth"
	"user_api/internal/svc"
	"user_api/internal/types"
	"user_api/internal/utils/validator"
)

func WxLoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.WxLoginReq
		// 使用decode解析
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields() // 禁止未知字段，提高类型安全性
		rsp := &types.BaseResponse{
			Code: http.StatusBadRequest,
			Message: "Parameter error",
		}
		if err := decoder.Decode(&req); err != nil {
			json.NewEncoder(w).Encode(rsp) // 直接使用预定义的错误响应
			return
		}
		// 使用 go-playground/validator 验证请求数据
		if err := validator.ValidateStruct(&req); err != nil {
			json.NewEncoder(w).Encode(rsp) // 直接使用预定义的错误响应
			return
		}

		l := auth.NewWxLoginLogic(r.Context(), svcCtx)
		resp, err := l.WxLogin(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
