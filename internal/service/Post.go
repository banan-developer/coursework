package service

import (
	"errors"
	"log"
	"messenger_v2/internal/domain"
	"messenger_v2/internal/repository"
	"unicode/utf8"
)

type PostService struct {
	repo *repository.WallRepo
}

func NewWallService(repo *repository.WallRepo) *PostService {
	return &PostService{
		repo: repo,
	}
}

func (r *PostService) CreatePost(res *domain.CreateWallRequest, UserID int) ([]domain.WallPost, error) {
	if len(res.Title) <= 0 || utf8.RuneCountInString(res.Title) > 45 {
		return nil, errors.New("название поста должно содержать от 1 до 45 символов")
	}
	if len(res.Text) <= 0 {
		return nil, errors.New("Пост не может быть пустым")
	}

	err := r.repo.CreatePost(res, UserID)
	if err != nil {
		return nil, errors.New("Ошибка при создании поста")
	}

	return r.repo.GetPostsByUserID(UserID)
}

func (r *PostService) GetPost(UserId int) ([]domain.WallPost, error) {
	if UserId <= 0 {
		return nil, errors.New("Пользователь не найден")
	}
	return r.repo.GetPostsByUserID(UserId)
}

func (r *PostService) DeletePost(PostID, UserID int) error {
	if PostID <= 0 {
		log.Println("Ошибка: ID поста не может быть отрицательным")
		return errors.New("Пост не может быть отрицательным")
	}
	if UserID <= 0 {
		return errors.New("Пользователь не найден")
	}
	return r.repo.DeletePost(PostID, UserID)
}

func (r *PostService) EditPostByID(res *domain.CreateWallRequest, PostID, userID int) error {
	if PostID <= 0 {
		return errors.New("Пост не может быть отрицательным")
	}
	if res.Text == "" {
		return errors.New("Текст пост не может быть пустым")
	}
	if res.Title == "" || utf8.RuneCountInString(res.Title) > 45 {
		return errors.New("название поста должно содержать от 1 до 45 символов")
	}
	return r.repo.EditPostById(res, PostID, userID)

}
