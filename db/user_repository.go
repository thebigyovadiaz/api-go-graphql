package db

import (
	"context"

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
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func GetUserByID(ctx context.Context, id string) (*model.UserDB, error) {
	user := &model.UserDB{}
	err := Pool.
		QueryRow(ctx, "SELECT * FROM graphql_api.users WHERE id=$1", id).
		Scan(&user.ID, &user.Name, &user.Email)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func CreateUser(ctx context.Context, name, email string) (*model.UserDB, error) {
	user := &model.UserDB{}
	err := Pool.
		QueryRow(ctx, "INSERT INTO graphql_api.users (name, email) VALUES ($1, $2) RETURNING *", name, email).
		Scan(&user.ID, &user.Name, &user.Email)

	if err != nil {
		return nil, err
	}

	return user, nil
}
