package collectors

import (
	"context"
	"maps"
	"net"
	"testing"

	"github.com/d0ugal/brother-exporter/internal/config"
	"github.com/d0ugal/brother-exporter/internal/metrics"
	"github.com/d0ugal/promexporter/app"
	promexporter_config "github.com/d0ugal/promexporter/config"
	promexporter_metrics "github.com/d0ugal/promexporter/metrics"
	"github.com/gosnmp/gosnmp"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

// fakePrinter answers SNMP gets with the integers in values.
func fakePrinter(t *testing.T, values map[string]int) *gosnmp.GoSNMP {
	t.Helper()

	values = maps.Clone(values) // the test changes its map between collections

	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	go func() {
		buf := make([]byte, 4096)
		decoder := &gosnmp.GoSNMP{Version: gosnmp.Version2c}

		for {
			n, addr, err := conn.ReadFromUDP(buf)
			if err != nil {
				return
			}

			req, err := decoder.SnmpDecodePacket(buf[:n])
			if err != nil {
				continue
			}

			req.PDUType = gosnmp.GetResponse

			for i, v := range req.Variables {
				if value, ok := values[v.Name[1:]]; ok {
					req.Variables[i] = gosnmp.SnmpPDU{Name: v.Name, Type: gosnmp.Integer, Value: value}
				} else {
					req.Variables[i] = gosnmp.SnmpPDU{Name: v.Name, Type: gosnmp.NoSuchInstance}
				}
			}

			out, err := req.MarshalMsg()
			if err == nil {
				_, _ = conn.WriteToUDP(out, addr)
			}
		}
	}()

	client := &gosnmp.GoSNMP{
		Target: "127.0.0.1", Port: uint16(conn.LocalAddr().(*net.UDPAddr).Port), //nolint:gosec // a port always fits
		Community: "public", Version: gosnmp.Version2c, Timeout: gosnmp.Default.Timeout, MaxOids: 60,
	}
	if err := client.Connect(); err != nil {
		t.Fatal(err)
	}

	return client
}

func statusTestCollector() *BrotherCollector {
	cfg := &config.Config{Printer: config.PrinterConfig{Host: "printer"}}
	base := promexporter_metrics.NewRegistry("brother-status-test")
	testApp := app.New("brother-status-test").
		WithConfig(&promexporter_config.BaseConfig{}).
		WithMetrics(base).
		Build()

	return NewBrotherCollector(cfg, metrics.NewBrotherRegistry(base), testApp)
}

// The values below were read from a Brother colour laser.
func TestStatusFromPrinterMIB(t *testing.T) {
	values := map[string]int{
		"1.3.6.1.2.1.25.3.2.1.5.1":    2,  // hrDeviceStatus: running
		"1.3.6.1.2.1.25.3.5.1.1.1":    3,  // hrPrinterStatus: idle
		"1.3.6.1.2.1.43.8.2.1.10.1.1": -3, // prtInputCurrentLevel: has paper
	}
	bc := statusTestCollector()

	collect := func() {
		bc.client = fakePrinter(t, values)

		if err := bc.collectPrinterStatus(context.Background()); err != nil {
			t.Fatal(err)
		}

		if err := bc.collectPaperTrayStatus(context.Background()); err != nil {
			t.Fatal(err)
		}
	}

	collect()

	if got := testutil.ToFloat64(bc.metrics.PrinterStatus.WithLabelValues("printer", "ready")); got != 1 {
		t.Errorf("ready = %v, want 1", got)
	}

	if got := testutil.ToFloat64(bc.metrics.PaperTrayStatus.WithLabelValues("printer", "main", "ok")); got != 1 {
		t.Errorf("tray ok = %v, want 1", got)
	}

	// Now printing, with the tray empty.
	values["1.3.6.1.2.1.25.3.5.1.1.1"] = 4
	values["1.3.6.1.2.1.43.8.2.1.10.1.1"] = 0

	collect()

	if n := testutil.CollectAndCount(bc.metrics.PrinterStatus); n != 1 {
		t.Errorf("printer status series = %d, want only the current one", n)
	}

	if n := testutil.CollectAndCount(bc.metrics.PaperTrayStatus); n != 1 {
		t.Errorf("tray status series = %d, want only the current one", n)
	}
}

func TestCalculateStatusFromLevel(t *testing.T) {
	for level, want := range map[float64]string{0: "empty", 5: "low", 50: "ok"} {
		if got, _ := calculateStatusFromLevel(level); got != want {
			t.Errorf("level %v = %q, want %q", level, got, want)
		}
	}
}

// A consumable that goes from ok to empty must not keep its "ok" series.
func TestColorStatusDropsPreviousStatus(t *testing.T) {
	values := map[string]int{OIDTonerLevelBase + ".1": 80}
	bc := statusTestCollector()

	collect := func() {
		bc.client = fakePrinter(t, values)
		bc.collectColorLevelsWithStatus(context.Background(), OIDTonerLevelBase, LaserColors[:1],
			bc.metrics.TonerLevel, bc.metrics.TonerStatus, "toner level")
	}

	collect()

	values[OIDTonerLevelBase+".1"] = 0

	collect()

	if n := testutil.CollectAndCount(bc.metrics.TonerStatus); n != 1 {
		t.Errorf("toner status series = %d, want 1", n)
	}
}
