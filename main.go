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
	"simpleforge/config"
	"simpleforge/endpoint/health"
	"simpleforge/endpoint/metric"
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
	if err != nil {
		panic(err)
	}

	// DB
	dbHealthDb := db.NewHealthDb(database)
	attributeGroupDb := db.NewAttributeGroupDb(database)

	// CACHE
	cacheHealthCache := cache.NewHealthCache(redisClient)
	_ = cache.NewAttributeGroupCache(redisClient)

	// REPO
	dbHealthRepo := health_queryrepo.NewDbHealthRepo(&dbHealthDb)
	cacheHealthRepo := health_queryrepo.NewCacheHealthRepo(cacheHealthCache)
	attributeGroupCmdRepo := cmdrepo.NewAttributeGroupRepo(attributeGroupDb)
	attributeGroupQueryRepo := metric_queryrepo.NewAttributeGroupQuery(attributeGroupDb)

	// COMMAND
	createAttributeGroupCmd := cmd.NewCreateAttributeGroupCmd(attributeGroupCmdRepo)

	// QUERY
	dbHealthQuery := health_query.NewDbHealthQuery(dbHealthRepo)
	cacheHealthQuery := health_query.NewCacheHealthQuery(cacheHealthRepo)
	getAttributeGroupQuery := metric_query.NewAttributeGroupQuery(attributeGroupQueryRepo)
	getAttributeGroupsQuery := metric_query.NewAttributeGroupsQuery(attributeGroupQueryRepo)

	// ENDPOINT
	endpointsConfigs := health.Endpoints(
		dbHealthQuery,
		cacheHealthQuery,
	)

	endpointsConfigs = append(
		endpointsConfigs,
		metric.Endpoints(
			createAttributeGroupCmd,
			getAttributeGroupQuery,
			getAttributeGroupsQuery,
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
