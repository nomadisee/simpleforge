package main

import (
	"fmt"
	"net/http"
	"simpleforge/app/health/query"
	"simpleforge/app/health/queryrepo"
	"simpleforge/config"
	"simpleforge/endpoint/health"
	"simpleforge/gateway/cache"
	"simpleforge/gateway/db"

	"github.com/jackc/pgx"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load("config/local.yaml")
	if err != nil {
		panic(err)
	}

	conn, err := pgx.Connect(
		pgx.ConnConfig{
			Host:     cfg.Database.Host,
			Port:     uint16(cfg.Database.Port),
			Database: cfg.Database.Name,
			User:     cfg.Database.User,
			Password: cfg.Database.Password,
		},
	)

	redisClient := redis.NewClient(
		&redis.Options{
			Addr: fmt.Sprintf("%s:%d", cfg.Cache.Host, cfg.Cache.Port),
		},
	)
	if err != nil {
		panic(err)
	}

	// DB
	dbHealthDb := db.NewHealthDb(conn)

	// CACHE
	cacheHealthCache := cache.NewHealthCache(redisClient)

	// REPO
	dbHealthRepo := queryrepo.NewDbHealthRepo(&dbHealthDb)
	cacheHealthRepo := queryrepo.NewCacheHealthRepo(cacheHealthCache)

	// QUERY
	dbHealthQuery := query.NewDbHealthQuery(dbHealthRepo)
	cacheHealthQuery := query.NewCacheHealthQuery(cacheHealthRepo)

	endpoints := health.Endpoints(
		dbHealthQuery,
		cacheHealthQuery,
	)

	if len(endpoints) > 0 {
		for _, ep := range endpoints {
			http.Handle(ep.Path.String(), ep.Handler)
		}
	}

	fmt.Println(fmt.Sprintf("listening on :%d", cfg.Port))
	err = http.ListenAndServe(fmt.Sprintf(":%d", cfg.Port), nil)
	if err != nil {
		panic(err)
	}
}
