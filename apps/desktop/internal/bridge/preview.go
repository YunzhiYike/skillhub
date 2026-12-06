package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"
)

// PreviewServer is an explicit development-only adapter to the exact Go bridge.
// It is never started by the packaged desktop app and binds to loopback only.
func PreviewServer(ctx context.Context, a *App) error {
	h := http.NewServeMux()
	h.HandleFunc("/local/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method != "POST" || r.Header.Get("X-SkillHub-Preview") != "1" {
			http.Error(w, "forbidden", 403)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://127.0.0.1:5173" && origin != "http://localhost:5173" {
			http.Error(w, "forbidden origin", 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
		var args []json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&args); err != nil {
			http.Error(w, "invalid request", 400)
			return
		}
		method := reflect.ValueOf(a).MethodByName(strings.TrimPrefix(r.URL.Path, "/local/"))
		if !method.IsValid() {
			http.NotFound(w, r)
			return
		}
		typ := method.Type()
		if typ.NumIn() != len(args) {
			http.Error(w, "invalid arguments", 400)
			return
		}
		values := make([]reflect.Value, len(args))
		for i, b := range args {
			v := reflect.New(typ.In(i))
			if err := json.Unmarshal(b, v.Interface()); err != nil {
				http.Error(w, "invalid argument", 400)
				return
			}
			values[i] = v.Elem()
		}
		result := method.Call(values)
		var data any
		var err error
		for _, v := range result {
			if v.Type().Implements(reflect.TypeFor[error]()) {
				if !v.IsNil() {
					err = v.Interface().(error)
				}
			} else {
				data = v.Interface()
			}
		}
		if err != nil {
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	})
	s := &http.Server{Addr: "127.0.0.1:34116", Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 35 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		stop, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.Shutdown(stop)
	}()
	fmt.Println("SkillHub development bridge: http://127.0.0.1:34116")
	err := s.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
