package models

import (
	"database/sql"
	"time"

	"golangapp/database"
)

type User struct {
	ID           int
	Username     string
	Email        string
	PasswordHash string
	Role         string
	Bio          string
	Avatar       string
	CreatedAt    time.Time
}

func GetUserByEmail(email string) (*User, error) {
	u := &User{}
	row := database.DB.QueryRow(`SELECT id, username, email, password_hash, role, bio, avatar, created_at FROM users WHERE email = ?`, email)
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.Bio, &u.Avatar, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return u, err
}

func GetUserByID(id int) (*User, error) {
	u := &User{}
	row := database.DB.QueryRow(`SELECT id, username, email, password_hash, role, bio, avatar, created_at FROM users WHERE id = ?`, id)
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.Bio, &u.Avatar, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return u, err
}

func CreateUser(username, email, hash, role string) (int64, error) {
	res, err := database.DB.Exec(`INSERT INTO users (username, email, password_hash, role) VALUES (?, ?, ?, ?)`, username, email, hash, role)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func CountUsers() int {
	var n int
	database.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n
}

func GetAllUsers() ([]*User, error) {
	rows, err := database.DB.Query(`SELECT id, username, email, role, created_at FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []*User
	for rows.Next() {
		u := &User{}
		rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.CreatedAt)
		users = append(users, u)
	}
	return users, nil
}

func UpdateUserRole(id int, role string) error {
	_, err := database.DB.Exec(`UPDATE users SET role = ? WHERE id = ?`, role, id)
	return err
}

func UpdateUserPassword(id int, hash string) error {
	_, err := database.DB.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, hash, id)
	return err
}

func UpdateUser(id int, username, email, role string) error {
	_, err := database.DB.Exec(`UPDATE users SET username = ?, email = ?, role = ? WHERE id = ?`, username, email, role, id)
	return err
}

func DeleteUser(id int) error {
	_, err := database.DB.Exec(`DELETE FROM users WHERE id = ?`, id)
	return err
}
