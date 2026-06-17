package server

import (
	"simpleforge/config"
	"simpleforge/locallib/localdb"
	"simpleforge/locallib/localendpoint"
)

type App struct {
	Db              *localdb.DB
	Cfg             config.Config
	EndpointConfigs []localendpoint.Config
}
