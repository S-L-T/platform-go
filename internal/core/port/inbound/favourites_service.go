package inbound

import (
	"github.com/S-L-T/platform-go-challenge/internal/core/domain"
	port "github.com/S-L-T/platform-go-challenge/internal/core/port/outbound"
)

type FavouritesService interface {
	GetUserFavourites(
		userID port.DataSourceID,
	) ([]domain.Asset, error)

	MarkAssetAsUserFavourite(
		userID port.DataSourceID,
		assetID port.DataSourceID,
	) error

	UnmarkAssetAsUserFavourite(
		userID port.DataSourceID,
		assetID port.DataSourceID,
	) error

	UpdateAssetDescription(
		userID port.DataSourceID,
		assetID port.DataSourceID,
		newDescription string,
	) error
}
