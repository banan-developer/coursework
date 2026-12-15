package repository

import (
	"database/sql"
	"errors"
	"log"
	"messenger_v2/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetUserById(UserID int) (*domain.User, error) {
	var User domain.User
	err := r.db.QueryRow("SELECT id, name, COALESCE(about, ''), COALESCE(avatar_url, ''), sex, COALESCE(group_name, ''), COALESCE(role, ''), access_role FROM users WHERE id = ?", UserID).Scan(&User.ID, &User.Name, &User.About, &User.Avatar, &User.Sex, &User.Group, &User.Role, &User.AccessRole)

	if err != nil {
		return nil, err
	}
	return &User, nil
}

func (r *UserRepository) UpdateUser(user *domain.User) error {
	_, err := r.db.Exec("UPDATE users SET name = ?, about = ?, group_name = ? WHERE id = ?", user.Name, user.About, user.Group, user.ID)
	return err
}

func (r *UserRepository) GetUserByLogin(Login string) (int, string, error) {
	var UserID int
	var PasswordFromdb string

	err := r.db.QueryRow("SELECT id, password FROM users WHERE login = ?", Login).Scan(&UserID, &PasswordFromdb)

	if err != nil {
		return 0, "", err
	}
	return UserID, PasswordFromdb, nil
}

func (r *UserRepository) CreateUser(res *domain.RegistrationRequest, hashedPassword string) error {
	_, err := r.db.Exec("INSERT INTO users (login, password, name, sex, about, role, group_name, access_role) VALUES (?, ?, ?, ?, ?, ?, ?, 'user')", res.Login, hashedPassword, res.Name, res.Sex, "Студент ГУАПа", "Студент", res.Group)
	if err != nil {
		return errors.New("registration error")
	}
	return nil
}

func (r *UserRepository) UploadAvatarUser(UserID int, AvatarURL string) error {
	_, err := r.db.Exec("UPDATE users SET avatar_url = ? WHERE id = ? ", AvatarURL, UserID)
	if err != nil {
		log.Println("БД: Ошибка при обнавлении данных пользователя")
		return err
	}
	return nil
}

func (r *UserRepository) GetPersonByID(PersonID int) (*domain.UserResponse, error) {
	var Person domain.UserResponse
	err := r.db.QueryRow("SELECT name, COALESCE(about, ''), COALESCE(avatar_url, ''), sex, COALESCE(group_name, '') FROM users WHERE id = ?", PersonID).Scan(&Person.Name, &Person.About, &Person.Avatar, &Person.Sex, &Person.Group)
	if err != nil {
		log.Println("БД: Ошибка при получении данных другого пользователя")
		return nil, err
	}
	return &Person, nil
}

func (r *UserRepository) GetAccessRole(userID int) (string, error) {
	var role string
	err := r.db.QueryRow("SELECT access_role FROM users WHERE id = ?", userID).Scan(&role)
	return role, err
}

// Lock both accounts in the same order to serialize creation of pair relations.
func lockUserPair(tx *sql.Tx, first, second int) error {
	if first > second {
		first, second = second, first
	}
	var id int
	for _, userID := range []int{first, second} {
		if err := tx.QueryRow("SELECT id FROM users WHERE id = ? FOR UPDATE", userID).Scan(&id); err != nil {
			return err
		}
	}
	return nil
}
