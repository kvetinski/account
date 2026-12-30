//go:build integration

package test

import (
	"context"
	"database/sql"
	"log/slog"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/kvetinski/account/internal/adapters/grpcapi"
	"github.com/kvetinski/account/internal/adapters/grpcapi/accountv1"
	"github.com/kvetinski/account/internal/adapters/repository"
	accountsvc "github.com/kvetinski/account/internal/service/account"
	"github.com/kvetinski/account/internal/testdb"
)

func TestIntegrationGRPCCreateGetUpdateDelete(t *testing.T) {
	db := testdb.Open(t)
	client := setupIntegrationGRPCClient(t, db)
	phone := testdb.Phone()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	created, err := client.CreateAccount(ctx, &accountv1.CreateAccountRequest{Phone: phone})
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}
	testdb.CleanupAccount(t, db, created.GetAccount().GetId())
	if created.GetAccount().GetNick() == "" {
		t.Fatal("expected generated nick, got empty")
	}

	got, err := client.GetAccount(ctx, &accountv1.GetAccountRequest{Id: created.GetAccount().GetId()})
	if err != nil {
		t.Fatalf("GetAccount failed: %v", err)
	}
	if got.GetAccount().GetPhone() != phone {
		t.Fatalf("expected phone %s, got %s", phone, got.GetAccount().GetPhone())
	}

	nick := testdb.Nick()
	updated, err := client.UpdateNick(ctx, &accountv1.UpdateNickRequest{Id: created.GetAccount().GetId(), Nick: nick})
	if err != nil {
		t.Fatalf("UpdateNick failed: %v", err)
	}
	if updated.GetAccount().GetNick() != nick {
		t.Fatalf("expected nick %s, got %s", nick, updated.GetAccount().GetNick())
	}

	if _, err = client.DeleteAccount(ctx, &accountv1.DeleteAccountRequest{Id: created.GetAccount().GetId()}); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}

	_, err = client.GetAccount(ctx, &accountv1.GetAccountRequest{Id: created.GetAccount().GetId()})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("expected NotFound after delete, got %v", status.Code(err))
	}
}

func TestIntegrationGRPCDuplicatePhone(t *testing.T) {
	db := testdb.Open(t)
	client := setupIntegrationGRPCClient(t, db)
	phone := testdb.Phone()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	first, err := client.CreateAccount(ctx, &accountv1.CreateAccountRequest{Phone: phone})
	if err != nil {
		t.Fatalf("first CreateAccount failed: %v", err)
	}

	testdb.CleanupAccount(t, db, first.GetAccount().GetId())
	second, err := client.CreateAccount(ctx, &accountv1.CreateAccountRequest{Phone: phone})
	if err == nil {
		testdb.CleanupAccount(t, db, second.GetAccount().GetId())
	}
	if status.Code(err) != codes.AlreadyExists {
		t.Fatalf("expected AlreadyExists, got %v", status.Code(err))
	}
}

func setupIntegrationGRPCClient(t *testing.T, db *sql.DB) accountv1.AccountServiceClient {
	t.Helper()

	repo := repository.New(db)
	svc := accountsvc.New(repo)
	server := grpcapi.NewServer(svc, slog.Default())

	grpcServer := grpc.NewServer()
	accountv1.RegisterAccountServiceServer(grpcServer, server)

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen grpc: %v", err)
	}

	t.Cleanup(grpcServer.Stop)
	go func() {
		_ = grpcServer.Serve(lis)
	}()

	dialCtx, cancelDial := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelDial()

	conn, err := grpc.DialContext(
		dialCtx,
		lis.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("dial grpc: %v", err)
	}

	t.Cleanup(func() { _ = conn.Close() })
	return accountv1.NewAccountServiceClient(conn)
}
