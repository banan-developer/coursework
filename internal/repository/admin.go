package repository

import (
	"context"
	"database/sql"
	"messenger_v2/internal/domain"
)

type AdminRepository struct{ db *sql.DB }

func NewAdminRepository(db *sql.DB) *AdminRepository { return &AdminRepository{db: db} }

func (r *AdminRepository) Users(search, role string) ([]domain.AdminUser, error) {
	pattern := "%" + search + "%"
	rows, err := r.db.Query(`
		SELECT u.id, u.name, u.login, COALESCE(u.group_name, ''), COALESCE(u.role, ''), u.access_role,
		       COALESCE(m.total, 0), COALESCE(w.total, 0)
		FROM users u
		LEFT JOIN (SELECT from_id, COUNT(*) AS total FROM messeges GROUP BY from_id) m ON m.from_id=u.id
		LEFT JOIN (SELECT users_id, COUNT(*) AS total FROM wall GROUP BY users_id) w ON w.users_id=u.id
		WHERE (u.name LIKE ? OR u.login LIKE ? OR COALESCE(u.group_name, '') LIKE ?)
		  AND (? = '' OR u.access_role = ?)
		ORDER BY u.id`, pattern, pattern, pattern, role, role)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]domain.AdminUser, 0)
	for rows.Next() {
		var u domain.AdminUser
		if err := rows.Scan(&u.ID, &u.Name, &u.Login, &u.Group, &u.Role, &u.AccessRole, &u.Messages, &u.Posts); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *AdminRepository) Posts(search string) ([]domain.AdminPost, error) {
	pattern := "%" + search + "%"
	rows, err := r.db.Query(`
		SELECT w.idwall, w.users_id, u.name, w.title, w.text, COALESCE(DATE_FORMAT(w.created_at, '%Y-%m-%d %H:%i:%s'), '')
		FROM wall w JOIN users u ON u.id=w.users_id
		WHERE w.title LIKE ? OR w.text LIKE ? OR u.name LIKE ?
		ORDER BY w.created_at DESC, w.idwall DESC LIMIT 100`, pattern, pattern, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	posts := make([]domain.AdminPost, 0)
	for rows.Next() {
		var p domain.AdminPost
		if err := rows.Scan(&p.ID, &p.UserID, &p.Author, &p.Title, &p.Text, &p.CreatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (r *AdminRepository) Messages(search string) ([]domain.AdminMessage, error) {
	pattern := "%" + search + "%"
	rows, err := r.db.Query(`
		SELECT m.id, m.chats_id, u.name,
		       CASE WHEN c.is_group=1 THEN COALESCE(c.title, '') ELSE 'Личный диалог' END,
		       m.text, COALESCE(m.attachment_name, ''), COALESCE(DATE_FORMAT(m.created_at, '%Y-%m-%d %H:%i:%s'), '')
		FROM messeges m JOIN users u ON u.id=m.from_id JOIN chats c ON c.id=m.chats_id
		WHERE m.text LIKE ? OR u.name LIKE ? OR COALESCE(c.title, '') LIKE ? OR COALESCE(m.attachment_name, '') LIKE ?
		ORDER BY m.created_at DESC, m.id DESC LIMIT 100`, pattern, pattern, pattern, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	messages := make([]domain.AdminMessage, 0)
	for rows.Next() {
		var m domain.AdminMessage
		if err := rows.Scan(&m.ID, &m.ChatID, &m.Author, &m.ChatTitle, &m.Text, &m.AttachmentName, &m.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	return messages, rows.Err()
}

func (r *AdminRepository) Report(period domain.ReportPeriod) (*domain.AdminReport, error) {
	// All parts of an exported report must describe the same database snapshot.
	tx, err := r.db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	report := &domain.AdminReport{Period: period, Activity: make([]domain.UserActivity, 0)}
	args := []interface{}{period.Start, period.Start, period.Until, period.Until}
	if err := tx.QueryRow("SELECT COUNT(*) FROM users").Scan(&report.Totals.Users); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM messeges WHERE (?='' OR created_at>=?) AND (?='' OR created_at<?)`, args...).Scan(&report.Totals.Messages); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM wall WHERE (?='' OR created_at>=?) AND (?='' OR created_at<?)`, args...).Scan(&report.Totals.Posts); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(`SELECT COALESCE(SUM(is_group=0),0), COALESCE(SUM(is_group=1),0) FROM chats WHERE (?='' OR created_at>=?) AND (?='' OR created_at<?)`, args...).Scan(&report.Totals.PersonalChats, &report.Totals.GroupChats); err != nil {
		return nil, err
	}
	rows, err := tx.Query(`
		SELECT u.id, u.name, u.login, COALESCE(u.group_name, ''), COALESCE(m.total,0), COALESCE(w.total,0)
		FROM users u
		LEFT JOIN (
		    SELECT from_id, COUNT(*) AS total FROM messeges
		    WHERE (?='' OR created_at>=?) AND (?='' OR created_at<?) GROUP BY from_id
		) m ON m.from_id=u.id
		LEFT JOIN (
		    SELECT users_id, COUNT(*) AS total FROM wall
		    WHERE (?='' OR created_at>=?) AND (?='' OR created_at<?) GROUP BY users_id
		) w ON w.users_id=u.id
		ORDER BY (COALESCE(m.total,0)+COALESCE(w.total,0)) DESC, u.id`, append(args, args...)...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var a domain.UserActivity
		if err := rows.Scan(&a.ID, &a.Name, &a.Login, &a.Group, &a.Messages, &a.Posts); err != nil {
			rows.Close()
			return nil, err
		}
		report.Activity = append(report.Activity, a)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return report, nil
}

func (r *AdminRepository) DeletePost(id int) error {
	result, err := r.db.Exec("DELETE FROM wall WHERE idwall=?", id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (r *AdminRepository) DeleteMessage(id int) (int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var chatID int
	if err := tx.QueryRow("SELECT chats_id FROM messeges WHERE id=? FOR UPDATE", id).Scan(&chatID); err != nil {
		return 0, err
	}
	if _, err := tx.Exec("DELETE FROM messeges WHERE id=?", id); err != nil {
		return 0, err
	}
	return chatID, tx.Commit()
}

func (r *AdminRepository) DeleteUser(id int) (*domain.DeletedAccount, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var role string
	if err := tx.QueryRow("SELECT access_role FROM users WHERE id=? FOR UPDATE", id).Scan(&role); err != nil {
		return nil, err
	}
	if role == "admin" {
		return nil, domain.ErrProtectedAccount
	}
	rows, err := tx.Query(`SELECT id, is_group, created_by FROM chats
		WHERE created_by=? OR id IN (SELECT chats_id FROM users_has_chats WHERE users_id=?) ORDER BY id FOR UPDATE`, id, id)
	if err != nil {
		return nil, err
	}
	type chat struct {
		id      int
		group   bool
		creator int
	}
	chats := make([]chat, 0)
	for rows.Next() {
		var c chat
		if err := rows.Scan(&c.id, &c.group, &c.creator); err != nil {
			rows.Close()
			return nil, err
		}
		chats = append(chats, c)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	result := &domain.DeletedAccount{DeletedChats: make([]int, 0)}
	for _, c := range chats {
		var nextOwner int
		err := tx.QueryRow(`SELECT users_id FROM users_has_chats WHERE chats_id=? AND users_id<>? ORDER BY users_id LIMIT 1 FOR UPDATE`, c.id, id).Scan(&nextOwner)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
		if !c.group || err == sql.ErrNoRows {
			for _, query := range []string{"DELETE FROM messeges WHERE chats_id=?", "DELETE FROM users_has_chats WHERE chats_id=?", "DELETE FROM chats WHERE id=?"} {
				if _, err := tx.Exec(query, c.id); err != nil {
					return nil, err
				}
			}
			result.DeletedChats = append(result.DeletedChats, c.id)
		} else if c.creator == id {
			if _, err := tx.Exec("UPDATE chats SET created_by=? WHERE id=?", nextOwner, c.id); err != nil {
				return nil, err
			}
			result.TransferredGroups++
		}
	}
	for _, query := range []string{
		"DELETE FROM users_has_chats WHERE users_id=?",
		"DELETE FROM messeges WHERE from_id=?",
		"DELETE FROM wall WHERE users_id=?",
	} {
		if _, err := tx.Exec(query, id); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec("DELETE FROM friends WHERE users_id=? OR friend_user_id=?", id, id); err != nil {
		return nil, err
	}
	if _, err := tx.Exec("DELETE FROM users WHERE id=?", id); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return result, nil
}
