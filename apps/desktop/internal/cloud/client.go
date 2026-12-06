package cloud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"skillhub/contract"
)

const DefaultURL = "http://127.0.0.1:8080"

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

type Client struct {
	mu          sync.RWMutex
	base, token string
	http        *http.Client
	changed     chan struct{}
}

func New(base, token string) *Client {
	return &Client{base: strings.TrimRight(base, "/"), token: token, http: &http.Client{Timeout: 30 * time.Second}, changed: make(chan struct{})}
}
func ValidURL(raw string) error {
	u, e := url.Parse(raw)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("请输入有效的云端服务地址")
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return errors.New("云端服务地址必须使用 HTTP 或 HTTPS")
	}
	return nil
}
func (c *Client) Configure(base, token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.base = strings.TrimRight(base, "/")
	c.token = token
	close(c.changed)
	c.changed = make(chan struct{})
}
func (c *Client) Config() (string, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.base, c.token
}
func (c *Client) Do(ctx context.Context, method, p string, in, out any) error {
	base, t := c.Config()
	var body io.Reader
	if in != nil {
		b, e := json.Marshal(in)
		if e != nil {
			return e
		}
		body = bytes.NewReader(b)
	}
	req, e := http.NewRequestWithContext(ctx, method, base+"/api/v1"+p, body)
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/json")
	if t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
	r, e := c.http.Do(req)
	if e != nil {
		return fmt.Errorf("无法连接云端服务：%w", e)
	}
	defer r.Body.Close()
	b, e := io.ReadAll(io.LimitReader(r.Body, 70<<20))
	if e != nil {
		return e
	}
	var envelope struct {
		Data  json.RawMessage `json:"data"`
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if e = json.Unmarshal(b, &envelope); e != nil {
		return fmt.Errorf("云端响应无法解析（HTTP %d）", r.StatusCode)
	}
	if r.StatusCode >= 400 {
		msg := envelope.Error.Message
		if msg == "" {
			msg = http.StatusText(r.StatusCode)
		}
		return &Error{r.StatusCode, msg}
	}
	if out != nil {
		return json.Unmarshal(envelope.Data, out)
	}
	return nil
}
func (c *Client) Watch(ctx context.Context, notify func(contract.Event)) {
	backoff := time.Second
	for {
		if ctx.Err() != nil {
			return
		}
		c.mu.RLock()
		base, token, changed := c.base, c.token, c.changed
		c.mu.RUnlock()
		if token == "" {
			select {
			case <-ctx.Done():
				return
			case <-changed:
				continue
			}
		}
		u, e := url.Parse(base)
		if e != nil {
			return
		}
		if u.Scheme == "https" {
			u.Scheme = "wss"
		} else {
			u.Scheme = "ws"
		}
		u.Path = strings.TrimRight(u.Path, "/") + "/api/v1/events"
		head := http.Header{}
		head.Set("Authorization", "Bearer "+token)
		connectionCtx, cancel := context.WithCancel(ctx)
		go func() {
			select {
			case <-connectionCtx.Done():
			case <-changed:
				cancel()
			}
		}()
		conn, _, e := websocket.Dial(connectionCtx, u.String(), &websocket.DialOptions{HTTPHeader: head, HTTPClient: c.http})
		if e == nil {
			backoff = time.Second
			conn.SetReadLimit(1 << 20)
			for {
				var ev contract.Event
				e = wsjson.Read(connectionCtx, conn, &ev)
				if e != nil {
					break
				}
				notify(ev)
			}
			_ = conn.CloseNow()
		}
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-changed:
			backoff = time.Second
			continue
		case <-time.After(backoff):
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}
