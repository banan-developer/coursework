package repository

import (
	"database/sql"
	"fmt"
	"log"
	"messenger_v2/internal/domain"
)

type WallRepo struct {
	db *sql.DB
}

func NewWallRepo(db *sql.DB) *WallRepo {
	return &WallRepo{
		db: db,
	}
}

func (w *WallRepo) CreatePost(res *domain.CreateWallRequest, userID int) error {
	_, err := w.db.Exec("INSERT INTO wall (title, text, users_id, img_scr) VALUES (?, ?, ?, ?)", res.Title, res.Text, userID, res.Img)
	if err != nil {
		log.Printf("Ошибка получении поста %v", err)
		return err
	}
	return nil
}

func (w *WallRepo) GetPostsByUserID(UserID int) ([]domain.WallPost, error) {
	rows, err := w.db.Query("SELECT idwall, title, text, COALESCE(img_scr, ''), COALESCE(DATE_FORMAT(created_at, '%Y-%m-%d %H:%i:%s'), '') FROM wall WHERE users_id = ? ORDER BY created_at DESC, idwall DESC", UserID)
	if err != nil {
		log.Printf("Ошибка получении поста %v", err)
		return nil, err
	}
	defer rows.Close()

	var posts []domain.WallPost

	for rows.Next() {
		var post domain.WallPost
		if err := rows.Scan(&post.Id, &post.Title, &post.Text, &post.Img, &post.CreatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, post)
		fmt.Println(post.Img)
	}

	if posts == nil {
		posts = []domain.WallPost{}
	}

	return posts, rows.Err()
}

func (w *WallRepo) DeletePost(PostID, UserId int) error {
	result, err := w.db.Exec("DELETE FROM wall WHERE idwall = ? AND users_id = ?", PostID, UserId)
	if err != nil {
		log.Println("БД: Ошибка при удалении поста", err)
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (w *WallRepo) EditPostById(res *domain.CreateWallRequest, PostID, userID int) error {
	var ownerID int
	if err := w.db.QueryRow("SELECT users_id FROM wall WHERE idwall = ?", PostID).Scan(&ownerID); err != nil {
		return err
	}
	if ownerID != userID {
		return sql.ErrNoRows
	}
	_, err := w.db.Exec("UPDATE wall SET title = ?, text = ? WHERE idwall = ? AND users_id = ?", res.Title, res.Text, PostID, userID)

	if err != nil {
		log.Println("БД: Ошибка при обновлении поста", err)
		return err
	}
	return nil
}
