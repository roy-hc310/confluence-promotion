package core_persistence

import (
	core_config "confluence-promotion/core-internal/config"
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"gorm.io/plugin/dbresolver"
)

type PostgresInfraHandler1 struct {
	DbRead  *pgxpool.Pool
	DbWrite *pgxpool.Pool
}

type PostgresInfraHandler struct {
	GormDB *gorm.DB
}

func NewPostgresInfraHandler1() *PostgresInfraHandler1 {
	dsnRead := fmt.Sprintf("host=%s user=%s password=%s dbname=%s search_path=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
		core_config.GlobalEnv.DBReadHost, core_config.GlobalEnv.DBReadUser, core_config.GlobalEnv.DBReadPass, core_config.GlobalEnv.DBReadName, core_config.GlobalEnv.DBReadSchema, core_config.GlobalEnv.DBReadPort)

	dbReadConfig, err := pgxpool.ParseConfig(dsnRead)
	if err != nil {
		log.Fatal().Msg(err.Error())
	}
	dbReadConfig.MaxConns = 10
	dbReadConfig.MinConns = 0
	dbReadConfig.MaxConnLifetime = time.Hour
	dbReadConfig.MaxConnIdleTime = time.Minute * 30
	dbReadConfig.HealthCheckPeriod = time.Minute * 5

	dbRead, err := pgxpool.NewWithConfig(context.Background(), dbReadConfig)
	if err != nil {
		log.Fatal().Msg(err.Error())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := dbRead.Ping(ctx); err != nil {
		log.Fatal().Msg(err.Error())
		println("Can't Connect to Postgres (Read)")
	}

	// readQuery := sqlc.New(dbReadPool)

	dsnWrite := fmt.Sprintf("host=%s user=%s password=%s dbname=%s search_path=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
		core_config.GlobalEnv.DBWriteHost, core_config.GlobalEnv.DBWriteUser, core_config.GlobalEnv.DBWritePass, core_config.GlobalEnv.DBWriteName, core_config.GlobalEnv.DBWriteSchema, core_config.GlobalEnv.DBWritePort)

	dbWriteConfig, err := pgxpool.ParseConfig(dsnWrite)
	if err != nil {
		log.Fatal().Msg(err.Error())
	}
	dbWriteConfig.MaxConns = 10
	dbWriteConfig.MinConns = 0
	dbWriteConfig.MaxConnLifetime = time.Hour
	dbWriteConfig.MaxConnIdleTime = time.Minute * 30
	dbWriteConfig.HealthCheckPeriod = time.Minute * 5

	dbWrite, err := pgxpool.NewWithConfig(context.Background(), dbWriteConfig)
	if err != nil {
		log.Fatal().Msg(err.Error())
	}

	if err := dbWrite.Ping(ctx); err != nil {
		log.Fatal().Msg(err.Error())
		println("Can't Connect to Postgres (Read)")
	}

	// writeQuery := sqlc.New(dbWritePool)

	return &PostgresInfraHandler1{
		DbRead:  dbRead,
		DbWrite: dbWrite,
	}
}

func NewPostgresInfraHandler() *PostgresInfraHandler {
	dsnWrite := fmt.Sprintf("host=%s user=%s password=%s dbname=%s search_path=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
		core_config.GlobalEnv.DBWriteHost, core_config.GlobalEnv.DBWriteUser, core_config.GlobalEnv.DBWritePass, core_config.GlobalEnv.DBWriteName, core_config.GlobalEnv.DBWriteSchema, core_config.GlobalEnv.DBWritePort)

	dsnRead := fmt.Sprintf("host=%s user=%s password=%s dbname=%s search_path=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
		core_config.GlobalEnv.DBReadHost, core_config.GlobalEnv.DBReadUser, core_config.GlobalEnv.DBReadPass, core_config.GlobalEnv.DBReadName, core_config.GlobalEnv.DBReadSchema, core_config.GlobalEnv.DBReadPort)

	gormConfig := &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
		Logger: logger.Default.LogMode(logger.Info),
	}

	gormDB, err := gorm.Open(postgres.Open(dsnWrite), gormConfig)
	if err != nil {
		log.Fatal().Msgf("failed to connect to Postgres (Write): %v", err)
	}

	err = gormDB.Use(
		dbresolver.Register(dbresolver.Config{
			Replicas: []gorm.Dialector{postgres.Open(dsnRead)},
		}).
			SetMaxIdleConns(0).
			SetMaxOpenConns(10).
			SetConnMaxLifetime(time.Hour).
			SetConnMaxIdleTime(30 * time.Minute),
	)
	if err != nil {
		log.Fatal().Msgf("failed to register read DB: %v", err)
	}

	testDB, err := gormDB.DB()
	if err != nil {
		log.Fatal().Msgf("failed to get sql.DB from GORM: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = testDB.PingContext(ctx)
	if err != nil {
		log.Fatal().Msgf("failed to ping Postgres (Write): %v", err)
	}

	return &PostgresInfraHandler{
		GormDB: gormDB,
	}
}

func (p *PostgresInfraHandler) BeginTx(ctx context.Context, opts *sql.TxOptions) (*gorm.DB, error) {
	tx := p.GormDB.Begin(opts)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return tx, nil
}

// func (p *PostgresInfraHandler) Query(ctx context.Context, queryString string, params []interface{}) (*gorm.DB, error) {

// }

// func (p *PostgresInfraHandler) BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error) {
// 	tx, err := p.DbWrite.BeginTx(ctx, options)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return tx, nil
// }

// func (p *PostgresInfraHandler) Query(ctx context.Context, queryString string, params []interface{}) (pgx.Rows, error) {
// 	rows, err := p.DbRead.Query(ctx, queryString, params...)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return rows, nil
// }

// func (p *PostgresInfraHandler) TotalItems(totalItems *string, ctx context.Context, queryString string, params []interface{}) error {
// 	err := p.DbRead.QueryRow(ctx, queryString, params...).Scan(&totalItems)
// 	if err != nil {
// 		return err
// 	}

// 	return nil
// }
