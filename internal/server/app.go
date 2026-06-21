package server

import (
	"simpleforge/config"
	"simpleforge/locallib/ldb"
	"simpleforge/locallib/lendpoint"
)

type App struct {
	Db              *ldb.DB
	Cfg             config.Config
	EndpointConfigs []lendpoint.Config
}
