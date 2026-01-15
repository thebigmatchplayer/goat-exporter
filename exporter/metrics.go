package exporter

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	BlockHeight prometheus.Gauge
	Syncing     prometheus.Gauge
	Listening   prometheus.Gauge
	PeerCount   prometheus.Gauge
	ChainID     prometheus.Gauge
}

func InitMetrics() *Metrics {
	m := &Metrics{
		BlockHeight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "goat_block_height",
			Help: "Current GOAT block height",
		}),
		Syncing: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "goat_syncing",
			Help: "Whether the GOAT node is syncing (1 = true, 0 = false)",
		}),
		Listening: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "goat_listening",
			Help: "Whether the GOAT node is listening for peers (1 = true, 0 = false)",
		}),
		PeerCount: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "goat_peer_count",
			Help: "Number of peers connected to the GOAT node",
		}),
		ChainID: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "goat_chain_id",
			Help: "Chain ID of the GOAT network",
		}),
	}

	prometheus.MustRegister(m.BlockHeight, m.Syncing, m.Listening, m.PeerCount, m.ChainID)
	return m
}
