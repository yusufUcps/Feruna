package database

import (
	"fmt"

	"github.com/yusufUcps/Feruna/configs"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func NewMySQLConnection(config *configs.MySQLConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%v:%v@tcp(%v:%v)/%v?charset=utf8mb4&parseTime=True&loc=Local",
		config.Username,
		config.Password,
		config.Host,
		config.Port,
		config.Database)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	migration(db)

	return db, nil
}

func migration(db *gorm.DB) {
	db.AutoMigrate(
		&domain.Account{},
		&domain.User{},
		&domain.Attribute{},
		&domain.BeastDex{},
		&domain.BeastDexAtt{},
		&domain.BeastDexWeaknessAtt{},
		&domain.SkillDex{},
		&domain.SkillDexAtt{},
		&domain.Beast{},
		&domain.Skill{},
		&domain.Effect{},
		&domain.EffectLine{},
		&domain.TechniqueDex{},
		&domain.TechniqueDexAtt{},
		&domain.Technique{},
		&domain.ItemDex{},
		&domain.ItemsAtt{},
		&domain.ItemEffect{},
		&domain.ItemRecipe{},
		&domain.ItemIngredient{},
		&domain.Dungeon{},
		&domain.MonsterDungeon{},
		&domain.MonsterDrop{},
		&domain.DropItem{},
		&domain.DungeonHistory{},
		&domain.EvolveRecipe{},
		&domain.EvolveItem{},
		&domain.HistoryItems{},
		&domain.Storage{},
		&domain.StorageBeastRecipe{},
		&domain.StorageItemRecipe{},
	)
}
