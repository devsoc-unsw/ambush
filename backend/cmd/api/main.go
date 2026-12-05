package main

import (
	"backend/internal/jerk"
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

/*
Pass in dbpool with dbpool as a struct fakeOrgs to allow testing
without actually requiring a real postgres instance

What is a Database pool?

	A database pool contains multiple connections points in which a query
	can go to and occupy a single connection point, perform the query and then release
	back into the pool. If none are free it opens up a new connection point as long as
	its under the pool limit.

	Analogy: A database pool is like fleet of car hires. Building
	a new car for every ride is expensive, sharing a single car
	for all rides forms large queues.
*/
func main() {
	ctx := context.Background()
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
		log.Fatalf("failed to create spicedb: %v", err)
	}

	orgRepo := postgres.NewOrgRepo(pool)
	teamRepo := postgres.NewTeamRepo(pool)
	roleRepo := postgres.NewRoleRepo(pool)

	teamSvc := service.NewTeamService(
		orgRepo,
		teamRepo,
		spicedb.NewTeamRepo(spice),
	)

	roleSvc := service.NewRoleService(
		teamRepo,
		roleRepo,
		spicedb.NewRoleRepo(spice),
	)

	memberSvc := service.NewMembershipService(
		roleRepo,
		spicedb.NewMembershipRepo(spice),
	)

	handler := jerk.NewHandler(teamSvc, roleSvc, memberSvc)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           jerk.Routes(handler),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("listening on :8080")
	log.Fatal(srv.ListenAndServe())
}
