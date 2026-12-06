package service

import (
	"context"
	"skillhub/contract"
)

type Cloud interface {
	Register(context.Context, contract.Credentials) (contract.Auth, error)
	Login(context.Context, contract.Credentials) (contract.Auth, error)
	Authenticate(context.Context, string) (contract.User, error)
	Logout(context.Context, string) error
	Catalog(context.Context) ([]contract.Skill, error)
	Acquire(context.Context, string) (contract.Skill, error)
	Pull(context.Context, contract.User) ([]contract.SyncRecord, error)
	Push(context.Context, contract.User, contract.SyncPush) (contract.SyncRecord, error)
	Publish(context.Context, contract.User, contract.Skill) (contract.Publication, error)
	Publications(context.Context, contract.User, bool) ([]contract.Publication, error)
	Review(context.Context, contract.User, string, string, string) error
	Subscribe(context.Context, contract.User, string, bool) error
	Notifications(context.Context, contract.User) ([]contract.Notification, error)
	Read(context.Context, contract.User, string) error
	Announce(context.Context, contract.User, string, string) error
}
