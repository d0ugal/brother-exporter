package collectors

import (
	"context"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

// Nothing answers SNMP on the local host, as with a printer that is off. It
// must not stay "ready", nor be asked for everything else, each with a timeout.
func TestUnreachablePrinter(t *testing.T) {
	bc := statusTestCollector()
	bc.config.Printer.Host = "127.0.0.1"
	bc.metrics.PrinterStatus.WithLabelValues("127.0.0.1", "ready").Set(1)

	bc.collectMetrics(context.Background())

	if got := testutil.ToFloat64(bc.metrics.PrinterConnectionStatus.WithLabelValues("127.0.0.1")); got != 0 {
		t.Errorf("connection status = %v, want 0", got)
	}

	if got := testutil.CollectAndCount(bc.metrics.PrinterStatus); got != 0 {
		t.Errorf("status series = %d, want 0", got)
	}

	// Info, status and uptime decide that it is unreachable.
	if got := testutil.CollectAndCount(bc.metrics.PrinterConnectionErrors); got != 3 {
		t.Errorf("failed operations = %d, want 3", got)
	}
}

// A number where text is expected must not crash the exporter.
func TestPrinterInfoOfUnexpectedType(t *testing.T) {
	bc := statusTestCollector()
	bc.client = fakePrinter(t, map[string]int{OIDBrotherModel: 7})

	if err := bc.collectPrinterInfo(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// The firmware version is a label, and changes with an update.
func TestPrinterInfoReplacesPrevious(t *testing.T) {
	bc := statusTestCollector()
	bc.metrics.PrinterInfo.WithLabelValues("printer", "model", "serial", "1.0", "laser", "mac").Set(1)
	bc.client = fakePrinter(t, nil)

	if err := bc.collectPrinterInfo(context.Background()); err != nil {
		t.Fatal(err)
	}

	if got := testutil.CollectAndCount(bc.metrics.PrinterInfo); got != 1 {
		t.Errorf("info series = %d, want 1", got)
	}
}
