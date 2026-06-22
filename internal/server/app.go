package server

import (
	"simpleforge/config"
	"simpleforge/locallib/ldb"
	"simpleforge/locallib/lendpoint"
	"time"
)

type App struct {
	StartTime       time.Time
	Db              *ldb.DB
	Cfg             config.Config
	EndpointConfigs []lendpoint.Config
}
