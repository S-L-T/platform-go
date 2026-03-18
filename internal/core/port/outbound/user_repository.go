package outbound

import "github.com/S-L-T/platform-go-challenge/internal/core/domain"

type UserRepository interface {
	GetByUserID(userID DataSourceID) (domain.User, error)
	Patch(request PatchData) error
}

type PatchData struct {
	ID     DataSourceID
	Fields map[string]interface{}
}
