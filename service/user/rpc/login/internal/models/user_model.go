package models

import (
	"time"
)

type UserModel struct {
	ID        int64     `json:"id" gorm:"primaryKey;column:id;type:bigint(20);not null;autoIncrement"`
	OpenID    string    `json:"open_id" gorm:"column:open_id;type:varchar(64);not null;uniqueIndex:uk_open_id" comment:"微信OpenId"`
	UnionID   *string   `json:"union_id" gorm:"column:union_id;type:varchar(64)" comment:"微信UnionId"`
	Nickname  *string   `json:"nickname" gorm:"column:nickname;type:varchar(50)" comment:"昵称"`
	Avatar    *string   `json:"avatar" gorm:"column:avatar;type:varchar(255)" comment:"头像"`
	Phone     *string   `json:"phone" gorm:"column:phone;type:varchar(20)" comment:"手机号"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;type:timestamp;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at;type:timestamp;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
}

// TableName 指定表名
func (u *UserModel) TableName() string {
	return "user"
}