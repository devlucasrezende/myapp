package services

import (
	"database/sql"
	"log"
	"myapp/models"

	//the _ means import this package only for the side effects like registering a database driver
	_ "github.com/mattn/go-sqlite3"
)

type UserService struct {
	Db *sql.DB
}

func NewUserService(dbPath string) *UserService {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatal(err)
	}

	// Create table if not exists
	createTableSQL := `CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        email TEXT NOT NULL UNIQUE
    );`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal(err)
	}

	return &UserService{Db: db}
}

func (s *UserService) GetUsers() ([]models.User, error) {
	rows, err := s.Db.Query("SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.ID, &u.Name, &u.Email)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *UserService) AddUser(name, email string) (models.User, error) {
	result, err := s.Db.Exec("INSERT INTO users (name, email) VALUES (?, ?)", name, email)
	if err != nil {
		return models.User{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return models.User{}, err
	}

	return models.User{
		ID:    int(id),
		Name:  name,
		Email: email,
	}, nil
}
