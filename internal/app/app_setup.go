package app

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/app/account"
	"github.com/yusufUcps/Feruna/internal/app/attribute"
	"github.com/yusufUcps/Feruna/internal/app/beast"
	"github.com/yusufUcps/Feruna/internal/app/beast_dex"
	"github.com/yusufUcps/Feruna/internal/app/efect"
	"github.com/yusufUcps/Feruna/internal/app/evolve_recipe"
	"github.com/yusufUcps/Feruna/internal/app/item_dex"
	"github.com/yusufUcps/Feruna/internal/app/item_recipe"
	"github.com/yusufUcps/Feruna/internal/app/skill_dex"
	"github.com/yusufUcps/Feruna/internal/app/storage"
	"github.com/yusufUcps/Feruna/internal/app/technique"
	"github.com/yusufUcps/Feruna/internal/app/technique_dex"
	"github.com/yusufUcps/Feruna/internal/app/user"
	"github.com/yusufUcps/Feruna/internal/middleware"
	"github.com/yusufUcps/Feruna/internal/pkg/cloudinary"
	"github.com/yusufUcps/Feruna/internal/pkg/jwt"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
	"gorm.io/gorm"
)

func AppSetup(db *gorm.DB, e *echo.Echo, validate *validator.Validate, openAi openai.OpenAi, cloudinaryUploader cloudinary.CloudinaryUploader, jwtService jwt.Jwt, middlewareService middleware.Middleware) {
	_ = openAi
	_ = cloudinaryUploader
	_ = jwtService

	account.AccountSetup(db, e, validate, jwtService)
	user.UserSetup(db, e, validate, middlewareService)
	attribute.AttributeSetup(db, e, validate)
	beast.BeastSetup(db, e, validate, middlewareService)
	beastdex.BeastDexSetup(db, e, validate, openAi)
	evolverecipe.EvolveRecipeSetup(db, e, validate, openAi, middlewareService)
	efect.EfectSetup(db, e, validate)
	itemdex.ItemDexSetup(db, e, validate, openAi)
	itemrecipe.ItemRecipeSetup(db, e, validate, openAi, middlewareService)
	storage.StorageSetup(db, e, validate)
	technique.TechniqueSetup(db, e, validate, middlewareService)
	techniquedex.TechniqueDexSetup(db, e, validate, openAi)
	skilldex.SkillDexSetup(db, e, validate)
}
