package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"skillhub/apps/server/internal/component"
	"skillhub/apps/server/internal/controller"
	"skillhub/apps/server/internal/dao"
	"skillhub/apps/server/internal/logic"
	"skillhub/internal/identity"
)

type Config struct {
	Addr, DataDir, OSSRegion, OSSEndpoint, OSSBucket, AdminEmail, AdminPassword string
	Seed                                                                        bool
}
type Server struct {
	HTTP  *ghttp.Server
	Store *dao.Store
	Logic *logic.Cloud
}

func New(ctx context.Context, cfg Config) (*Server, error) {
	db, e := dao.Open(ctx, filepath.Join(cfg.DataDir, "cloud.db"))
	if e != nil {
		return nil, e
	}
	var objects component.Objects = &component.LocalObjects{Root: filepath.Join(cfg.DataDir, "objects")}
	if cfg.OSSBucket != "" {
		objects, e = component.NewOSS(cfg.OSSRegion, cfg.OSSEndpoint, cfg.OSSBucket)
		if e != nil {
			_ = db.Close(ctx)
			return nil, e
		}
	}
	cloud := &logic.Cloud{Store: db, Objects: objects}
	if e = cloud.Bootstrap(ctx, cfg.AdminEmail, cfg.AdminPassword, cfg.Seed); e != nil {
		_ = db.Close(ctx)
		return nil, e
	}
	s := ghttp.GetServer("skillhub-" + identity.New())
	s.SetAddr(cfg.Addr)
	s.SetReadTimeout(30 * time.Second)
	s.SetMaxHeaderBytes(16 << 10)
	s.SetClientMaxBodySize(64 << 20)
	s.SetDumpRouterMap(false)
	s.SetAccessLogEnabled(false)
	s.SetErrorStack(false)
	s.SetGraceful(false)
	api := &controller.API{Cloud: cloud}
	s.Group("/api/v1", func(group *ghttp.RouterGroup) { group.Middleware(controller.Middleware); group.Bind(api) })
	s.BindHandler("GET:/api/v1/events", api.Events)
	s.BindHandler("GET:/health", func(r *ghttp.Request) {
		if err := db.DB.PingMaster(); err != nil {
			r.Response.WriteStatus(503)
			return
		}
		r.Response.WriteJson(map[string]string{"status": "ok", "version": "0.1.0"})
	})
	return &Server{s, db, cloud}, nil
}
func Environment() Config {
	dir := os.Getenv("SKILLHUB_SERVER_DATA")
	if dir == "" {
		dir = ".data/server"
	}
	addr := os.Getenv("SKILLHUB_SERVER_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	return Config{Addr: addr, DataDir: dir, OSSRegion: os.Getenv("OSS_REGION"), OSSEndpoint: os.Getenv("OSS_ENDPOINT"), OSSBucket: os.Getenv("OSS_BUCKET"), AdminEmail: os.Getenv("SKILLHUB_ADMIN_EMAIL"), AdminPassword: os.Getenv("SKILLHUB_ADMIN_PASSWORD"), Seed: os.Getenv("SKILLHUB_SEED_EXAMPLES") == "1"}
}
func (s *Server) Close(ctx context.Context) error {
	httpErr := s.HTTP.Shutdown()
	dbErr := s.Store.Close(ctx)
	if httpErr != nil {
		return fmt.Errorf("shutdown HTTP: %w", httpErr)
	}
	return dbErr
}
