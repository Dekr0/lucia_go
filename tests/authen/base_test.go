package userless

import (
	"database/sql"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/Dekr0/miniauth/lib/authen/userless"
	"github.com/Dekr0/miniauth/lib/context"

	_ "github.com/mattn/go-sqlite3"
)

func DefaultContext(t *testing.T, out *context.Context) {
	out.Ctx = t.Context()
	out.Logger = slog.Default()
	out.UserData = nil
}

func TestCreateSession(t *testing.T) {
	db := os.Getenv("GOOSE_DBSTRING")

	pool, err := sql.Open("sqlite3", db)
	if err != nil {
	    t.Fatal(err) 
	}
	defer func ()  {
		if err := pool.Close(); err != nil {
		   t.Fatal(err) 
		}
	}()

	var ctx context.Context
	DefaultContext(t, &ctx)

	var session userless.UserlessSessionWithToken

	if err := userless.CreateUserlessSession(&ctx, pool, 192, &session); err != nil {
	    t.Fatal(err)
	}
}

func TestGetSession(t *testing.T) {
	db := os.Getenv("GOOSE_DBSTRING")

	pool, err := sql.Open("sqlite3", db)
	if err != nil {
		t.Fatal(err)
	}
	defer func ()  {
		if err := pool.Close(); err != nil {
		   t.Fatal(err) 
		}
	}()

	var ctx context.Context
	DefaultContext(t, &ctx)

	var session userless.UserlessSessionWithToken
	if err := userless.CreateUserlessSession(&ctx, pool, 192, &session); err != nil {
		t.Fatal(err)
	}

	time.Sleep(time.Second * 8)

	var storedSession userless.UserlessSessionWithToken
	if err := userless.ValidateUserlessSessionToken(
		&ctx,
		 pool,
		 session.Token, 
		&storedSession.Session,
	); err != nil {
	    t.Fatal(err)
	}

	if err := userless.GetUserlessSession(
		&ctx,
		 pool,
		 session.Session.ID,
		&storedSession.Session,
	); err == nil {
		t.Fatalf(
			"expect session %s was expired and deleted from the database",
			session.Session.ID,
		)
	} else {
		t.Log(err)
	}
}
