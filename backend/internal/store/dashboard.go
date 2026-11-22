package store

import (
	"fmt"
	"greenhouse-monitoring/internal/catalog"
	"greenhouse-monitoring/internal/domain"
	"time"
)

type LiveDevice struct {
	ID        string               `json:"id"`
	Name      string               `json:"name"`
	Vendor    string               `json:"vendor"`
	Zone      string               `json:"zone"`
	Status    string               `json:"status"`
	UpdatedAt string               `json:"updatedAt"`
	Metrics   []domain.Measurement `json:"metrics"`
}
type LiveDashboard struct {
	Devices   []LiveDevice              `json:"devices"`
	Selected  string                    `json:"selected"`
	History   []domain.MeasurementPoint `json:"history"`
	CheckedAt time.Time                 `json:"checkedAt"`
}

var chinaTime = time.FixedZone("CST", 8*3600)

func liveRecent(raw string, now time.Time) bool {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", raw, chinaTime)
	return err == nil && !t.After(now) && now.Sub(t) <= 10*time.Minute
}

// LiveDashboard reads only persisted measurements; missing data is never synthesized.
func (s *Store) LiveDashboard(id string) (LiveDashboard, error) {
	if id == "" {
		id = "indoor-air"
	}
	d, ok := catalog.DeviceByID(id)
	if !ok {
		return LiveDashboard{}, fmt.Errorf("unknown device")
	}
	now := time.Now()
	out := LiveDashboard{Devices: []LiveDevice{}, Selected: id, History: []domain.MeasurementPoint{}, CheckedAt: now}
	if s.db == nil {
		for _, dev := range catalog.Devices {
			out.Devices = append(out.Devices, LiveDevice{ID: dev.ID, Name: dev.Name, Vendor: dev.Manufacturer, Zone: dev.Zone, Status: "missing", Metrics: []domain.Measurement{}})
		}
		return out, nil
	}
	for _, dev := range catalog.Devices {
		item := LiveDevice{ID: dev.ID, Name: dev.Name, Vendor: dev.Manufacturer, Zone: dev.Zone, Status: "missing", Metrics: []domain.Measurement{}}
		// Select newest sample per metric, not just metrics present in the last packet.
		table := tableForVendor(dev.Vendor)
		rows, err := s.db.Query(fmt.Sprintf(`SELECT m.metric,m.label,m.value,m.unit,m.recorded_at FROM %s m
   JOIN (SELECT metric,MAX(recorded_at) ts FROM %s WHERE device_id=? GROUP BY metric) latest
   ON m.metric=latest.metric AND m.recorded_at=latest.ts WHERE m.device_id=? ORDER BY m.metric`, table, table), dev.ID, dev.ID)
		if err != nil {
			return out, err
		}
		for rows.Next() {
			var m domain.Measurement
			if err = rows.Scan(&m.Metric, &m.Label, &m.Value, &m.Unit, &m.RecordedAt); err != nil {
				rows.Close()
				return out, err
			}
			item.Metrics = append(item.Metrics, m)
			if m.RecordedAt > item.UpdatedAt {
				item.UpdatedAt = m.RecordedAt
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return out, err
		}
		if item.UpdatedAt != "" {
			item.Status = "stale"
			if liveRecent(item.UpdatedAt, now) {
				item.Status = "online"
			}
		}
		out.Devices = append(out.Devices, item)
	}
	table := tableForVendor(d.Vendor)
	// Five-minute means across the full last 24 hours; leave empty buckets empty.
	rows, err := s.db.Query(fmt.Sprintf(`SELECT metric,MAX(label),AVG(value),MAX(unit),
 strftime('%%Y-%%m-%%d %%H:%%M:%%S',(CAST(strftime('%%s',recorded_at) AS INTEGER)/300)*300,'unixepoch')
 FROM %s WHERE device_id=? AND recorded_at>=? AND recorded_at<=?
 GROUP BY metric,(CAST(strftime('%%s',recorded_at) AS INTEGER)/300) ORDER BY 5,1`, table),
		id, now.Add(-24*time.Hour).In(chinaTime).Format("2006-01-02 15:04:05"), now.In(chinaTime).Format("2006-01-02 15:04:05"))
	if err != nil {
		return out, err
	}
	defer rows.Close()
	buckets := map[string][]domain.Measurement{}
	for rows.Next() {
		var m domain.Measurement
		if err = rows.Scan(&m.Metric, &m.Label, &m.Value, &m.Unit, &m.RecordedAt); err != nil {
			return out, err
		}
		buckets[m.RecordedAt] = append(buckets[m.RecordedAt], m)
	}
	for t := now.Add(-24 * time.Hour).Truncate(5 * time.Minute); !t.After(now); t = t.Add(5 * time.Minute) {
		ts := t.In(chinaTime).Format("2006-01-02 15:04:05")
		ms := buckets[ts]
		if ms == nil {
			ms = []domain.Measurement{}
		}
		out.History = append(out.History, domain.MeasurementPoint{Timestamp: t.Format(time.RFC3339), Metrics: ms})
	}
	return out, rows.Err()
}
