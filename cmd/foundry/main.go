package main

import (
	"context"
	"log"

	"foundry/internal/api"
	"foundry/internal/config"
	"foundry/internal/database"
	"foundry/internal/services/builder"
	"foundry/internal/services/deployer"
	"foundry/internal/services/logs"
	"foundry/internal/services/queue"

	"github.com/docker/docker/client"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	redisOpts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis url invalid: %v", err)
	}
	redisClient := redis.NewClient(redisOpts)
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("redis connection failed: %v", err)
	}

	dockerClient, err := client.NewClientWithOpts(client.FromEnv, client.WithHost(cfg.DockerHost), client.WithAPIVersionNegotiation())
	if err != nil {
		log.Fatalf("docker client failed: %v", err)
	}

	logger := logs.New(db, redisClient)
	queueClient := queue.New(redisClient)
	builderSvc := builder.New(dockerClient, logger)
	deployerSvc := deployer.New(dockerClient, cfg)
	proxyWriter := deployer.NewProxyWriter(cfg)
	wsHandler := logs.NewWSHandler(redisClient)
	streamer := logs.NewStreamer(dockerClient, logger)

	worker := queue.NewWorker(queueClient, db, builderSvc, deployerSvc, proxyWriter, logger, streamer)
	go worker.Start(context.Background())

	app := api.NewRouter(db, cfg, queueClient, wsHandler)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
