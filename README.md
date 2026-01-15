# GOAT Metrics Exporter

A Prometheus exporter for monitoring a GOAT RPC node. It periodically scrapes key RPC metrics and exposes them via an HTTP endpoint in a format compatible with Prometheus.

## Features

- Export GOAT node metrics:
  - Block height
  - Syncing status
  - Peer count
  - Listening status
  - Chain ID
- Expose metrics on `/metrics` endpoint
- Configurable via environment variables (Docker-friendly)

## Getting Started

### Installation

```bash
git clone https://github.com/thebigmatchplayer/goat-exporter.git
cd goat-exporter
go build -o goat-exporter ./cmd
```

### Configuration

Configuration is done via environment variables:

| Environment Variable | Description | Default |
|---------------------|-------------|---------|
| `GOAT_RPC_ENDPOINT` | GOAT RPC endpoint URL | `http://127.0.0.1:8545/` |
| `GOAT_SCRAPE_INTERVAL` | Scrape interval in seconds | `15` |
| `GOAT_EXPORTER_PORT` | Port for metrics HTTP server | `6969` |

### Usage

```bash
# Set environment variables
export GOAT_RPC_ENDPOINT="https://api.goat.com/"
export GOAT_SCRAPE_INTERVAL=15
export GOAT_EXPORTER_PORT=6969

# Run the exporter
./goat-exporter
```

Or run with inline environment variables:

```bash
GOAT_RPC_ENDPOINT="https://api.goat.com/" GOAT_SCRAPE_INTERVAL=15 GOAT_EXPORTER_PORT=6969 ./goat-exporter
```

### Docker Usage

#### Building the Docker Image

```bash
# Build the Docker image
docker build -t goat-exporter:latest .

# Or with a specific tag
docker build -t goat-exporter:v1.0.0 .
```

#### Running the Container

**Option 1: Using Host Network Mode (Recommended for localhost RPC)**

```bash
# Run with host network mode to access localhost RPC endpoints
docker run -d \
  --name goat-exporter \
  --network host \
  -e GOAT_RPC_ENDPOINT="http://localhost:8545/" \
  -e GOAT_SCRAPE_INTERVAL=15 \
  -e GOAT_EXPORTER_PORT=6969 \
  goat-exporter:latest
```

**Option 2: Using Bridge Network (For remote RPC endpoints)**

```bash
# Run with bridge network and port mapping
docker run -d \
  --name goat-exporter \
  -p 6969:6969 \
  -e GOAT_RPC_ENDPOINT="http://your-rpc-endpoint:8545/" \
  -e GOAT_SCRAPE_INTERVAL=15 \
  -e GOAT_EXPORTER_PORT=6969 \
  goat-exporter:latest
```

**Option 3: Connect to RPC in Another Container**

```bash
# If your RPC is running in another Docker container, use container name
docker run -d \
  --name goat-exporter \
  --network your-docker-network \
  -p 6969:6969 \
  -e GOAT_RPC_ENDPOINT="http://goat-node-container:8545/" \
  -e GOAT_SCRAPE_INTERVAL=15 \
  -e GOAT_EXPORTER_PORT=6969 \
  goat-exporter:latest
```

#### Using Docker Compose

Create a `docker-compose.yml` file:

```yaml
version: '3.8'

services:
  goat-exporter:
    image: goat-exporter:latest
    build: .
    container_name: goat-exporter
    network_mode: host  # Use host network to access localhost RPC
    environment:
      - GOAT_RPC_ENDPOINT=http://localhost:8545/
      - GOAT_SCRAPE_INTERVAL=15
      - GOAT_EXPORTER_PORT=6969
    restart: unless-stopped
```

**Note:** When using `network_mode: host`, you don't need to specify `ports` mapping as the container uses the host's network directly. The metrics will be available at `http://localhost:6969/metrics`.

Then run:

```bash
docker-compose up -d
```

#### Viewing Logs

```bash
# View logs
docker logs goat-exporter

# Follow logs
docker logs -f goat-exporter
```

#### Stopping the Container

```bash
# Stop the container
docker stop goat-exporter

# Remove the container
docker rm goat-exporter
```

### Prometheus Scrape Config

Add this to your Prometheus `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: "goat"
    static_configs:
      - targets: ["localhost:6969"]
```

## Metrics

| Metric Name            | Description                                      |
|------------------------|--------------------------------------------------|
| `goat_block_height` | Current GOAT block height                     |
| `goat_syncing`      | Syncing status (`1 = true`, `0 = false`)         |
| `goat_peer_count`   | Number of connected peers                        |
| `goat_listening`    | Whether the node is listening (`1 = true`, `0`)  |
| `goat_chain_id`     | Chain ID of the GOAT network                  |

## License

MIT License