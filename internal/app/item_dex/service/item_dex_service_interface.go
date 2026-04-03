package service

import (
	"github.com/yusufUcps/Feruna/internal/app/item_dex/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

type ItemDexService interface {
	CreateItemDex(request *web.CreateItemDexRequest) (*domain.ItemDex, error)
	UpdateItemDex(itemDexID uint, request *web.UpdateItemDexRequest) (*domain.ItemDex, error)
	DeleteItemDex(itemDexID uint) error
	GetItemDexByID(itemDexID uint) (*domain.ItemDex, error)
	GetAllItemDex() ([]domain.ItemDex, error)
}

type ItemDexServiceImpl struct {
	ItemDexRepository repository.ItemDexRepository
}

func NewItemDexService(itemDexRepository repository.ItemDexRepository) ItemDexService {
	return &ItemDexServiceImpl{
		ItemDexRepository: itemDexRepository,
	}
}
