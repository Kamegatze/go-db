package main

import (
	"database/sql"
	"embed"
	"fmt"
	"log"

	"github.com/gookit/config/v2"
	"github.com/gookit/config/v2/yaml"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var embededMigration embed.FS

type DataSourceConfig struct {
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	Host     string `mapstructure:"host"`
	Port     int32  `mapstructure:"port"`
}

func (datasource DataSourceConfig) CreateConnectionString() (string, error) {
	variableError := []string{}

	if datasource.Host == "" {
		variableError = append(variableError, "Host: ''")
	}

	if datasource.Port == 0 {
		variableError = append(variableError, "Port: 0")
	}

	if datasource.Username == "" {
		variableError = append(variableError, "Username: ''")
	}

	if datasource.Password == "" {
		variableError = append(variableError, "Password: ''")
	}

	if datasource.Database == "" {
		variableError = append(variableError, "Database: ''")
	}

	if len(variableError) > 0 {
		return "", fmt.Errorf("several variable incorrect: %#v", variableError)
	}

	return fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=disable", datasource.Host, datasource.Port, datasource.Username, datasource.Password, datasource.Database), nil
}

func main() {

	config.WithOptions(config.ParseEnv)

	config.AddDriver(yaml.Driver)

	if err := config.LoadFiles("resources/config.yml"); err != nil {
		log.Panic(err)
	}

	fmt.Printf("config data: \n %#v\n", config.Data())

	dataSourceConfig := DataSourceConfig{}

	if err := config.BindStruct("datasource", &dataSourceConfig); err != nil {
		log.Panic(err)
	}

	fmt.Printf("config data: \n %#v\n", dataSourceConfig)

	connStr, err := dataSourceConfig.CreateConnectionString()

	if err != nil {
		log.Panic(err)
	}

	db, err := sql.Open("postgres", connStr)

	if err != nil {
		log.Panic(err)
	}

	defer db.Close()

	goose.SetBaseFS(embededMigration)

	if err := goose.SetDialect("postgres"); err != nil {
		log.Panic(err)
	}

	if err := goose.Up(db, "migrations"); err != nil {
		log.Panic(err)
	}
}
