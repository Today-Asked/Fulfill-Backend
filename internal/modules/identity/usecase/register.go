package usecase

import (
	"context"
	"net/mail"
	"strings"

	"github.com/Today-Asked/Fulfill-Backend/internal/lib"
	"github.com/Today-Asked/Fulfill-Backend/internal/modules/identity/domain"
	"golang.org/x/crypto/bcrypt"
)

type RegisterUseCase interface {
	Execute(ctx context.Context, input domain.RegisterInput) (*domain.User, error)
}

type registerUseCase struct {
	repo domain.Repository
}

func NewRegisterUseCase(repo domain.Repository) RegisterUseCase {
	return &registerUseCase{repo: repo}
}

func (uc *registerUseCase) Execute(ctx context.Context, input domain.RegisterInput) (*domain.User, error) {
	name := strings.TrimSpace(input.Name)
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return nil, err
	}
	phone, err := normalizePhone(input.Phone)
	if err != nil {
		return nil, err
	}
	username := normalizeOptional(input.Username)
	password := strings.TrimSpace(input.Password)

	if name == "" {
		return nil, domain.ErrNameRequired
	}
	if email == nil && phone == nil {
		return nil, domain.ErrContactRequired
	}
	if len(password) < 8 {
		return nil, domain.ErrPasswordTooShort
	}

	if email != nil {
		exists, err := uc.repo.ExistsByEmail(ctx, *email)
		if err != nil {
			return nil, lib.Wrap(err, "repo.ExistsByEmail")
		}
		if exists {
			return nil, domain.ErrEmailTaken
		}
	}

	if phone != nil {
		exists, err := uc.repo.ExistsByPhone(ctx, *phone)
		if err != nil {
			return nil, lib.Wrap(err, "repo.ExistsByPhone")
		}
		if exists {
			return nil, domain.ErrPhoneTaken
		}
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, lib.Wrap(err, "bcrypt.GenerateFromPassword")
	}

	user, err := uc.repo.Create(ctx, domain.CreateUserParams{
		Email:        email,
		Phone:        phone,
		Username:     username,
		Name:         name,
		PasswordHash: string(passwordHash),
	})
	if err != nil {
		return nil, lib.Wrap(err, "repo.Create")
	}

	return user, nil
}

func normalizeEmail(raw string) (*string, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" {
		return nil, nil
	}

	if _, err := mail.ParseAddress(value); err != nil {
		return nil, domain.ErrInvalidEmail
	}

	return &value, nil
}

func normalizePhone(raw string) (*string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil, nil
	}

	replacer := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "")
	value = replacer.Replace(value)

	switch {
	case strings.HasPrefix(value, "+"):
		if !isDigits(value[1:]) || len(value) < 9 || len(value) > 16 {
			return nil, domain.ErrInvalidPhone
		}
		return &value, nil
	case strings.HasPrefix(value, "09") && len(value) == 10 && isDigits(value):
		normalized := "+886" + value[1:]
		return &normalized, nil
	case strings.HasPrefix(value, "886") && len(value) == 12 && isDigits(value):
		normalized := "+" + value
		return &normalized, nil
	default:
		return nil, domain.ErrInvalidPhone
	}
}

func normalizeOptional(raw string) *string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil
	}
	return &value
}

func isDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
