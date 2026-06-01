package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	health_query "simpleforge/app/health/query"
	health_queryrepo "simpleforge/app/health/queryrepo"
	"simpleforge/app/metric/cmd"
	"simpleforge/app/metric/cmdrepo"
	metric_query "simpleforge/app/metric/query"
	metric_queryrepo "simpleforge/app/metric/queryrepo"
	player_cmd "simpleforge/app/player/cmd"
	player_cmdrepo "simpleforge/app/player/cmdrepo"
	"simpleforge/config"
	"simpleforge/endpoint/health"
	"simpleforge/endpoint/metric"
	"simpleforge/endpoint/player"
	"simpleforge/gateway/cache"
	"simpleforge/gateway/db"
	"simpleforge/locallib/localdb"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load("config/local.yaml")
	if err != nil {
		panic(err)
	}

	dbURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.Database.User, cfg.Database.Password),
		Host:   fmt.Sprintf("%s:%d", cfg.Database.Host, cfg.Database.Port),
		Path:   cfg.Database.Name,
	}

	poolConfig, err := pgxpool.ParseConfig(dbURL.String())
	if err != nil {
		panic(err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		panic(err)
	}
	database := localdb.NewDb(pool)

	redisClient := redis.NewClient(
		&redis.Options{
			Addr: fmt.Sprintf("%s:%d", cfg.Cache.Host, cfg.Cache.Port),
		},
	)

	// DB
	dbHealthDb := db.NewHealthDb(database)
	attributeDb := db.NewAttributeDb(database)
	statDb := db.NewStatDb(database)

	// CACHE
	cacheHealthCache := cache.NewHealthCache(redisClient)

	// REPO
	dbHealthRepo := health_queryrepo.NewDbHealthRepo(&dbHealthDb)
	cacheHealthRepo := health_queryrepo.NewCacheHealthRepo(cacheHealthCache)

	attributeCmdRepo := cmdrepo.NewAttributeRepo(attributeDb)
	attributeQueryRepo := metric_queryrepo.NewAttributeQuery(attributeDb)
	statCmdRepo := cmdrepo.NewStatRepo(statDb)
	statQueryRepo := metric_queryrepo.NewStatQuery(statDb)

	playerStatEventRepo := player_cmdrepo.NewPlayerStatEventRepo(db.NewPlayerStatEventDb(database))

	// COMMAND
	createAttributeCmd := cmd.NewCreateAttributeCmd(attributeCmdRepo)
	createStatCmd := cmd.NewCreateStatCmd(statCmdRepo)
	createPlayerStatEventCommand := player_cmd.NewCreatePlayerStatEventCmd(statQueryRepo, playerStatEventRepo)

	// QUERY
	dbHealthQuery := health_query.NewDbHealthQuery(dbHealthRepo)
	cacheHealthQuery := health_query.NewCacheHealthQuery(cacheHealthRepo)
	getAttributeQuery := metric_query.NewAttributeQuery(attributeQueryRepo)
	getAttributesQuery := metric_query.NewAttributesQuery(attributeQueryRepo)
	getStatByNameQuery := metric_query.NewGetStatByNameQuery(statQueryRepo)
	getStatsQuery := metric_query.NewStatsQuery(statQueryRepo)

	// ENDPOINT
	endpointsConfigs := health.Endpoints(
		dbHealthQuery,
		cacheHealthQuery,
	)

	endpointsConfigs = append(
		endpointsConfigs,
		metric.Endpoints(
			createAttributeCmd,
			getAttributeQuery,
			getAttributesQuery,
			createStatCmd,
			getStatByNameQuery,
			getStatsQuery,
		)...,
	)

	endpointsConfigs = append(
		endpointsConfigs,
		player.Endpoints(
			createPlayerStatEventCommand,
		)...,
	)

	if len(endpointsConfigs) > 0 {
		for _, config := range endpointsConfigs {
			endpoint := config.Build(database.RunTx)
			http.Handle(fmt.Sprintf("%s %s", endpoint.Method.String(), endpoint.Path.String()), endpoint.Handler)
		}
	}

	fmt.Println(fmt.Sprintf("listening on :%d", cfg.Port))
	err = http.ListenAndServe(fmt.Sprintf(":%d", cfg.Port), nil)
	if err != nil {
		panic(err)
	}
}
