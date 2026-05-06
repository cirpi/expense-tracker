package main

import (
	"database/sql"
	"net/http"

	"github.com/cirpi/expense-tracker/internal/account"
	"github.com/cirpi/expense-tracker/internal/account/repo"

	Cfg "github.com/cirpi/baselib/config"
	Sql "github.com/cirpi/baselib/db/sql"
)

type Config struct {
	DbCfg Sql.Config `yaml:"db"`
}

func main() {
	cfgPath := "./config.yaml"
	cfg := Config{}
	er := Cfg.InitConfig(cfgPath, &cfg)
	if er != nil {
		panic(er)
	}
	conn, er := Sql.NewMysqlConn(cfg.DbCfg)
	if er != nil {
		panic(er)
	}
	mux := http.NewServeMux()
	initAccounts(mux, conn)
	er = http.ListenAndServe(":8000", mux)
	if er != nil {
		panic(er)
	}
}

func initAccounts(mux *http.ServeMux, conn *sql.DB) {
	repo := repo.NewMysqlRepo(conn)
	svc := account.NewService(repo)
	handler := account.NewHandler(svc)
	handler.RegisterRoutes(mux)
}
