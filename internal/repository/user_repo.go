package repository

import (
	"database/sql"
	"tech-spec-backend/internal/models"
	"tech-spec-backend/internal/utils"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Создание пользователя
func (r *UserRepository) Create(user *models.CreateUserRequest) (*models.User, error) {
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return nil, err
	}

	var newUser models.User
	query := `
        INSERT INTO users (username, password_hash, email, role, organization_name)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, username, email, role, organization_name, created_at, updated_at
    `

	err = r.db.QueryRow(
		query,
		user.Username,
		hashedPassword,
		user.Email,
		user.Role,
		user.OrganizationName,
	).Scan(
		&newUser.ID,
		&newUser.Username,
		&newUser.Email,
		&newUser.Role,
		&newUser.OrganizationName,
		&newUser.CreatedAt,
		&newUser.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &newUser, nil
}

// Получение пользователя по username или email
func (r *UserRepository) GetByUsername(username string) (*models.User, error) {
	var user models.User
	// Ищем и по username, и по email
	query := `
        SELECT id, username, password_hash, email, role, organization_name, created_at, updated_at
        FROM users WHERE username = $1 OR email = $1
    `

	err := r.db.QueryRow(query, username).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Email,
		&user.Role, &user.OrganizationName, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Получение пользователя по email
func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	var user models.User
	query := `
        SELECT id, username, password_hash, email, role, organization_name, created_at, updated_at
        FROM users WHERE email = $1
    `

	err := r.db.QueryRow(query, email).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Email,
		&user.Role, &user.OrganizationName, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Получение всех пользователей
func (r *UserRepository) GetAll() ([]models.User, error) {
	rows, err := r.db.Query(`
        SELECT id, username, email, role, organization_name, created_at, updated_at 
        FROM users ORDER BY id
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID, &user.Username, &user.Email, &user.Role,
			&user.OrganizationName, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// Удаление пользователя
func (r *UserRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = $1", id)
	return err
}

// GetByID получает пользователя по ID
func (r *UserRepository) GetByID(id int) (*models.User, error) {
	var user models.User
	query := `
        SELECT id, username, email, role, organization_name, created_at, updated_at
        FROM users WHERE id = $1
    `

	err := r.db.QueryRow(query, id).Scan(
		&user.ID, &user.Username, &user.Email,
		&user.Role, &user.OrganizationName, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUsernameByID - получает только username пользователя по ID (для отображения создателя ТУ)
func (r *UserRepository) GetUsernameByID(id int) (string, error) {
	var username string
	err := r.db.QueryRow(`SELECT username FROM users WHERE id = $1`, id).Scan(&username)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil // Пользователь не найден, возвращаем пустую строку
		}
		return "", err
	}
	return username, nil
}

// Update обновляет данные пользователя
func (r *UserRepository) Update(id int, user *models.UpdateUserRequest) (*models.User, error) {
	var updatedUser models.User

	// Проверяем, нужно ли обновлять пароль
	if user.Password != "" {
		// Если пароль указан, хешируем и обновляем
		hashedPassword, err := utils.HashPassword(user.Password)
		if err != nil {
			return nil, err
		}

		query := `
            UPDATE users 
            SET username = $1, email = $2, password_hash = $3, role = $4, organization_name = $5, updated_at = CURRENT_TIMESTAMP
            WHERE id = $6
            RETURNING id, username, email, role, organization_name, created_at, updated_at
        `
		err = r.db.QueryRow(query,
			user.Username,
			user.Email,
			hashedPassword,
			user.Role,
			user.OrganizationName,
			id,
		).Scan(
			&updatedUser.ID,
			&updatedUser.Username,
			&updatedUser.Email,
			&updatedUser.Role,
			&updatedUser.OrganizationName,
			&updatedUser.CreatedAt,
			&updatedUser.UpdatedAt,
		)
		return &updatedUser, err
	}

	// Если пароль не указан, обновляем без изменения пароля
	query := `
        UPDATE users 
        SET username = $1, email = $2, role = $3, organization_name = $4, updated_at = CURRENT_TIMESTAMP
        WHERE id = $5
        RETURNING id, username, email, role, organization_name, created_at, updated_at
    `
	err := r.db.QueryRow(query,
		user.Username,
		user.Email,
		user.Role,
		user.OrganizationName,
		id,
	).Scan(
		&updatedUser.ID,
		&updatedUser.Username,
		&updatedUser.Email,
		&updatedUser.Role,
		&updatedUser.OrganizationName,
		&updatedUser.CreatedAt,
		&updatedUser.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &updatedUser, nil
}
