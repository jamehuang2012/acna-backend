package handlers

import "encoding/json"

type LoginRequestSwagger struct {
	OpenID   string `json:"openid" example:"wx_openid_xxx"`
	Code     string `json:"code" example:"wx-login-code"`
	Nickname string `json:"nickname" example:"张三"`
	Avatar   string `json:"avatar_url" example:"https://example.com/avatar.jpg"`
}

type RegisterRequestSwagger struct {
	OpenID    string `json:"openid" example:"wx_openid_xxx"`
	UnionID   string `json:"unionid" example:"wx_unionid_xxx"`
	Nickname  string `json:"nickname" example:"张三"`
	AvatarURL string `json:"avatar_url" example:"https://example.com/avatar.jpg"`
	Phone     string `json:"phone" example:"5140000000"`
}

type UpdateProfileRequestSwagger struct {
	Nickname  string `json:"nickname" example:"新昵称"`
	AvatarURL string `json:"avatar_url" example:"https://example.com/avatar-new.jpg"`
	Phone     string `json:"phone" example:"5141111111"`
}

type UpdateUserRoleRequestSwagger struct {
	Role string `json:"role" example:"member"`
}

type UpdateUserStatusRequestSwagger struct {
	Status string `json:"status" example:"active"`
}

type NoticeRequestSwagger struct {
	Title      string `json:"title" example:"活动通知"`
	Content    string `json:"content" example:"本周六聚餐"`
	CoverImage string `json:"cover_image" example:"https://example.com/cover.jpg"`
	Status     string `json:"status" example:"published"`
}

type CreatePostRequestSwagger struct {
	Content string          `json:"content" example:"大家好"`
	Images  json.RawMessage `json:"images" swaggertype:"array,string" example:"[\"https://example.com/1.jpg\"]"`
}

type CreateCommentRequestSwagger struct {
	ParentID *int   `json:"parent_id" example:"1"`
	Content  string `json:"content" example:"支持"`
}

type ChainRequestSwagger struct {
	Title       string  `json:"title" example:"周末聚餐接龙"`
	Type        string  `json:"type" example:"聚餐"`
	Description string  `json:"description" example:"周六中午唐人街"`
	MaxCount    int     `json:"max_count" example:"10"`
	EndTime     *string `json:"end_time" example:"2026-03-01T12:00:00Z"`
	Status      string  `json:"status" example:"active"`
}

type JoinChainRequestSwagger struct {
	Name  string `json:"name" example:"李四"`
	Count int    `json:"count" example:"2"`
}

type MarketRequestSwagger struct {
	Title        string          `json:"title" example:"二手桌椅"`
	Price        *float64        `json:"price" example:"120.5"`
	Currency     string          `json:"currency" example:"CAD"`
	Category     string          `json:"category" example:"二手交易"`
	Description  string          `json:"description" example:"九成新"`
	Images       json.RawMessage `json:"images" swaggertype:"array,string" example:"[\"https://example.com/1.jpg\"]"`
	Location     string          `json:"location" example:"Montreal"`
	ContactPhone string          `json:"contact_phone" example:"5142222222"`
	Status       string          `json:"status" example:"active"`
}

type ServiceProviderRequestSwagger struct {
	Name        string  `json:"name" example:"老王家政"`
	Category    string  `json:"category" example:"家政服务"`
	Phone       string  `json:"phone" example:"5143333333"`
	Address     string  `json:"address" example:"Montreal"`
	Description string  `json:"description" example:"保洁、搬家"`
	Rating      float64 `json:"rating" example:"4.5"`
	ServiceTime string  `json:"service_time" example:"09:00-18:00"`
	Status      string  `json:"status" example:"active"`
}
