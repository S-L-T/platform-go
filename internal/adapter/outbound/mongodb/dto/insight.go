package dto

import (
	"github.com/S-L-T/platform-go-challenge/internal/core/domain"
)

type Insight struct {
	AssetBase
	Data string `bson:"data,omitempty"`
}

func (i Insight) ToDomain() (domain.Asset, error) {
	domainAsset, err := i.AssetBase.ToDomain()
	if err != nil {
		return domain.BarChart{}, err
	}

	return domain.Insight{
		Asset: domainAsset,
		Data:  i.Data,
	}, nil
}
