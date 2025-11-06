package userless

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Dekr0/miniauth/lib/context"
	"github.com/Dekr0/miniauth/lib/crypto"
	"github.com/Dekr0/miniauth/lib/sqlc"
)

const ID_ENTROPY = 24 * 8
const ID_ENTROPY_DISCARD  = 3

const SECRET_ENTROPY = 24 * 8
const SECRET_ENTROPY_DISCARD  = 3

const SESSION_EXPIRES_IN_SEC = 4

type UserlessSessionWithToken struct {
	Session sqlc.UserlessSession
	Token   string
}

func CreateUserlessSession(
	ctx     *context.Context,
	pool    *sql.DB,
	entropy  uint,
	out     *UserlessSessionWithToken,
) (err error) {
	conn, err := pool.Conn(ctx.Ctx)
	if err != nil {
		return fmt.Errorf("get database connection from pool: %w", err,)
	}
	defer conn.Close()

	now := time.Now().Unix()

	id := crypto.GenerateSecureRandomString(ID_ENTROPY, ID_ENTROPY_DISCARD)
	secret := crypto.GenerateSecureRandomString(SECRET_ENTROPY, SECRET_ENTROPY_DISCARD)
	secretHash := crypto.HashSecret(secret)

	token := id + "." + secret

	out.Session = sqlc.UserlessSession{
		ID:	id,
		SecretHash: secretHash,
		CreatedAt: now,
	}
	out.Token = token

	tx, err := conn.BeginTx(ctx.Ctx, nil)
	if err != nil {
		return fmt.Errorf("begin database transaction: %w", err)
	}
	rollback := func(perr error) error {
		if rerr := tx.Rollback(); rerr != nil {
			perr = fmt.Errorf("%w: database transaction rollback: %w", perr, rerr)
		}
		return perr
	}

	query := sqlc.New(conn)
	queryWithTx := query.WithTx(tx)

	if err = queryWithTx.InsertUserlessSession(
		ctx.Ctx,
		sqlc.InsertUserlessSessionParams{
			ID: out.Session.ID,
			SecretHash: out.Session.SecretHash,
			CreatedAt: out.Session.CreatedAt,
		},
	); err != nil {
		err = fmt.Errorf("insert a newly created session into database: %w", err)
		return rollback(err)
	}

	if err = tx.Commit(); err != nil {
		err = fmt.Errorf("commit database transaction after inserting a newly create session into database: %w", err)
		return rollback(err)
	}

	return
}

func GetUserlessSession(
	ctx   *context.Context,
	pool  *sql.DB,
	id     string,
	out   *sqlc.UserlessSession,
) (err error) {
	conn, err := pool.Conn(ctx.Ctx)
	if err != nil {
		return fmt.Errorf("get database connection from pool: %w", err,)
	}
	defer conn.Close()

	now := time.Now().Unix()
	
	query := sqlc.New(conn)

	sessions, err := query.SelectUserlessSessionById(ctx.Ctx, id)
	if err != nil {
		return fmt.Errorf("get session information by id %s: %w", id, err)
	}

	if len(sessions) <= 0 {
		return fmt.Errorf("no session information with id %s", id)
	}

	if len(sessions) > 1 {
		return fmt.Errorf("there are more than one session associated with id %s", id)
	}

	session := sessions[0]

	if now - session.CreatedAt >= SESSION_EXPIRES_IN_SEC {
		if err = DeleteUserlessSession(ctx, pool, id); err != nil {
			return fmt.Errorf("delete session information associated with id %s: %w", id, err)
		}
	}

	return
}

func DeleteUserlessSession(
	ctx  *context.Context, 
	pool *sql.DB,
	id    string,
) (
	err error,
) {
	conn, err := pool.Conn(ctx.Ctx)
	if err != nil {
		return fmt.Errorf("get database connection from pool: %w", err,)
	}
	defer conn.Close()

	tx, err := conn.BeginTx(ctx.Ctx, nil)
	if err != nil {
	    return fmt.Errorf("begin database transaction: %w", err)
	}

	query := sqlc.New(conn)
	queryWithTx := query.WithTx(tx)

	rollback := func(perr error) error {
		if rerr := tx.Rollback(); rerr != nil {
			perr = fmt.Errorf("%w: database transaction rollback: %w", perr, rerr)
		}
		return perr
	}

	if err := queryWithTx.DeleteUserlessSessionById(ctx.Ctx, id); err != nil {
	    return rollback(fmt.Errorf("delete session information id by %s: %w", id, err))
	}

	if err := tx.Commit(); err != nil {
	    return rollback(fmt.Errorf("commit database transaction after delete session information id by %s: %w", id, err))
	}
	
	return
}

func ValidateUserlessSessionToken(
	ctx   *context.Context,
	pool  *sql.DB,
	token  string, 
	out   *sqlc.UserlessSession,
) (
	err error,
) {
	tokenParts := strings.Split(token, ".")
	if len(tokenParts) != 2 {
		return errors.New("invalid session token")
	}

	id, secret := tokenParts[0], tokenParts[1]

	if err := GetUserlessSession(ctx, pool, id, out); err != nil {
	    return fmt.Errorf("get session information by id %s: %w", id, err)
	}

	secretHash := crypto.HashSecret(secret)

	if bytes.Equal(secretHash, out.SecretHash) {
		return errors.New("invalid session token: hash secret does not equal to the one in database")
	}
	
	return
}
