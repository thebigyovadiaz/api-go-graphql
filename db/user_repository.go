package db

import (
	"context"

	"github.com/google/uuid"
	"github.com/thebigyovadiaz/api-go-graphql/graph/model"
)

func GetUsers(ctx context.Context) ([]*model.UserDB, error) {
	rows, err := Pool.Query(ctx, "SELECT * FROM graphql_api.users")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	users := make([]*model.UserDB, 0)
	for rows.Next() {
		user := &model.UserDB{}
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.UUID); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func GetUserByID(ctx context.Context, id int) (*model.UserDB, error) {
	user := &model.UserDB{}
	err := Pool.
		QueryRow(ctx, "SELECT * FROM graphql_api.users WHERE id=$1", id).
		Scan(&user.ID, &user.Name, &user.Email, &user.UUID)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func GetUserByUUID(ctx context.Context, id uuid.UUID) (*model.UserDB, error) {
	user := &model.UserDB{}
	err := Pool.
		QueryRow(ctx, "SELECT * FROM graphql_api.users WHERE uuid=$1", id).
		Scan(&user.ID, &user.Name, &user.Email, &user.UUID)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func CreateUser(ctx context.Context, name, email string) (*model.UserDB, error) {
	uuid := uuid.New()
	user := &model.UserDB{}
	err := Pool.
		QueryRow(ctx, "INSERT INTO graphql_api.users (name, email, uuid) VALUES ($1, $2, $3) RETURNING *", name, email, uuid).
		Scan(&user.ID, &user.Name, &user.Email, &user.UUID)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func UpdateUser(ctx context.Context, name, email string, id uuid.UUID) (*model.UserDB, error) {
	user := &model.UserDB{}
	err := Pool.
		QueryRow(ctx, "UPDATE graphql_api.users SET name = $1, email = $2 WHERE uuid = $3 RETURNING *", name, email, id).
		Scan(&user.ID, &user.Name, &user.Email, &user.UUID)

	if err != nil {
		return nil, err
	}

	return user, nil
}
