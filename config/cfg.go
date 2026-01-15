package config

import (
	"os"
	"strconv"

	"github.com/thebigmatchplayer/goat-exporter/utils"

	"go.uber.org/zap"
)

type Config struct {
	ExporterStruct struct {
		RpcEndpoint    string // Set via GOAT_RPC_ENDPOINT environment variable
		ScrapeInterval int    // Set via GOAT_SCRAPE_INTERVAL environment variable
		Port           int    // Set via GOAT_EXPORTER_PORT environment variable
	}
}

func LoadConfig() *Config {
	var cfg Config

	if envRpcEndpoint := os.Getenv("GOAT_RPC_ENDPOINT"); envRpcEndpoint != "" {
		cfg.ExporterStruct.RpcEndpoint = envRpcEndpoint
		utils.Log.Info("Using RPC endpoint from environment variable",
			zap.String("rpc_endpoint", envRpcEndpoint),
		)
	} else {
		cfg.ExporterStruct.RpcEndpoint = "http://127.0.0.1:8545/"
		utils.Log.Warn("RPC endpoint not set via GOAT_RPC_ENDPOINT, using default",
			zap.String("rpc_endpoint", cfg.ExporterStruct.RpcEndpoint),
		)
	}

	if envScrapeInterval := os.Getenv("GOAT_SCRAPE_INTERVAL"); envScrapeInterval != "" {
		if interval, err := strconv.Atoi(envScrapeInterval); err == nil {
			cfg.ExporterStruct.ScrapeInterval = interval
			utils.Log.Info("Using scrape interval from environment variable",
				zap.Int("scrape_interval", interval),
			)
		} else {
			cfg.ExporterStruct.ScrapeInterval = 15
			utils.Log.Warn("Invalid scrape interval in GOAT_SCRAPE_INTERVAL, using default",
				zap.String("value", envScrapeInterval),
				zap.Int("default", 15),
				zap.Error(err),
			)
		}
	} else {
		cfg.ExporterStruct.ScrapeInterval = 15
		utils.Log.Warn("Scrape interval not set via GOAT_SCRAPE_INTERVAL, using default",
			zap.Int("scrape_interval", 15),
		)
	}

	// Port from environment variable
	if envPort := os.Getenv("GOAT_EXPORTER_PORT"); envPort != "" {
		if port, err := strconv.Atoi(envPort); err == nil {
			cfg.ExporterStruct.Port = port
			utils.Log.Info("Using port from environment variable",
				zap.Int("port", port),
			)
		} else {
			cfg.ExporterStruct.Port = 6969
			utils.Log.Warn("Invalid port in GOAT_EXPORTER_PORT, using default",
				zap.String("value", envPort),
				zap.Int("default", 6969),
				zap.Error(err),
			)
		}
	} else {
		cfg.ExporterStruct.Port = 6969
		utils.Log.Warn("Port not set via GOAT_EXPORTER_PORT, using default",
			zap.Int("port", 6969),
		)
	}

	return &cfg
}
