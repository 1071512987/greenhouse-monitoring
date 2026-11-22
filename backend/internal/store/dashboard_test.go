package store

import (
	"greenhouse-monitoring/internal/domain"
	"path/filepath"
	"testing"
	"time"
)

func TestLiveDashboard(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.Close()
	now := time.Now().Add(-time.Minute).In(chinaTime)
	rows := []domain.Measurement{
		{DeviceID: "indoor-air", Metric: "temperature_1", Label: "温度1", Value: 0, Unit: "℃", RecordedAt: now.Format("2006-01-02 15:04:05")},
		{DeviceID: "indoor-air", Metric: "humidity_1", Label: "湿度1", Value: 55, Unit: "%", RecordedAt: now.Add(-time.Minute).Format("2006-01-02 15:04:05")},
		{DeviceID: "indoor-air", Metric: "temperature_1", Value: 999, RecordedAt: now.Add(-25 * time.Hour).Format("2006-01-02 15:04:05")},
	}
	if err = s.InsertMeasurements("xinpuhui", rows); err != nil {
		t.Fatal(err)
	}
	d, err := s.LiveDashboard("indoor-air")
	if err != nil {
		t.Fatal(err)
	}
	if d.Devices[0].Status != "online" || len(d.Devices[0].Metrics) != 2 {
		t.Fatalf("%+v", d.Devices[0])
	}
	count := 0
	gaps := 0
	for _, p := range d.History {
		if len(p.Metrics) == 0 {
			gaps++
		}
		for _, m := range p.Metrics {
			count++
			if m.Value == 999 {
				t.Fatal("included old data")
			}
		}
	}
	if count != 2 || gaps == 0 {
		t.Fatalf("count=%d gaps=%d", count, gaps)
	}
	if d.Devices[1].Status != "missing" {
		t.Fatal("missing device fabricated")
	}
	if liveRecent("invalid", time.Now()) || liveRecent(now.Add(time.Hour).Format("2006-01-02 15:04:05"), time.Now()) {
		t.Fatal("bad freshness")
	}
	if _, err = s.LiveDashboard("invalid"); err == nil {
		t.Fatal("accepted invalid device")
	}
}
