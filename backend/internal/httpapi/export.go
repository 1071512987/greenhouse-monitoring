package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"greenhouse-monitoring/internal/catalog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

func cellText(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s))
	return "<c t=\"inlineStr\"><is><t>" + b.String() + "</t></is></c>"
}
func (s *server) exportSensor(w http.ResponseWriter, r *http.Request) {
	d, ok := catalog.DeviceByID(r.PathValue("id"))
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "设备不存在"})
		return
	}
	start, end := r.URL.Query().Get("start"), r.URL.Query().Get("end")
	for _, v := range []string{start, end} {
		if v != "" {
			if _, err := time.Parse("2006-01-02 15:04:05", v); err != nil {
				writeJSON(w, 400, map[string]string{"error": "时间格式无效"})
				return
			}
		}
	}
	if start != "" && end != "" && start > end {
		writeJSON(w, 400, map[string]string{"error": "开始时间不能晚于结束时间"})
		return
	}
	rows, err := s.store.ExportMeasurements(r.Context(), d.ID, start, end)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	if len(rows) == 0 {
		writeJSON(w, 404, map[string]string{"error": "所选范围暂无数据"})
		return
	}
	names := map[string]string{}
	for _, m := range rows {
		names[m.Metric] = m.Label + "（" + m.Unit + "）"
	}
	keys := []string{}
	for k := range names {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sheet strings.Builder
	sheet.WriteString(`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	textRow := func(values ...string) {
		sheet.WriteString("<row>")
		for _, v := range values {
			sheet.WriteString(cellText(v))
		}
		sheet.WriteString("</row>")
	}
	textRow("设备", d.Name, "厂商", d.Manufacturer, "区域", d.Zone)
	textRow("设备编号", d.ID, "时区", "北京时间 UTC+08:00")
	textRow("导出范围", start, end, "说明", "空白表示缺测；未进行插值")
	headers := []string{"采集时间"}
	for _, k := range keys {
		headers = append(headers, names[k])
	}
	textRow(headers...)
	for i := 0; i < len(rows); {
		ts := rows[i].RecordedAt
		values := map[string]float64{}
		for i < len(rows) && rows[i].RecordedAt == ts {
			values[rows[i].Metric] = rows[i].Value
			i++
		}
		sheet.WriteString("<row>" + cellText(ts))
		for _, k := range keys {
			if v, ok := values[k]; ok {
				sheet.WriteString("<c><v>" + strconv.FormatFloat(v, 'f', -1, 64) + "</v></c>")
			} else {
				sheet.WriteString("<c/>")
			}
		}
		sheet.WriteString("</row>")
	}
	sheet.WriteString("</sheetData></worksheet>")
	files := map[string]string{
		"[Content_Types].xml":        `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`,
		"_rels/.rels":                `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":            `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="传感器数据" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml":   sheet.String(),
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, body := range files {
		f, e := z.Create(name)
		if e != nil {
			http.Error(w, "export failed", 500)
			return
		}
		if _, e = f.Write([]byte(body)); e != nil {
			http.Error(w, "export failed", 500)
			return
		}
	}
	if z.Close() != nil {
		http.Error(w, "export failed", 500)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s-%s.xlsx\"", d.ID, time.Now().Format("20060102-150405")))
	w.Header().Set("Cache-Control", "no-store")
	w.Write(buf.Bytes())
}
