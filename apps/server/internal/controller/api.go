package controller

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"skillhub/apps/server/api/v1"
	"skillhub/apps/server/internal/model"
	"skillhub/apps/server/internal/service"
	"skillhub/contract"
	"skillhub/internal/identity"
)

type API struct {
	Cloud       service.Cloud
	connections atomic.Int32
}

func token(ctx context.Context) string {
	return strings.TrimPrefix(ghttp.RequestFromCtx(ctx).Header.Get("Authorization"), "Bearer ")
}
func (c *API) actor(ctx context.Context) (contract.User, error) {
	return c.Cloud.Authenticate(ctx, token(ctx))
}
func response(data any, e error) (*v1.DataRes, error) { return &v1.DataRes{Data: data}, e }
func (c *API) Register(ctx context.Context, r *v1.RegisterReq) (*v1.DataRes, error) {
	x, e := c.Cloud.Register(ctx, contract.Credentials{Email: r.Email, Password: r.Password, Name: r.Name})
	return response(x, e)
}
func (c *API) Login(ctx context.Context, r *v1.LoginReq) (*v1.DataRes, error) {
	x, e := c.Cloud.Login(ctx, contract.Credentials{Email: r.Email, Password: r.Password})
	return response(x, e)
}
func (c *API) Me(ctx context.Context, _ *v1.MeReq) (*v1.DataRes, error) {
	x, e := c.actor(ctx)
	return response(x, e)
}
func (c *API) Logout(ctx context.Context, _ *v1.LogoutReq) (*v1.DataRes, error) {
	_, e := c.actor(ctx)
	if e != nil {
		return nil, e
	}
	return response(true, c.Cloud.Logout(ctx, token(ctx)))
}
func (c *API) Catalog(ctx context.Context, _ *v1.CatalogReq) (*v1.DataRes, error) {
	x, e := c.Cloud.Catalog(ctx)
	return response(x, e)
}
func (c *API) Acquire(ctx context.Context, r *v1.AcquireReq) (*v1.DataRes, error) {
	x, e := c.Cloud.Acquire(ctx, r.ID)
	return response(x, e)
}
func (c *API) Subscribe(ctx context.Context, r *v1.SubscribeReq) (*v1.DataRes, error) {
	u, e := c.actor(ctx)
	if e != nil {
		return nil, e
	}
	return response(true, c.Cloud.Subscribe(ctx, u, r.ID, r.Enabled))
}
func (c *API) Pull(ctx context.Context, _ *v1.PullReq) (*v1.DataRes, error) {
	u, e := c.actor(ctx)
	if e != nil {
		return nil, e
	}
	x, e := c.Cloud.Pull(ctx, u)
	return response(x, e)
}
func (c *API) Push(ctx context.Context, r *v1.PushReq) (*v1.DataRes, error) {
	u, e := c.actor(ctx)
	if e != nil {
		return nil, e
	}
	x, e := c.Cloud.Push(ctx, u, contract.SyncPush{Skill: r.Skill, ExpectedRevision: r.ExpectedRevision})
	return response(x, e)
}
func (c *API) Publish(ctx context.Context, r *v1.PublishReq) (*v1.DataRes, error) {
	u, e := c.actor(ctx)
	if e != nil {
		return nil, e
	}
	x, e := c.Cloud.Publish(ctx, u, r.Skill)
	return response(x, e)
}
func (c *API) Publications(ctx context.Context, _ *v1.PublicationsReq) (*v1.DataRes, error) {
	u, e := c.actor(ctx)
	if e != nil {
		return nil, e
	}
	x, e := c.Cloud.Publications(ctx, u, false)
	return response(x, e)
}
func (c *API) Reviews(ctx context.Context, _ *v1.ReviewsReq) (*v1.DataRes, error) {
	u, e := c.actor(ctx)
	if e != nil {
		return nil, e
	}
	x, e := c.Cloud.Publications(ctx, u, true)
	return response(x, e)
}
func (c *API) Review(ctx context.Context, r *v1.ReviewReq) (*v1.DataRes, error) {
	u, e := c.actor(ctx)
	if e != nil {
		return nil, e
	}
	return response(true, c.Cloud.Review(ctx, u, r.ID, r.Status, r.Reason))
}
func (c *API) Announce(ctx context.Context, r *v1.AnnounceReq) (*v1.DataRes, error) {
	u, e := c.actor(ctx)
	if e != nil {
		return nil, e
	}
	return response(true, c.Cloud.Announce(ctx, u, r.Title, r.Body))
}
func (c *API) Notifications(ctx context.Context, _ *v1.NotificationsReq) (*v1.DataRes, error) {
	u, e := c.actor(ctx)
	if e != nil {
		return nil, e
	}
	x, e := c.Cloud.Notifications(ctx, u)
	return response(x, e)
}
func (c *API) Read(ctx context.Context, r *v1.ReadReq) (*v1.DataRes, error) {
	u, e := c.actor(ctx)
	if e != nil {
		return nil, e
	}
	return response(true, c.Cloud.Read(ctx, u, r.ID))
}

func Middleware(r *ghttp.Request) {
	id := identity.New()
	r.Response.Header().Set("X-Request-ID", id)
	r.Response.Header().Set("X-Content-Type-Options", "nosniff")
	r.Middleware.Next()
	if r.Response.BufferLength() > 0 {
		return
	}
	err := r.GetError()
	if err != nil {
		status := 500
		code := "INTERNAL_ERROR"
		message := "服务暂时不可用"
		var appErr *model.Error
		if errors.As(err, &appErr) {
			status = appErr.Status
			code = appErr.Code
			message = appErr.Message
		} else if gerror.Code(err).Code() == 51 {
			status = 400
			code = "INVALID_ARGUMENT"
			message = "请求参数不正确"
		} else {
			slog.Error("request failed", "request_id", id, "error", err)
		}
		r.Response.WriteStatus(status, map[string]any{"error": map[string]string{"code": code, "message": message}, "requestId": id})
		return
	}
	r.Response.WriteJson(r.GetHandlerResponse())
}

// Events replays durable notifications; the client upserts their stable IDs.
func (c *API) Events(r *ghttp.Request) {
	ctx := r.Context()
	t := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	u, err := c.Cloud.Authenticate(ctx, t)
	if err != nil {
		r.Response.WriteStatus(http.StatusUnauthorized)
		return
	}
	if r.Header.Get("Origin") != "" {
		r.Response.WriteStatus(http.StatusForbidden)
		return
	}
	if c.connections.Add(1) > 128 {
		c.connections.Add(-1)
		r.Response.WriteStatus(503)
		return
	}
	defer c.connections.Add(-1)
	conn, err := websocket.Accept(r.Response.Writer, r.Request, &websocket.AcceptOptions{CompressionMode: websocket.CompressionDisabled})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(4096)
	ctx = conn.CloseRead(ctx)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	seen := map[string]bool{}
	for {
		if _, err = c.Cloud.Authenticate(ctx, t); err != nil {
			_ = conn.Close(websocket.StatusPolicyViolation, "session expired")
			return
		}
		ns, e := c.Cloud.Notifications(ctx, u)
		if e != nil {
			return
		}
		for i := len(ns) - 1; i >= 0; i-- {
			n := ns[i]
			if seen[n.ID] {
				continue
			}
			wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			e = wsjson.Write(wctx, conn, contract.Event{ID: n.ID, Type: n.Kind, ResourceID: n.ResourceID, CreatedAt: n.CreatedAt})
			cancel()
			if e != nil {
				return
			}
			seen[n.ID] = true
		}
		if len(seen) > 1000 {
			seen = map[string]bool{}
			for _, n := range ns {
				seen[n.ID] = true
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
