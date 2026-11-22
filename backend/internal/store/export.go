package store

import (
	"context"
	"fmt"
	"greenhouse-monitoring/internal/domain"
)

func (s *Store) ExportMeasurements(ctx context.Context, id, start, end string) ([]domain.Measurement, error) {
	out := []domain.Measurement{}
	if s.db == nil {
		return out, nil
	}
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf("SELECT metric,label,value,unit,recorded_at FROM %s WHERE device_id=? AND (?='' OR recorded_at>=?) AND (?='' OR recorded_at<=?) ORDER BY recorded_at,metric LIMIT 500001", s.tableForDevice(id)), id, start, start, end, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var m domain.Measurement
		if err = rows.Scan(&m.Metric, &m.Label, &m.Value, &m.Unit, &m.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if len(out) > 500000 {
		return nil, fmt.Errorf("数据超过 50 万条测量值，请缩短时间范围")
	}
	return out, rows.Err()
}
