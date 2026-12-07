package platform

import "github.com/zalando/go-keyring"

var ErrCredentialNotFound = keyring.ErrNotFound

// Credentials isolates the operating-system vault from application use cases.
type Credentials interface {
	Get(account string) (string, error)
	Set(account, token string) error
	Delete(account string) error
}

type SystemCredentials struct{}

func (SystemCredentials) Get(account string) (string, error) {
	return keyring.Get("SkillHub", account)
}
func (SystemCredentials) Set(account, token string) error {
	return keyring.Set("SkillHub", account, token)
}
func (SystemCredentials) Delete(account string) error {
	err := keyring.Delete("SkillHub", account)
	if err == keyring.ErrNotFound {
		return nil
	}
	return err
}
