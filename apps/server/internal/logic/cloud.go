package logic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/mail"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"golang.org/x/crypto/bcrypt"
	"skillhub/apps/server/internal/component"
	"skillhub/apps/server/internal/dao"
	"skillhub/apps/server/internal/model"
	"skillhub/apps/server/internal/service"
	"skillhub/contract"
	"skillhub/internal/bundle"
	"skillhub/internal/demo"
	"skillhub/internal/identity"
)

type Cloud struct {
	Store   *dao.Store
	Objects component.Objects
}

var _ service.Cloud = (*Cloud)(nil)

func tokenHash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
func (c *Cloud) Register(ctx context.Context, in contract.Credentials) (contract.Auth, error) {
	return c.createUser(ctx, in, "user")
}
func (c *Cloud) createUser(ctx context.Context, in contract.Credentials, role string) (contract.Auth, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if _, e := mail.ParseAddress(in.Email); e != nil || len(in.Email) > 254 {
		return contract.Auth{}, model.Invalid("邮箱格式不正确")
	}
	if len(in.Password) < 10 || len(in.Password) > 72 {
		return contract.Auth{}, model.Invalid("密码长度需为 10–72 字节")
	}
	if strings.TrimSpace(in.Name) == "" {
		in.Name = strings.Split(in.Email, "@")[0]
	}
	if len(in.Name) > 120 {
		return contract.Auth{}, model.Invalid("昵称过长")
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if e != nil {
		return contract.Auth{}, e
	}
	u := contract.User{ID: identity.New(), Email: in.Email, Name: in.Name, Role: role}
	e = c.Store.Exec(ctx, "INSERT INTO users(id,email,password,name,role,created_at) VALUES(?,?,?,?,?,?)", u.ID, u.Email, string(hash), u.Name, u.Role, identity.Now())
	if e != nil {
		row, checkErr := c.Store.One(ctx, "SELECT id FROM users WHERE email=?", u.Email)
		if checkErr == nil && !row.IsEmpty() {
			return contract.Auth{}, model.Fail(409, "EMAIL_EXISTS", "邮箱已注册")
		}
		return contract.Auth{}, e
	}
	return c.session(ctx, u)
}
func (c *Cloud) session(ctx context.Context, u contract.User) (contract.Auth, error) {
	t := identity.Token()
	e := c.Store.Exec(ctx, "INSERT INTO sessions(token_hash,user_id,expires_at) VALUES(?,?,?)", tokenHash(t), u.ID, time.Now().UTC().Add(30*24*time.Hour).Format(time.RFC3339Nano))
	return contract.Auth{Token: t, User: u}, e
}
func (c *Cloud) Login(ctx context.Context, in contract.Credentials) (contract.Auth, error) {
	r, e := c.Store.One(ctx, "SELECT * FROM users WHERE email=?", strings.ToLower(strings.TrimSpace(in.Email)))
	if e != nil {
		return contract.Auth{}, e
	}
	if r.IsEmpty() || bcrypt.CompareHashAndPassword([]byte(r["password"].String()), []byte(in.Password)) != nil {
		return contract.Auth{}, model.Fail(401, "LOGIN_FAILED", "邮箱或密码不正确")
	}
	return c.session(ctx, contract.User{ID: r["id"].String(), Email: r["email"].String(), Name: r["name"].String(), Role: r["role"].String()})
}
func (c *Cloud) Authenticate(ctx context.Context, token string) (contract.User, error) {
	r, e := c.Store.One(ctx, "SELECT u.* FROM users u JOIN sessions s ON s.user_id=u.id WHERE s.token_hash=? AND s.expires_at>?", tokenHash(token), identity.Now())
	if e != nil {
		return contract.User{}, e
	}
	if r.IsEmpty() {
		return contract.User{}, model.Unauthorized()
	}
	return contract.User{ID: r["id"].String(), Email: r["email"].String(), Name: r["name"].String(), Role: r["role"].String()}, nil
}
func (c *Cloud) Logout(ctx context.Context, token string) error {
	return c.Store.Exec(ctx, "DELETE FROM sessions WHERE token_hash=?", tokenHash(token))
}
func (c *Cloud) object(ctx context.Context, s contract.Skill) (string, error) {
	b, e := json.Marshal(s)
	if e != nil {
		return "", e
	}
	key := "bundles/" + identity.New() + ".json"
	return key, c.Objects.Put(ctx, key, b)
}
func (c *Cloud) skill(ctx context.Context, key string) (contract.Skill, error) {
	b, e := c.Objects.Get(ctx, key)
	var s contract.Skill
	if e == nil {
		e = json.Unmarshal(b, &s)
	}
	return s, e
}
func (c *Cloud) Pull(ctx context.Context, u contract.User) ([]contract.SyncRecord, error) {
	rows, e := c.Store.All(ctx, "SELECT * FROM cloud_skills WHERE user_id=? ORDER BY updated_at DESC", u.ID)
	if e != nil {
		return nil, e
	}
	out := []contract.SyncRecord{}
	for _, r := range rows {
		s, e := c.skill(ctx, r["object_key"].String())
		if e != nil {
			return nil, e
		}
		out = append(out, contract.SyncRecord{Skill: s, Revision: r["revision"].Int64(), UpdatedAt: r["updated_at"].String()})
	}
	return out, nil
}
func (c *Cloud) Push(ctx context.Context, u contract.User, in contract.SyncPush) (contract.SyncRecord, error) {
	if in.Skill.Tags == nil {
		in.Skill.Tags = []string{}
	}
	if in.Skill.Channels == nil {
		in.Skill.Channels = []string{}
	}
	if e := bundle.Validate(in.Skill); e != nil {
		return contract.SyncRecord{}, model.Invalid(e.Error())
	}
	if len(in.Skill.ID) > 128 || in.Skill.ID == "" {
		return contract.SyncRecord{}, model.Invalid("无效 Skill ID")
	}
	in.Skill.Hash = bundle.Hash(in.Skill)
	key, e := c.object(ctx, in.Skill)
	if e != nil {
		return contract.SyncRecord{}, e
	}
	now := identity.Now()
	revision := in.ExpectedRevision + 1
	e = c.Store.DB.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		r, e := tx.GetOne("SELECT revision,content_hash FROM cloud_skills WHERE user_id=? AND skill_id=?", u.ID, in.Skill.ID)
		if e != nil {
			return e
		}
		if !r.IsEmpty() && r["content_hash"].String() == in.Skill.Hash {
			revision = r["revision"].Int64()
			return nil
		}
		if (r.IsEmpty() && in.ExpectedRevision != 0) || (!r.IsEmpty() && r["revision"].Int64() != in.ExpectedRevision) {
			return model.Fail(409, "SYNC_CONFLICT", "云端版本已变化，请处理冲突")
		}
		_, e = tx.Exec("INSERT INTO cloud_skills(user_id,skill_id,revision,object_key,content_hash,updated_at) VALUES(?,?,?,?,?,?) ON CONFLICT(user_id,skill_id) DO UPDATE SET revision=excluded.revision,object_key=excluded.object_key,content_hash=excluded.content_hash,updated_at=excluded.updated_at", u.ID, in.Skill.ID, revision, key, in.Skill.Hash, now)
		return e
	})
	return contract.SyncRecord{Skill: in.Skill, Revision: revision, UpdatedAt: now}, e
}
func (c *Cloud) Publish(ctx context.Context, u contract.User, s contract.Skill) (contract.Publication, error) {
	if s.Tags == nil {
		s.Tags = []string{}
	}
	if s.Channels == nil {
		s.Channels = []string{}
	}
	if s.ID == "" {
		return contract.Publication{}, model.Invalid("缺少 Skill ID")
	}
	if e := bundle.Validate(s); e != nil {
		return contract.Publication{}, model.Invalid(e.Error())
	}
	for _, f := range s.Files {
		if strings.Contains(strings.ToLower(f.Path), ".env") || strings.HasSuffix(f.Path, ".pem") || strings.Contains(f.Content, "-----BEGIN PRIVATE KEY-----") {
			return contract.Publication{}, model.Invalid("发布文件中包含敏感配置或私钥，请先移除")
		}
	}
	s.Hash = bundle.Hash(s)
	s.Author = u.Name
	key, e := c.object(ctx, s)
	if e != nil {
		return contract.Publication{}, e
	}
	p := contract.Publication{ID: identity.New(), SkillID: s.ID, Name: s.Name, Description: s.Description, Version: s.Version, Status: "pending", Author: u.Name, CreatedAt: identity.Now()}
	e = c.Store.DB.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		r, e := tx.GetOne("SELECT id FROM publications WHERE user_id=? AND skill_id=? AND version=? AND status IN ('pending','approved')", u.ID, s.ID, s.Version)
		if e != nil {
			return e
		}
		if !r.IsEmpty() {
			return model.Fail(409, "VERSION_EXISTS", "此版本已提交，请使用新版本号")
		}
		_, e = tx.Exec("INSERT INTO publications(id,user_id,skill_id,name,description,version,object_key,status,author,created_at) VALUES(?,?,?,?,?,?,?,?,?,?)", p.ID, u.ID, s.ID, s.Name, s.Description, s.Version, key, "pending", u.Name, p.CreatedAt)
		return e
	})
	return p, e
}
func (c *Cloud) Publications(ctx context.Context, u contract.User, admin bool) ([]contract.Publication, error) {
	q := "SELECT * FROM publications WHERE user_id=? ORDER BY created_at DESC"
	args := []any{u.ID}
	if admin {
		if u.Role != "admin" {
			return nil, model.Fail(403, "FORBIDDEN", "需要管理员权限")
		}
		q = "SELECT * FROM publications ORDER BY created_at DESC"
		args = nil
	}
	rows, e := c.Store.All(ctx, q, args...)
	if e != nil {
		return nil, e
	}
	out := []contract.Publication{}
	for _, r := range rows {
		p := publication(r)
		s, e := c.skill(ctx, r["object_key"].String())
		if e != nil {
			return nil, e
		}
		p.Skill = &s
		out = append(out, p)
	}
	return out, nil
}
func publication(r gdb.Record) contract.Publication {
	return contract.Publication{ID: r["id"].String(), SkillID: r["skill_id"].String(), Name: r["name"].String(), Description: r["description"].String(), Version: r["version"].String(), Status: r["status"].String(), Reason: r["reason"].String(), Author: r["author"].String(), CreatedAt: r["created_at"].String(), ReviewedAt: r["reviewed_at"].String()}
}
func notify(tx gdb.TX, user, kind, title, body, resource string) error {
	_, e := tx.Exec("INSERT INTO notifications(id,user_id,kind,title,body,resource_id,created_at) VALUES(?,?,?,?,?,?,?)", identity.New(), user, kind, title, body, resource, identity.Now())
	return e
}
func (c *Cloud) Review(ctx context.Context, u contract.User, id, status, reason string) error {
	if u.Role != "admin" {
		return model.Fail(403, "FORBIDDEN", "需要管理员权限")
	}
	if status != "approved" && status != "rejected" && status != "withdrawn" {
		return model.Invalid("无效审核状态")
	}
	if status != "approved" && strings.TrimSpace(reason) == "" {
		return model.Invalid("请填写审核或下架原因")
	}
	return c.Store.DB.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		r, e := tx.GetOne("SELECT * FROM publications WHERE id=?", id)
		if e != nil {
			return e
		}
		if r.IsEmpty() {
			return model.NotFound()
		}
		if (status == "withdrawn" && r["status"].String() != "approved") || (status != "withdrawn" && r["status"].String() != "pending") {
			return model.Fail(409, "INVALID_STATE", "当前状态不允许此操作")
		}
		_, e = tx.Exec("UPDATE publications SET status=?,reason=?,reviewed_at=? WHERE id=?", status, reason, identity.Now(), id)
		if e != nil {
			return e
		}
		_, e = tx.Exec("INSERT INTO audits VALUES(?,?,?,?,?,?)", identity.New(), u.ID, "review:"+status, id, reason, identity.Now())
		if e != nil {
			return e
		}
		if e = notify(tx, r["user_id"].String(), "review", "Skill 审核结果", r["name"].String()+" v"+r["version"].String()+" · "+status+" "+reason, id); e != nil {
			return e
		}
		if status == "approved" {
			subs, e := tx.GetAll("SELECT user_id FROM subscriptions WHERE publisher_id=? AND skill_id=?", r["user_id"].String(), r["skill_id"].String())
			if e != nil {
				return e
			}
			for _, sub := range subs {
				if e = notify(tx, sub["user_id"].String(), "update", r["name"].String()+" 有新版本", "版本 "+r["version"].String()+" 已发布", id); e != nil {
					return e
				}
			}
		}
		return nil
	})
}
func (c *Cloud) Catalog(ctx context.Context) ([]contract.Skill, error) {
	rows, e := c.Store.All(ctx, "SELECT p.*,COALESCE(d.count,0) AS downloads FROM publications p LEFT JOIN downloads d ON d.publication_id=p.id WHERE status='approved' ORDER BY created_at DESC")
	if e != nil {
		return nil, e
	}
	out := []contract.Skill{}
	seen := map[string]bool{}
	for _, r := range rows {
		k := r["user_id"].String() + ":" + r["skill_id"].String()
		if seen[k] {
			continue
		}
		seen[k] = true
		s, e := c.skill(ctx, r["object_key"].String())
		if e != nil {
			return nil, e
		}
		s.ID = r["id"].String()
		s.Source = "marketplace"
		s.UpstreamID = r["user_id"].String() + ":" + r["skill_id"].String()
		s.Author = r["author"].String()
		s.Downloads = r["downloads"].Int()
		s.UpdatedAt = r["created_at"].String()
		out = append(out, s)
	}
	return out, nil
}
func (c *Cloud) Acquire(ctx context.Context, id string) (contract.Skill, error) {
	r, e := c.Store.One(ctx, "SELECT * FROM publications WHERE id=? AND status='approved'", id)
	if e != nil {
		return contract.Skill{}, e
	}
	if r.IsEmpty() {
		return contract.Skill{}, model.NotFound()
	}
	s, e := c.skill(ctx, r["object_key"].String())
	if e != nil {
		return s, e
	}
	e = c.Store.Exec(ctx, "INSERT INTO downloads(publication_id,count) VALUES(?,1) ON CONFLICT(publication_id) DO UPDATE SET count=count+1", id)
	s.ID = id
	s.Source = "marketplace"
	s.UpstreamID = r["user_id"].String() + ":" + r["skill_id"].String()
	return s, e
}
func (c *Cloud) Subscribe(ctx context.Context, u contract.User, id string, enabled bool) error {
	r, e := c.Store.One(ctx, "SELECT * FROM publications WHERE id=? AND status='approved'", id)
	if e != nil {
		return e
	}
	if r.IsEmpty() {
		return model.NotFound()
	}
	if enabled {
		return c.Store.Exec(ctx, "INSERT OR IGNORE INTO subscriptions VALUES(?,?,?)", u.ID, r["user_id"].String(), r["skill_id"].String())
	}
	return c.Store.Exec(ctx, "DELETE FROM subscriptions WHERE user_id=? AND publisher_id=? AND skill_id=?", u.ID, r["user_id"].String(), r["skill_id"].String())
}
func (c *Cloud) Notifications(ctx context.Context, u contract.User) ([]contract.Notification, error) {
	rows, e := c.Store.All(ctx, "SELECT * FROM notifications WHERE user_id=? ORDER BY seq DESC LIMIT 500", u.ID)
	if e != nil {
		return nil, e
	}
	out := []contract.Notification{}
	for _, r := range rows {
		out = append(out, contract.Notification{ID: r["id"].String(), Kind: r["kind"].String(), Title: r["title"].String(), Body: r["body"].String(), ResourceID: r["resource_id"].String(), Read: r["is_read"].Bool(), CreatedAt: r["created_at"].String()})
	}
	return out, nil
}
func (c *Cloud) Read(ctx context.Context, u contract.User, id string) error {
	if id == "all" {
		return c.Store.Exec(ctx, "UPDATE notifications SET is_read=1 WHERE user_id=?", u.ID)
	}
	return c.Store.Exec(ctx, "UPDATE notifications SET is_read=1 WHERE user_id=? AND id=?", u.ID, id)
}
func (c *Cloud) Announce(ctx context.Context, u contract.User, title, body string) error {
	if u.Role != "admin" {
		return model.Fail(403, "FORBIDDEN", "需要管理员权限")
	}
	if title == "" || body == "" || len(body) > 16000 {
		return model.Invalid("请填写标题和不超过 16000 字节的正文")
	}
	return c.Store.DB.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		rows, e := tx.GetAll("SELECT id FROM users")
		if e != nil {
			return e
		}
		for _, r := range rows {
			if e = notify(tx, r["id"].String(), "announcement", title, body, ""); e != nil {
				return e
			}
		}
		_, e = tx.Exec("INSERT INTO audits VALUES(?,?,?,?,?,?)", identity.New(), u.ID, "announcement", identity.New(), title, identity.Now())
		return e
	})
}

// Bootstrap creates only an explicitly configured administrator and optional examples.
func (c *Cloud) Bootstrap(ctx context.Context, email, password string, seed bool) error {
	if email != "" && password != "" {
		r, e := c.Store.One(ctx, "SELECT id FROM users WHERE email=?", strings.ToLower(email))
		if e != nil {
			return e
		}
		if r.IsEmpty() {
			a, e := c.createUser(ctx, contract.Credentials{Email: email, Password: password, Name: "管理员"}, "admin")
			if e != nil {
				return e
			}
			if e = c.Logout(ctx, a.Token); e != nil {
				return e
			}
		}
	}
	if !seed {
		return nil
	}
	r, e := c.Store.One(ctx, "SELECT id FROM users WHERE id='skillhub-examples'")
	if e != nil {
		return e
	}
	if !r.IsEmpty() {
		return nil
	}
	if e = c.Store.Exec(ctx, "INSERT INTO users VALUES(?,?,?,?,?,?)", "skillhub-examples", "examples@skillhub.invalid", "disabled", "SkillHub 官方", "user", identity.Now()); e != nil {
		return e
	}
	starters := demo.Skills()
	for i := len(starters) - 1; i >= 0; i-- {
		s := starters[i]
		key, e := c.object(ctx, s)
		if e != nil {
			return e
		}
		if e = c.Store.Exec(ctx, "INSERT INTO publications(id,user_id,skill_id,name,description,version,object_key,status,author,created_at,reviewed_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)", "public-"+s.Name, "skillhub-examples", s.ID, s.Name, s.Description, s.Version, key, "approved", "SkillHub 官方", identity.Now(), identity.Now()); e != nil {
			return e
		}
	}
	return nil
}
