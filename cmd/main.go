package main

import (
	"github.com/thebigmatchplayer/goat-exporter/config"
	"github.com/thebigmatchplayer/goat-exporter/exporter"
	"github.com/thebigmatchplayer/goat-exporter/utils"
)

func main() {
	utils.InitLogger()
	utils.Log.Info("STARTED EXPORTER")

	cfg := config.LoadConfig()

	metrics := exporter.InitMetrics()

	// individual routine to update the metrics without interrupting http handler
	go exporter.StartScraper(metrics, cfg.ExporterStruct.RpcEndpoint, cfg.ExporterStruct.ScrapeInterval)

	exporter.StartHTTPServer(cfg)
}
