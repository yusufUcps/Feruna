package service

import (
	"github.com/yusufUcps/Feruna/internal/app/account/repository"
	userRepository "github.com/yusufUcps/Feruna/internal/app/user/repository"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/jwt"
	"gorm.io/gorm"
)

type AccountService interface {
	RegisterAccount(request *web.RegisterUserRequest) (*web.RegisterAccountResponse, error)
	Login(request *web.LoginUserRequest) (*web.UserLoginResponse, error)
	RefreshToken(request *web.AccessTokenRequest) (*web.UserLoginResponse, error)
}

type AccountServiceImpl struct {
	DB                *gorm.DB
	AccountRepository repository.AccountRepository
	UserRepository    userRepository.UserRepository
	JWTService        jwt.Jwt
}

func NewAccountService(db *gorm.DB, accountRepository repository.AccountRepository, userRepository userRepository.UserRepository, jwtService jwt.Jwt) AccountService {
	return &AccountServiceImpl{
		DB:                db,
		AccountRepository: accountRepository,
		UserRepository:    userRepository,
		JWTService:        jwtService,
	}
}
