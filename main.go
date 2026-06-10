package main

import (
	"context"
	"fmt"
	"net/http"
	health_query "simpleforge/app/health/query"
	health_queryrepo "simpleforge/app/health/queryrepo"
	leaderboard_cmd "simpleforge/app/leaderboard/cmd"
	leaderboard_cmdrepo "simpleforge/app/leaderboard/cmdrepo"
	leaderboard_query "simpleforge/app/leaderboard/query"
	leaderboard_queryrepo "simpleforge/app/leaderboard/queryrepo"
	"simpleforge/app/metric/cmd"
	"simpleforge/app/metric/cmdrepo"
	metric_query "simpleforge/app/metric/query"
	metric_queryrepo "simpleforge/app/metric/queryrepo"
	player_cmd "simpleforge/app/player/cmd"
	player_cmdrepo "simpleforge/app/player/cmdrepo"
	player_query "simpleforge/app/player/query"
	player_queryrepo "simpleforge/app/player/queryrepo"
	ranking_query "simpleforge/app/ranking/query"
	ranking_queryrepo "simpleforge/app/ranking/queryrepo"
	"simpleforge/config"
	"simpleforge/endpoint/health"
	"simpleforge/endpoint/leaderboard"
	"simpleforge/endpoint/metric"
	"simpleforge/endpoint/player"
	"simpleforge/endpoint/ranking"
	"simpleforge/gateway/cache"
	"simpleforge/gateway/db"
	"simpleforge/locallib/localdb"

	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load("config/local.yaml")
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	database, err := localdb.NewDb(ctx, cfg.Database)
	if err != nil {
		panic(err)
	}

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

	statEventRepo := player_cmdrepo.NewStatEventRepo(db.NewStatEventDb(database))
	statValueRepo := player_queryrepo.NewStatValueRepo(db.NewStatValueDb(database))
	playerRepo := player_cmdrepo.NewPlayerRepo(db.NewPlayerDb(database))
	attributeValueQueryRepo := player_queryrepo.NewAttributeValueQueryRepo(db.NewAttributeValueDb(database))
	attributeValueCommandRepo := player_cmdrepo.NewAttributeValueCommandRepo(db.NewAttributeValueDb(database))

	boardCommandRepo := leaderboard_cmdrepo.NewBoardCommandRepo(db.NewLeaderboardDb(database))
	boardQueryRepo := leaderboard_queryrepo.NewBoardQueryRepo(db.NewLeaderboardDb(database))

	rankingQueryRepo := ranking_queryrepo.NewRankingQueryRepo(db.NewRankingDb(database))

	// COMMAND
	createAttributeCmd := cmd.NewCreateAttributeCmd(attributeCmdRepo)
	createStatCmd := cmd.NewCreateStatCmd(statCmdRepo)
	createStatEventCommand := player_cmd.NewCreateStatEventCmd(statQueryRepo, statEventRepo)
	createPlayerCommand := player_cmd.NewCreatePlayerCmd(playerRepo)
	createAttributeValueCommand := player_cmd.NewCreateAttributeValueCmd(attributeQueryRepo, attributeValueCommandRepo)
	createBoardCommand := leaderboard_cmd.NewCreateBoardCmd(statQueryRepo, attributeQueryRepo, boardCommandRepo)

	// QUERY
	dbHealthQuery := health_query.NewDbHealthQuery(dbHealthRepo)
	cacheHealthQuery := health_query.NewCacheHealthQuery(cacheHealthRepo)

	getAttributeQuery := metric_query.NewAttributeQuery(attributeQueryRepo)
	getAttributesQuery := metric_query.NewAttributesQuery(attributeQueryRepo)
	getStatByNameQuery := metric_query.NewGetStatByNameQuery(statQueryRepo)
	getStatsQuery := metric_query.NewStatsQuery(statQueryRepo)
	getStatValueQuery := player_query.NewGetStatValueQuery(statValueRepo)

	getAttributeValueQuery := player_query.NewGetAttributeValueQuery(attributeQueryRepo, attributeValueQueryRepo)
	getAttributeValuesQuery := player_query.NewGetAttributeValuesQuery(attributeValueQueryRepo)
	getStatValuesQuery := player_query.NewGetStatValuesQuery(statValueRepo)

	getPlayerByIdQuery := player_query.NewGetPlayerByIdQuery(playerRepo)

	getBoardByNameQuery := leaderboard_query.NewGetBoardQuery(boardQueryRepo)

	getRankingsQuery := ranking_query.NewGetRankingsQuery(boardQueryRepo, rankingQueryRepo)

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
			createStatEventCommand,
			getStatValueQuery,
			getPlayerByIdQuery,
			createPlayerCommand,
			getAttributeValueQuery,
			createAttributeValueCommand,
			getAttributeValuesQuery,
			getStatValuesQuery,
		)...,
	)

	endpointsConfigs = append(
		endpointsConfigs,
		leaderboard.Endpoints(
			createBoardCommand,
			getBoardByNameQuery,
		)...,
	)

	endpointsConfigs = append(
		endpointsConfigs,
		ranking.Endpoints(
			getRankingsQuery,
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
