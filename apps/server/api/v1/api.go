package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"skillhub/contract"
)

type DataRes struct {
	Data any `json:"data"`
}
type RegisterReq struct {
	g.Meta   `path:"/auth/register" method:"post" tags:"账号"`
	Email    string `json:"email" v:"required|email"`
	Password string `json:"password" v:"required|length:10,72"`
	Name     string `json:"name"`
}
type LoginReq struct {
	g.Meta   `path:"/auth/login" method:"post" tags:"账号"`
	Email    string `json:"email" v:"required"`
	Password string `json:"password" v:"required"`
}
type MeReq struct {
	g.Meta `path:"/auth/me" method:"get" tags:"账号"`
}
type LogoutReq struct {
	g.Meta `path:"/auth/logout" method:"post" tags:"账号"`
}
type CatalogReq struct {
	g.Meta `path:"/marketplace" method:"get" tags:"广场"`
}
type AcquireReq struct {
	g.Meta `path:"/marketplace/acquire" method:"post" tags:"广场"`
	ID     string `json:"id" v:"required"`
}
type SubscribeReq struct {
	g.Meta  `path:"/marketplace/subscribe" method:"post" tags:"广场"`
	ID      string `json:"id" v:"required"`
	Enabled bool   `json:"enabled"`
}
type PullReq struct {
	g.Meta `path:"/sync" method:"get" tags:"同步"`
}
type PushReq struct {
	g.Meta           `path:"/sync" method:"post" tags:"同步"`
	Skill            contract.Skill `json:"skill"`
	ExpectedRevision int64          `json:"expectedRevision"`
}
type PublishReq struct {
	g.Meta `path:"/publications" method:"post" tags:"发布"`
	Skill  contract.Skill `json:"skill"`
}
type PublicationsReq struct {
	g.Meta `path:"/publications" method:"get" tags:"发布"`
}
type NotificationsReq struct {
	g.Meta `path:"/notifications" method:"get" tags:"消息"`
}
type ReadReq struct {
	g.Meta `path:"/notifications/read" method:"post" tags:"消息"`
	ID     string `json:"id" v:"required"`
}
type ReviewsReq struct {
	g.Meta `path:"/admin/reviews" method:"get" tags:"管理"`
}
type ReviewReq struct {
	g.Meta `path:"/admin/reviews" method:"post" tags:"管理"`
	ID     string `json:"id" v:"required"`
	Status string `json:"status" v:"required"`
	Reason string `json:"reason"`
}
type AnnounceReq struct {
	g.Meta `path:"/admin/announcements" method:"post" tags:"管理"`
	Title  string `json:"title" v:"required"`
	Body   string `json:"body" v:"required"`
}
