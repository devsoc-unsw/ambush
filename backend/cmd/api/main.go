package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	ambushv1 "backend/gen/ambush/v1"
	"backend/internal/grpcapi"
	"backend/internal/httpapi"
	"backend/internal/repository/postgres"
	"backend/internal/repository/spicedb"
	"backend/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// HTTP serves every endpoint. gRPC serves only ListUserTeams.
const (
	httpAddr = ":8080"
	grpcAddr = ":8067"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer stop()

	pool, err := pgxpool.New(ctx, mustEnv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	spice, err := spicedb.NewClient(
		mustEnv("SPICEDB_ENDPOINT"), mustEnv("SPICEDB_PRESHARED_KEY"),
	)
	if err != nil {
		log.Fatalf("spicedb: %v", err)
	}

	orgRepo := postgres.NewOrgRepo(pool)
	teamRepo := postgres.NewTeamRepo(pool)
	roleRepo := postgres.NewRoleRepo(pool)
	archives := spicedb.NewArchiveRepo(spice)

	teamSvc := service.NewTeamService(
		orgRepo,
		teamRepo,
		spicedb.NewTeamRepo(spice),
		archives,
	)

	roleSvc := service.NewRoleService(
		teamRepo,
		roleRepo,
		spicedb.NewRoleRepo(spice),
		archives,
	)

	memberSvc := service.NewMembershipService(
		roleRepo,
		spicedb.NewMembershipRepo(spice),
		archives,
	)

	// HTTP: the full API.
	httpSrv := &http.Server{
		Addr: httpAddr,
		Handler: httpapi.Routes(
			httpapi.NewTeamHandler(teamSvc),
			httpapi.NewRoleHandler(roleSvc),
			httpapi.NewMembershipHandler(memberSvc),
		),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// gRPC: only ListUserTeams.
	grpcSrv := grpc.NewServer()
	ambushv1.RegisterTeamServiceServer(grpcSrv, grpcapi.NewTeamController(teamSvc))
	reflection.Register(grpcSrv)

	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("listen %s: %v", grpcAddr, err)
	}

	// Run both servers. Whichever stops first (or a signal) shuts down both.
	errc := make(chan error, 2)
	go func() {
		log.Printf("http listening on %s", httpAddr)
		if err := httpSrv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errc <- err
		}
	}()
	go func() {
		log.Printf("grpc listening on %s", grpcAddr)
		errc <- grpcSrv.Serve(lis)
	}()

	select {
	case <-ctx.Done():
		log.Print("shutting down")
	case err := <-errc:
		log.Printf("server stopped: %v", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown: %v", err)
	}
	grpcSrv.GracefulStop()
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("%s is not set", key)
	}
	return v
}
