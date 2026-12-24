package service

import (
	"context"
	"log"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/pkg/aktivitas"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/modules/auth/dto"
	authRepo "github.com/Caknoooo/go-gin-clean-starter/modules/auth/repository"
	"github.com/Caknoooo/go-gin-clean-starter/modules/user/repository"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/helpers"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Akun dibuat oleh Sudin lewat modul akun; tidak ada pendaftaran mandiri.
type AuthService interface {
	Login(ctx context.Context, req dto.LoginRequest, perangkat string) (dto.TokenResponse, error)
	RefreshToken(ctx context.Context, req dto.RefreshTokenRequest) (dto.TokenResponse, error)
	Logout(ctx context.Context, userId string) error
}

type authService struct {
	userRepository         repository.UserRepository
	refreshTokenRepository authRepo.RefreshTokenRepository
	jwtService             JWTService
	db                     *gorm.DB
}

func NewAuthService(
	userRepo repository.UserRepository,
	refreshTokenRepo authRepo.RefreshTokenRepository,
	jwtService JWTService,
	db *gorm.DB,
) AuthService {
	return &authService{
		userRepository:         userRepo,
		refreshTokenRepository: refreshTokenRepo,
		jwtService:             jwtService,
		db:                     db,
	}
}

// hashPalsu dibandingkan saat akun tidak ada, supaya lama jawaban tidak membedakannya dari password salah.
var hashPalsu, _ = helpers.HashPassword("akun-tidak-ada")

var errKredensial = &utils.HTTPError{Status: 401, Message: "nama pengguna/email atau password salah"}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest, perangkat string) (dto.TokenResponse, error) {
	var user entities.User
	var err error
	switch {
	case req.Username != "":
		user, err = s.userRepository.GetUserByUsername(ctx, s.db, req.Username)
	case req.Email != "":
		user, err = s.userRepository.GetUserByEmail(ctx, s.db, req.Email)
	default:
		return dto.TokenResponse{}, utils.ErrBadRequest("isi nama pengguna atau email")
	}
	if err != nil {
		// Pesan sama dengan password salah supaya keberadaan email tidak terungkap.
		_, _ = helpers.CheckPassword(hashPalsu, []byte(req.Password))
		return dto.TokenResponse{}, errKredensial
	}
	if ok, _ := helpers.CheckPassword(user.Password, []byte(req.Password)); !ok {
		return dto.TokenResponse{}, errKredensial
	}
	if !user.IsAktif {
		return dto.TokenResponse{}, utils.ErrForbidden("akun dinonaktifkan, hubungi Sudin")
	}
	// Riwayat masuk (layar U1) memakai log aktivitas.
	if err := aktivitas.Catat(s.db.WithContext(ctx), user.ID, "auth.masuk", "user", user.ID, perangkat); err != nil {
		return dto.TokenResponse{}, err
	}
	// Token kedaluwarsa tidak pernah dipakai lagi; dibersihkan di sini supaya tabelnya tidak terus tumbuh.
	if err := s.refreshTokenRepository.DeleteExpired(ctx, s.db); err != nil {
		log.Printf("gagal membersihkan refresh token kedaluwarsa: %v", err)
	}
	return s.issue(ctx, user)
}

func (s *authService) RefreshToken(ctx context.Context, req dto.RefreshTokenRequest) (dto.TokenResponse, error) {
	rt, err := s.refreshTokenRepository.FindByToken(ctx, s.db, req.RefreshToken)
	if err != nil || rt.ExpiresAt.Before(time.Now()) {
		return dto.TokenResponse{}, &utils.HTTPError{Status: 401, Message: "refresh token tidak berlaku"}
	}
	deleted, err := s.refreshTokenRepository.DeleteByToken(ctx, s.db, req.RefreshToken)
	if err != nil {
		return dto.TokenResponse{}, err
	}
	if deleted != 1 {
		// Token sudah dikonsumsi request lain yang berjalan bersamaan.
		return dto.TokenResponse{}, &utils.HTTPError{Status: 401, Message: "refresh token tidak berlaku"}
	}
	if !rt.User.IsAktif {
		return dto.TokenResponse{}, utils.ErrForbidden("akun dinonaktifkan, hubungi Sudin")
	}
	return s.issue(ctx, rt.User)
}

func (s *authService) Logout(ctx context.Context, userId string) error {
	return s.refreshTokenRepository.DeleteByUserID(ctx, s.db, userId)
}

func (s *authService) issue(ctx context.Context, user entities.User) (dto.TokenResponse, error) {
	access := s.jwtService.GenerateAccessToken(user.ID.String(), user.Role)
	refresh, expiresAt := s.jwtService.GenerateRefreshToken()
	if _, err := s.refreshTokenRepository.Create(ctx, s.db, entities.RefreshToken{
		ID: uuid.New(), UserID: user.ID, Token: refresh, ExpiresAt: expiresAt,
	}); err != nil {
		return dto.TokenResponse{}, err
	}
	return dto.TokenResponse{AccessToken: access, RefreshToken: refresh, Role: user.Role}, nil
}
