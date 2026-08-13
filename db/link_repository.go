package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/thebigyovadiaz/api-go-graphql/graph/model"
)

func GetLinks(ctx context.Context) ([]*model.LinkDB, error) {
	rows, err := Pool.Query(ctx, "SELECT * FROM graphql_api.links")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	links := make([]*model.LinkDB, 0)
	for rows.Next() {
		fmt.Println(rows)
		link := &model.LinkDB{}
		if err := rows.Scan(&link.ID, &link.Title, &link.Address, &link.User, &link.UUID); err != nil {
			return nil, err
		}

		links = append(links, link)
	}

	return links, nil
}

func GetLinkByUUID(ctx context.Context, id uuid.UUID) (*model.LinkDB, error) {
	link := &model.LinkDB{}
	err := Pool.
		QueryRow(ctx, "SELECT * FROM graphql_api.links WHERE uuid=$1", id).
		Scan(&link.ID, &link.Title, &link.Address, &link.User, &link.UUID)

	if err != nil {
		return nil, err
	}

	return link, nil
}

func GetLinksByUserID(ctx context.Context, userID int) ([]*model.LinkDB, error) {
	rows, err := Pool.Query(ctx, "SELECT * FROM graphql_api.links WHERE userID=$1", userID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	links := make([]*model.LinkDB, 0)
	for rows.Next() {
		link := &model.LinkDB{}
		if err := rows.Scan(&link.ID, &link.Title, &link.Address, &link.User, &link.UUID); err != nil {
			return nil, err
		}

		links = append(links, link)
	}

	return links, nil
}

func CreateLink(ctx context.Context, title, address string, userID uuid.UUID) (*model.LinkDB, error) {
	user, err := GetUserByUUID(ctx, userID)
	if err != nil {
		return nil, err
	}

	uuid := uuid.New()
	link := &model.LinkDB{}
	err = Pool.
		QueryRow(ctx, "INSERT INTO graphql_api.links (title, address, uuid, userID) VALUES ($1, $2, $3, $4) RETURNING id, title, address, uuid, userID", title, address, uuid, user.ID).
		Scan(&link.ID, &link.Title, &link.Address, &link.UUID, &link.User)

	if err != nil {
		return nil, err
	}
	return link, nil
}

func UpdateLink(ctx context.Context, title, address string, id *uuid.UUID) (*model.LinkDB, error) {
	link := &model.LinkDB{}
	err := Pool.
		QueryRow(ctx, "UPDATE graphql_api.links SET title = $1, address = $2 WHERE uuid = $3 RETURNING id, title, address, uuid, userID", title, address, id).
		Scan(&link.ID, &link.Title, &link.Address, &link.UUID, &link.User)

	if err != nil {
		return nil, err
	}
	return link, nil
}
