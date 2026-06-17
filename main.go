package main

import (
	"context"
	"fmt"
	"net/http"
	"simpleforge/app/event/cmd"
	event_query "simpleforge/app/event/query"
	"simpleforge/app/event/repo"
	health_query "simpleforge/app/health/query"
	health_repo "simpleforge/app/health/repo"
	leaderboard_cmd "simpleforge/app/leaderboard/cmd"
	leaderboard_query "simpleforge/app/leaderboard/query"
	leaderboard_repo "simpleforge/app/leaderboard/repo"
	metric_cmd "simpleforge/app/metric/cmd"
	metric_query "simpleforge/app/metric/query"
	metric_repo "simpleforge/app/metric/repo"
	player_cmd "simpleforge/app/player/cmd"
	player_query "simpleforge/app/player/query"
	player_repo "simpleforge/app/player/repo"
	ranking_query "simpleforge/app/ranking/query"
	ranking_repo "simpleforge/app/ranking/repo"
	"simpleforge/config"
	"simpleforge/dispatch"
	"simpleforge/endpoint/event"
	"simpleforge/endpoint/health"
	"simpleforge/endpoint/leaderboard"
	"simpleforge/endpoint/metric"
	"simpleforge/endpoint/player"
	"simpleforge/endpoint/ranking"
	"simpleforge/gateway/cache"
	"simpleforge/gateway/db"
	"simpleforge/locallib/localdb"
	"simpleforge/locallib/localdispatch"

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

	// DISPATCHER

	dispatcher := localdispatch.NewDispatcher()

	// DB
	dbHealthDb := db.NewHealthDb(database)
	attributeDb := db.NewAttributeDb(database)
	statDb := db.NewStatDb(database)

	// CACHE
	cacheHealthCache := cache.NewHealthCache(redisClient)

	// REPO
	dbHealthRepo := health_repo.NewDbHealthRepo(&dbHealthDb)
	cacheHealthRepo := health_repo.NewCacheHealthRepo(cacheHealthCache)

	attributeCmdRepo := metric_repo.NewAttributeRepo(attributeDb)
	attributeQueryRepo := metric_repo.NewAttributeRepo(attributeDb)
	statCmdRepo := metric_repo.NewStatRepo(statDb)
	statQueryRepo := metric_repo.NewStatRepo(statDb)

	statEventRepo := repo.NewStatEventRepo(statDb, db.NewStatEventDb(database))
	statValueRepo := player_repo.NewStatValueRepo(db.NewStatValueDb(database))
	playerRepo := player_repo.NewPlayerRepo(db.NewPlayerDb(database))
	attributeValueQueryRepo := player_repo.NewAttributeValueRepo(db.NewAttributeValueDb(database))
	attributeValueCommandRepo := player_repo.NewAttributeValueRepo(db.NewAttributeValueDb(database))

	boardCommandRepo := leaderboard_repo.NewBoardRepo(db.NewLeaderboardDb(database))
	boardQueryRepo := leaderboard_repo.NewBoardRepo(db.NewLeaderboardDb(database))

	rankingQueryRepo := ranking_repo.NewRankingQueryRepo(db.NewRankingDb(database))

	// COMMAND
	createAttributeCmd := metric_cmd.NewUpsertAttributeCmd(attributeCmdRepo)
	createStatCmd := metric_cmd.NewUpsertStatCmd(dispatcher, statCmdRepo)
	createStatEventCommand := cmd.NewCreateStatEventCmd(statQueryRepo, statEventRepo)
	createPlayerCommand := player_cmd.NewCreatePlayerCmd(playerRepo)
	createAttributeValueCommand := player_cmd.NewUpsertAttributeValueCmd(attributeQueryRepo, attributeValueCommandRepo)
	createBoardCommand := leaderboard_cmd.NewUpsertBoardCmd(statQueryRepo, attributeQueryRepo, boardCommandRepo)
	updatePlayerCommand := player_cmd.NewUpdatePlayerCmd(playerRepo)
	deleteAttributeCommand := metric_cmd.NewDeleteAttributeCmd(dispatcher, attributeCmdRepo)
	deleteStatCommand := metric_cmd.NewDeleteStatCmd(dispatcher, statCmdRepo)
	deletePlayerCommand := player_cmd.NewDeletePlayerCmd(playerRepo)
	deleteBoardCommand := leaderboard_cmd.NewDeleteBoardCmd(boardCommandRepo)
	deleteStatEventCommand := cmd.NewDeleteStatEventCommand(statEventRepo)
	deleteAttributeValueCommand := player_cmd.NewDeleteAttributeValueCmd(attributeValueCommandRepo)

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

	getStatEventsQuery := event_query.NewStatEventsQuery(statEventRepo)

	// LISTENERS

	dispatch.RegisterMetricChangedLeaderboardListener(dispatcher, statQueryRepo, attributeQueryRepo, boardQueryRepo)

	// ENDPOINT
	endpointsConfigs := health.Endpoints(
		dbHealthQuery,
		cacheHealthQuery,
	)

	endpointsConfigs = append(
		endpointsConfigs,
		metric.Endpoints(
			dispatcher,
			createAttributeCmd,
			getAttributeQuery,
			getAttributesQuery,
			createStatCmd,
			getStatByNameQuery,
			getStatsQuery,
			deleteAttributeCommand,
			deleteStatCommand,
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
			updatePlayerCommand,
			deletePlayerCommand,
			deleteAttributeValueCommand,
		)...,
	)

	endpointsConfigs = append(
		endpointsConfigs,
		leaderboard.Endpoints(
			createBoardCommand,
			getBoardByNameQuery,
			deleteBoardCommand,
		)...,
	)

	endpointsConfigs = append(
		endpointsConfigs,
		event.Endpoints(
			deleteStatEventCommand,
			getStatEventsQuery,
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
