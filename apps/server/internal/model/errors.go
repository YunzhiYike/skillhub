package model

import "fmt"

type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string                    { return e.Message }
func Fail(status int, code, message string) error { return &Error{status, code, message} }
func Invalid(message string) error                { return Fail(400, "INVALID_ARGUMENT", message) }
func NotFound() error                             { return Fail(404, "NOT_FOUND", "内容不存在或无权访问") }
func Unauthorized() error                         { return Fail(401, "UNAUTHENTICATED", "请先登录云端账号") }
func Internal(err error) error                    { return fmt.Errorf("服务操作失败: %w", err) }
