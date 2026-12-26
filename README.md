# Brother Printer Exporter

A Prometheus exporter for Brother printers that collects metrics via SNMP.

**Image**: `ghcr.io/d0ugal/brother-exporter:v1.12.136`

## Metrics

| Metric | Type | Labels | Description |
| --- | --- | --- | --- |
| `brother_printer_connection_status` | gauge | `host` | Brother host connection status (1=connected, 0=disconnected) |
| `brother_printer_connection_errors_total` | counter | `host`, `error_type` | Total number of connection errors to Brother host |
| `brother_printer_info` | gauge | `host`, `model`, `serial`, `firmware`, `type`, `mac` | Information about the Brother host |
| `brother_printer_restart_timestamp` | gauge | `host` | Unix timestamp when Brother host was last restarted (use time() - brother_printer_restart_timestamp for uptime) |
| `brother_printer_status` | gauge | `host`, `status` | Brother host status (1=ready, 0=not_ready) |
| `brother_printer_toner_level_percent` | gauge | `host`, `color` | Brother host toner level percentage |
| `brother_printer_toner_status` | gauge | `host`, `color`, `status` | Brother host toner status (1=ok, 0=low/empty) |
| `brother_printer_ink_level_percent` | gauge | `host`, `color` | Brother host ink level percentage |
| `brother_printer_ink_status` | gauge | `host`, `color`, `status` | Brother host ink status (1=ok, 0=low/empty) |
| `brother_printer_drum_level_percent` | gauge | `host`, `color` | Brother host drum level percentage |
| `brother_printer_drum_status` | gauge | `host`, `color`, `status` | Brother host drum status (1=ok, 0=low/empty) |
| `brother_printer_paper_tray_status` | gauge | `host`, `tray`, `status` | Brother host paper tray status (1=ok, 0=empty/error) |
| `brother_printer_pages` | gauge | `host` | Total number of pages printed |
| `brother_printer_page_count_black` | gauge | `host` | Number of black pages printed |
| `brother_printer_page_count_color` | gauge | `host` | Number of color pages printed |
| `brother_printer_page_count_duplex` | gauge | `host` | Number of duplex pages printed |
| `brother_printer_page_count_drum_black` | gauge | `host` | Number of pages printed with black drum |
| `brother_printer_page_count_drum_cyan` | gauge | `host` | Number of pages printed with cyan drum |
| `brother_printer_page_count_drum_magenta` | gauge | `host` | Number of pages printed with magenta drum |
| `brother_printer_page_count_drum_yellow` | gauge | `host` | Number of pages printed with yellow drum |
| `brother_printer_belt_unit_remaining_pages` | gauge | `host` | Belt unit remaining pages |
| `brother_printer_fuser_unit_remaining_pages` | gauge | `host` | Fuser unit remaining pages |
| `brother_printer_laser_unit_remaining_pages` | gauge | `host` | Laser unit remaining pages |
| `brother_printer_paper_feeding_kit_remaining_pages` | gauge | `host` | Paper feeding kit remaining pages |
| `brother_printer_belt_unit_remaining_percent` | gauge | `host` | Belt unit remaining percentage |
| `brother_printer_fuser_unit_remaining_percent` | gauge | `host` | Fuser unit remaining percentage |
| `brother_printer_laser_unit_remaining_percent` | gauge | `host` | Laser unit remaining percentage |
| `brother_printer_paper_feeding_kit_remaining_percent` | gauge | `host` | Paper feeding kit remaining percentage |
| `brother_printer_maintenance_count_total` | counter | `host`, `operation` | Total number of maintenance operations |

### Endpoints
- `GET /`: HTML dashboard with service status and metrics information
- `GET /metrics`: Prometheus metrics endpoint
- `GET /health`: Health check endpoint

## Quick Start

### Docker Compose

```yaml
version: '3.8'
services:
  brother-exporter:
    image: ghcr.io/d0ugal/brother-exporter:v1.12.136
    ports:
      - "8080:8080"
    environment:
      - BROTHER_EXPORTER_PRINTER_HOST=192.168.1.100
      - BROTHER_EXPORTER_PRINTER_TYPE=laser
      - BROTHER_EXPORTER_PRINTER_COMMUNITY=public
    restart: unless-stopped
```

1. Update the printer IP address in the environment variables
2. Run: `docker-compose up -d`
3. Access metrics: `curl http://localhost:8080/metrics`

## Configuration

Create a `config.yaml` file to configure the printer connection:

```yaml
server:
  host: "0.0.0.0"
  port: 8080

logging:
  level: "info"
  format: "json"

metrics:
  collection:
    default_interval: "30s"

printer:
  host: "192.168.1.100"  # Your Brother printer IP
  community: "public"    # SNMP community string
  type: "laser"          # "laser" or "ink"
```

## Deployment

### Docker Compose (Environment Variables)

```yaml
version: '3.8'
services:
  brother-exporter:
    image: ghcr.io/d0ugal/brother-exporter:v1.12.136
    ports:
      - "8080:8080"
    environment:
      - BROTHER_EXPORTER_PRINTER_HOST=192.168.1.100
      - BROTHER_EXPORTER_PRINTER_TYPE=laser
      - BROTHER_EXPORTER_PRINTER_COMMUNITY=public
    restart: unless-stopped
```

### Kubernetes

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: brother-exporter
spec:
  replicas: 1
  selector:
    matchLabels:
      app: brother-exporter
  template:
    metadata:
      labels:
        app: brother-exporter
    spec:
      containers:
      - name: brother-exporter
        image: ghcr.io/d0ugal/brother-exporter:v1.12.136
        ports:
        - containerPort: 8080
        env:
        - name: BROTHER_EXPORTER_PRINTER_HOST
          value: "192.168.1.100"
        - name: BROTHER_EXPORTER_PRINTER_TYPE
          value: "laser"
        - name: BROTHER_EXPORTER_PRINTER_COMMUNITY
          value: "public"
```

## Prometheus Integration

Add to your `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: 'brother-exporter'
    static_configs:
      - targets: ['brother-exporter:8080']
```

## SNMP Requirements

The Brother printer must have SNMP enabled with the following settings:

- **SNMP Version**: v2c (recommended) or v1
- **Community String**: Usually "public" (default)
- **Port**: 161 (default SNMP port)

### Enabling SNMP on Brother Printers

1. Access the printer's web interface
2. Navigate to Network Settings → SNMP
3. Enable SNMP
4. Set the community string (default: "public")
5. Save settings

## Grafana Dashboard

![Brother Exporter dashboard](dashboards/brother-exporter.png)

An example dashboard is in [`dashboards/brother-exporter.json`](dashboards/brother-exporter.json). In Grafana, go to **Dashboards > New > Import**, upload the file and choose your Prometheus-compatible data source. The `job` variable is filled in from your scrape configuration.

## Development

### Building

```bash
make build
```

### Testing

```bash
make test
```

### Linting

```bash
make lint
```

### Formatting

```bash
make fmt
```

## Troubleshooting

### Connection Issues

1. **Check SNMP is enabled** on the printer
2. **Verify community string** matches configuration
3. **Test SNMP connectivity**:
   ```bash
   snmpwalk -v2c -c public 192.168.1.100 1.3.6.1.2.1.1.1.0
   ```

### No Metrics

1. **Check printer type** configuration (laser vs ink)
2. **Verify OID support** - some older printers may not support all OIDs
3. **Check logs** for SNMP errors

## License

This project is licensed under the MIT License.