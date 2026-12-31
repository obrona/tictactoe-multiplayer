package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrUserAlreadyExists = errors.New("username or email already taken")

type CreateUserResult struct {
	ID       int64
	Username string
	Email    string
}

func CreateUser(ctx context.Context, username, email, passwordHash string) (CreateUserResult, error) {
	zero, err := initCheck[CreateUserResult]()
	if err != nil {
		return zero, err
	}

	rows, err := pool.Query(
		ctx,
		`INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3) RETURNING id, username, email`,
		username,
		email,
		passwordHash,
	)
	var user CreateUserResult
	if err == nil {
		user, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[CreateUserResult])
	}

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return CreateUserResult{}, ErrUserAlreadyExists
		}
		return CreateUserResult{}, err
	}

	return user, nil
}

type FetchUserForLoginResult = CreateUserResult

func FetchUserForLogin(ctx context.Context, username, passwordHash string) (FetchUserForLoginResult, error) {
	zero, err := initCheck[CreateUserResult]()
	if err != nil {
		return zero, err
	}

	row, err := pool.Query(
		ctx,
		`
		SELECT id, username, email 
		FROM users 
		WHERE username = $1
			AND password_hash = $2
		`,
		username,
		passwordHash,
	)
	if err != nil {
		return FetchUserForLoginResult{}, err
	}

	return pgx.CollectOneRow(row, pgx.RowToStructByName[FetchUserForLoginResult])
}

type FetchUserByIDResult struct {
	CreateUserResult
	UpdatedAt time.Time
}

func FetchUserByID(ctx context.Context, userID int64) (FetchUserByIDResult, error) {
	zero, err := initCheck[FetchUserByIDResult]()
	if err != nil {
		return zero, err
	}

	row, err := pool.Query(
		ctx,
		`SELECT id, username, email, updated_at FROM users WHERE id = $1`,
		userID,
	)
	if err != nil {
		return FetchUserByIDResult{}, err
	}

	return pgx.CollectOneRow(row, pgx.RowToStructByName[FetchUserByIDResult])
}
