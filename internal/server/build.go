package server

import (
	"context"
	"fmt"
	"simpleforge/app/event/cmd"
	event_query "simpleforge/app/event/query"
	"simpleforge/app/event/repo"
	health_query "simpleforge/app/health/query"
	health_repo "simpleforge/app/health/repo"
	leaderboard_cmd "simpleforge/app/leaderboard/cmd"
	"simpleforge/app/leaderboard/dispatch"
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
	"simpleforge/endpoint/event"
	"simpleforge/endpoint/health"
	"simpleforge/endpoint/leaderboard"
	"simpleforge/endpoint/metric"
	"simpleforge/endpoint/player"
	"simpleforge/endpoint/ranking"
	"simpleforge/gateway/db"
	"simpleforge/locallib/ldb"
	"simpleforge/locallib/ldispatch"
	"time"
)

func Build() (App, error) {
	startTime := time.Now()

	cfg, err := config.LoadDefault()
	if err != nil {
		return App{}, err
	}

	ctx := context.Background()

	database, err := ldb.NewDb(ctx, cfg.Database)
	database.Ping(ctx)
	fmt.Println("database pinged")
	if err != nil {
		return App{}, err
	}

	// DISPATCHER

	dispatcher := ldispatch.NewDispatcher()

	// DB
	dbHealthDb := db.NewHealthDb(database)
	attributeDb := db.NewAttributeDb(database)
	statDb := db.NewStatDb(database)

	// REPO
	dbHealthRepo := health_repo.NewDbHealthRepo(&dbHealthDb)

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
	createAttributeCmd := metric_cmd.NewUpsertAttributeCmd(dispatcher, attributeCmdRepo)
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
	endpointConfigs := health.Endpoints(
		dbHealthQuery,
	)

	endpointConfigs = append(
		endpointConfigs,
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

	endpointConfigs = append(
		endpointConfigs,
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

	endpointConfigs = append(
		endpointConfigs,
		leaderboard.Endpoints(
			createBoardCommand,
			getBoardByNameQuery,
			deleteBoardCommand,
		)...,
	)

	endpointConfigs = append(
		endpointConfigs,
		event.Endpoints(
			deleteStatEventCommand,
			getStatEventsQuery,
		)...,
	)

	endpointConfigs = append(
		endpointConfigs,
		ranking.Endpoints(
			getRankingsQuery,
		)...,
	)

	return App{
		StartTime:       startTime,
		Db:              database,
		Cfg:             cfg,
		EndpointConfigs: endpointConfigs,
	}, nil
}
