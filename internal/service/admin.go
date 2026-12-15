package service

import (
	"fmt"
	"messenger_v2/internal/domain"
	"messenger_v2/internal/repository"
	"strings"
	"time"
	"unicode/utf8"
)

type AdminService struct{ repo *repository.AdminRepository }

func NewAdminService(repo *repository.AdminRepository) *AdminService {
	return &AdminService{repo: repo}
}

func (s *AdminService) Users(search, role string) ([]domain.AdminUser, error) {
	if role != "" && role != "user" && role != "admin" {
		return nil, fmt.Errorf("неизвестная роль доступа")
	}
	return s.repo.Users(strings.TrimSpace(search), role)
}

func (s *AdminService) Posts(search string) ([]domain.AdminPost, error) {
	return s.repo.Posts(strings.TrimSpace(search))
}
func (s *AdminService) Messages(search string) ([]domain.AdminMessage, error) {
	return s.repo.Messages(strings.TrimSpace(search))
}

func ValidateAdminSearch(search string) error {
	if utf8.RuneCountInString(search) > 120 {
		return fmt.Errorf("поисковая строка должна быть не длиннее 120 символов")
	}
	return nil
}

func ParseReportPeriod(from, to string) (domain.ReportPeriod, error) {
	p := domain.ReportPeriod{From: from, To: to}
	if from != "" {
		date, err := time.Parse("2006-01-02", from)
		if err != nil {
			return p, fmt.Errorf("некорректная начальная дата")
		}
		p.Start = date.Format("2006-01-02 15:04:05")
	}
	if to != "" {
		date, err := time.Parse("2006-01-02", to)
		if err != nil {
			return p, fmt.Errorf("некорректная конечная дата")
		}
		p.Until = date.AddDate(0, 0, 1).Format("2006-01-02 15:04:05")
	}
	if from != "" && to != "" && from > to {
		return p, fmt.Errorf("начальная дата должна быть не позже конечной")
	}
	return p, nil
}

func (s *AdminService) Report(period domain.ReportPeriod) (*domain.AdminReport, error) {
	return s.repo.Report(period)
}
func (s *AdminService) DeletePost(id int) error           { return s.repo.DeletePost(id) }
func (s *AdminService) DeleteMessage(id int) (int, error) { return s.repo.DeleteMessage(id) }
func (s *AdminService) DeleteUser(id, callerID int) (*domain.DeletedAccount, error) {
	if id == callerID {
		return nil, domain.ErrProtectedAccount
	}
	return s.repo.DeleteUser(id)
}
