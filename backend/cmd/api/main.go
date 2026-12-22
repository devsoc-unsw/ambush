package main

import (
	"backend/internal/krej"
	"backend/internal/repository/postgres"
	"backend/internal/repository/spicedb"
	"backend/internal/service"
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	// creates a db pool
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("failed to create pool: %v", err)
	}
	defer pool.Close()

	spice, err := spicedb.NewClient(
		os.Getenv("SPICEDB_ENDPOINT"),
		os.Getenv("SPICEDB_PRESHARED_KEY"),
	)
	if err != nil {
		log.Fatalf("failed to create spicedb client: %v", err)
	}

	// repo maintains fetching / sending data to and from postgres
	orgRepo := postgres.NewOrgRepo(pool)
	teamRepo := postgres.NewTeamRepo(pool)
	roleRepo := postgres.NewRoleRepo(pool)
	archives := spicedb.NewArchiveRepo(spice)

	// service makes calls to repo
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

	// initialise server with handlers
	srv := &http.Server{
		Addr: ":8080",
		Handler: krej.Routes(
			krej.NewTeamHandler(teamSvc),
			krej.NewRoleHandler(roleSvc),
			krej.NewMembershipHandler(memberSvc),
		),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("listening on :8080")
	log.Fatal(srv.ListenAndServe())
}
