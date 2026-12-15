package service

import (
	"errors"
	"fmt"
	"messenger_v2/internal/domain"
	"messenger_v2/internal/repository"
	"net/mail"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{
		userRepo: userRepo,
	}
}

func hashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func (a *AuthService) Login(login string, password string) (int, error) {
	UserID, PasswordFromdb, err := a.userRepo.GetUserByLogin(login)

	if err != nil {
		return 0, errors.New("Invalid credentials")
	}

	HashError := bcrypt.CompareHashAndPassword(
		[]byte(PasswordFromdb),
		[]byte(password),
	)
	if HashError != nil {
		return 0, errors.New("Ошибка авторизации")
	}
	return UserID, nil
}

func (a *AuthService) Registration(res *domain.RegistrationRequest) error {
	res.Login = strings.TrimSpace(res.Login)
	res.Name = strings.TrimSpace(res.Name)
	if _, err := mail.ParseAddress(res.Login); err != nil || utf8.RuneCountInString(res.Login) > 45 {
		return errors.New("укажите корректный email длиной до 45 символов")
	}
	if len(res.Password) < 6 || len(res.Password) > 72 {
		return errors.New("пароль должен содержать от 6 до 72 байт")
	}
	if res.Name == "" || utf8.RuneCountInString(res.Name) > 120 || utf8.RuneCountInString(res.Group) > 45 {
		return errors.New("проверьте имя и учебную группу")
	}
	if res.Sex != "Мужской" && res.Sex != "Женский" {
		return errors.New("выберите пол")
	}
	hashedPassword, err := hashPassword(res.Password)
	if err != nil {
		return err
	}

	err = a.userRepo.CreateUser(res, hashedPassword)
	if err != nil {
		return fmt.Errorf("ошибка при создании пользователя %w", err)
	}
	return nil
}
