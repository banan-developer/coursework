package repository

import (
	"database/sql"
	"fmt"
	"messenger_v2/internal/domain"
)

type FriendRepo struct {
	db *sql.DB
}

func NewFriendRepo(db *sql.DB) *FriendRepo {
	return &FriendRepo{db: db}
}

func (f *FriendRepo) GetFriendsByID(userID int) ([]domain.FriendResponse, error) {
	rows, err := f.db.Query(`
		SELECT u.id, u.name, COALESCE(u.avatar_url, ''), COALESCE(u.group_name, '')
		FROM friends f JOIN users u ON u.id = f.friend_user_id
		WHERE f.users_id = ? AND f.status = 'accepted' ORDER BY u.name`, userID)
	return readFriends(rows, err)
}

func (f *FriendRepo) AddToFriend(userID, friendID int, status string) error {
	if userID == friendID || status != "invited" {
		return fmt.Errorf("invalid friend request")
	}
	tx, err := f.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockUserPair(tx, userID, friendID); err != nil {
		return err
	}
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM friends
		WHERE (users_id = ? AND friend_user_id = ?) OR (users_id = ? AND friend_user_id = ?)`,
		userID, friendID, friendID, userID).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("friendship or invitation already exists")
	}
	if _, err := tx.Exec("INSERT INTO friends (users_id, friend_user_id, status) VALUES (?, ?, ?)", userID, friendID, status); err != nil {
		return err
	}
	return tx.Commit()
}

func (f *FriendRepo) FoundFriendByID(name string) ([]domain.FriendResponse, error) {
	rows, err := f.db.Query("SELECT id, name, COALESCE(avatar_url, ''), COALESCE(group_name, '') FROM users WHERE name LIKE ? ORDER BY name", "%"+name+"%")
	return readFriends(rows, err)
}

func (f *FriendRepo) GetIncomingRequest(userID int) ([]domain.FriendResponse, error) {
	rows, err := f.db.Query(`
		SELECT u.id, u.name, COALESCE(u.avatar_url, ''), COALESCE(u.group_name, '')
		FROM friends f JOIN users u ON u.id = f.users_id
		WHERE f.friend_user_id = ? AND f.status = 'invited' ORDER BY u.name`, userID)
	return readFriends(rows, err)
}

func (f *FriendRepo) GetOutgoingRequests(userID int) ([]domain.FriendResponse, error) {
	rows, err := f.db.Query(`
		SELECT u.id, u.name, COALESCE(u.avatar_url, ''), COALESCE(u.group_name, '')
		FROM friends f JOIN users u ON u.id = f.friend_user_id
		WHERE f.users_id = ? AND f.status = 'invited' ORDER BY u.name`, userID)
	return readFriends(rows, err)
}

func readFriends(rows *sql.Rows, err error) ([]domain.FriendResponse, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	friends := make([]domain.FriendResponse, 0)
	for rows.Next() {
		var friend domain.FriendResponse
		if err := rows.Scan(&friend.ID, &friend.Name, &friend.Avatar, &friend.Group); err != nil {
			return nil, err
		}
		friends = append(friends, friend)
	}
	return friends, rows.Err()
}

func (f *FriendRepo) CancelOutgoingRequest(userID, friendID int) error {
	_, err := f.db.Exec("DELETE FROM friends WHERE users_id = ? AND friend_user_id = ? AND status = 'invited'", userID, friendID)
	return err
}

func (f *FriendRepo) AcceptComingRequset(friendID, userID int) error {
	tx, err := f.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec(`UPDATE friends SET status = 'accepted'
		WHERE users_id = ? AND friend_user_id = ? AND status = 'invited'`, friendID, userID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("incoming invitation not found")
	}
	// Accepted friendship keeps the existing convention of two directed rows.
	if _, err := tx.Exec("INSERT INTO friends (users_id, friend_user_id, status) VALUES (?, ?, 'accepted')", userID, friendID); err != nil {
		return err
	}
	return tx.Commit()
}

func (f *FriendRepo) DeleteFriend(userID, friendID int) error {
	_, err := f.db.Exec("DELETE FROM friends WHERE (users_id = ? AND friend_user_id = ?) OR (users_id = ? AND friend_user_id = ?)", userID, friendID, friendID, userID)
	return err
}
