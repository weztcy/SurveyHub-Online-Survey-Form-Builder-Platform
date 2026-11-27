package api

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"surveyhub/internal/model"
	"surveyhub/internal/store"
)

func (s *Server) createExport(w http.ResponseWriter, r *http.Request) error {
	v, u, _, e := s.survey(r, "export")
	if e != nil {
		return e
	}
	var in struct {
		Format string `json:"format"`
		From   string `json:"from"`
		To     string `json:"to"`
	}
	if e = decode(w, r, &in); e != nil {
		return e
	}
	if in.Format != "csv" && in.Format != "xlsx" {
		return fail(422, "Pilih CSV atau XLSX.")
	}
	if _, e = s.filtered(v, in.From, in.To); e != nil {
		return e
	}
	job := model.Export{ID: model.ID(), SurveyID: v.ID, UserID: u.ID, Format: in.Format, From: in.From, To: in.To, Status: "pending", CreatedAt: model.Now()}
	if e = s.Store.Put("exports", job.ID, v.ID, job.CreatedAt, job); e != nil {
		return e
	}
	go s.runExport(job)
	jsonOut(w, 202, job)
	return nil
}
func (s *Server) exportAccess(r *http.Request) (model.Export, error) {
	var job model.Export
	if s.Store.Get("exports", r.PathValue("export"), &job) != nil {
		return job, fail(404, "Ekspor tidak ditemukan.")
	}
	r.SetPathValue("survey", job.SurveyID)
	_, u, _, e := s.survey(r, "export")
	if e != nil {
		return job, e
	}
	if u.ID != job.UserID {
		return job, fail(403, "Ekspor ini milik pengguna lain.")
	}
	return job, nil
}
func (s *Server) getExport(w http.ResponseWriter, r *http.Request) error {
	job, e := s.exportAccess(r)
	if e != nil {
		return e
	}
	jsonOut(w, 200, job)
	return nil
}
func (s *Server) downloadExport(w http.ResponseWriter, r *http.Request) error {
	job, e := s.exportAccess(r)
	if e != nil {
		return e
	}
	if job.Status != "ready" {
		return fail(409, "File ekspor belum siap.")
	}
	path := filepath.Join(s.DataDir, "exports", job.ID+"."+job.Format)
	if _, e = os.Stat(path); e != nil {
		return fail(410, "File ekspor tidak tersedia. Buat ekspor baru.")
	}
	mime := "text/csv; charset=utf-8"
	if job.Format == "xlsx" {
		mime = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"surveyhub-%s.%s\"", job.ID[:8], job.Format))
	http.ServeFile(w, r, path)
	return nil
}
func (s *Server) ResumeExports() {
	jobs, e := store.List[model.Export](s.Store, "exports", "*")
	if e != nil {
		return
	}
	for _, job := range jobs {
		if job.Status == "pending" {
			go s.runExport(job)
		}
	}
}
func (s *Server) runExport(job model.Export) {
	err := s.buildExport(job)
	if err != nil {
		job.Status = "failed"
		job.Error = "Ekspor gagal. Silakan buat ekspor baru."
	} else {
		job.Status = "ready"
	}
	_ = s.Store.Put("exports", job.ID, job.SurveyID, job.CreatedAt, job)
}
func (s *Server) buildExport(job model.Export) error {
	var v model.Survey
	if e := s.Store.Get("surveys", job.SurveyID, &v); e != nil {
		return e
	}
	all, e := s.filtered(v, job.From, job.To)
	if e != nil {
		return e
	}
	questions := []model.Question{}
	keys := map[string]int{}
	for _, a := range all {
		for _, q := range a.Snapshot.Questions {
			k := questionKey(q)
			if _, ok := keys[k]; !ok {
				keys[k] = len(questions)
				questions = append(questions, q)
			}
		}
	}
	if len(all) == 0 {
		for _, q := range v.Questions {
			keys[questionKey(q)] = len(questions)
			questions = append(questions, q)
		}
	}
	header := []string{"Response ID", "Submitted At (UTC)", "Survey ID", "Survey Title", "Version ID"}
	for _, q := range questions {
		header = append(header, q.Title+" ["+questionKey(q)+"]")
	}
	rows := [][]string{header}
	for _, a := range all {
		row := make([]string, 5+len(questions))
		copy(row, []string{a.ID, a.SubmittedAt, a.SurveyID, a.Snapshot.Title, a.VersionID})
		for _, q := range a.Snapshot.Questions {
			value := a.Answers[q.ID]
			text := answerString(value)
			if q.Type == "file" && text != "" {
				text = "file:" + text
			}
			row[5+keys[questionKey(q)]] = text
		}
		rows = append(rows, row)
	}
	var data []byte
	if job.Format == "csv" {
		buf := &bytes.Buffer{}
		buf.WriteString("\xef\xbb\xbf")
		writer := csv.NewWriter(buf)
		for _, row := range rows {
			safe := make([]string, len(row))
			for i, v := range row {
				safe[i] = v
				check := strings.TrimLeft(v, " \t\r\n")
				if len(check) > 0 && strings.ContainsRune("=+-@", rune(check[0])) {
					safe[i] = "'" + v
				}
			}
			if e = writer.Write(safe); e != nil {
				return e
			}
		}
		writer.Flush()
		if e = writer.Error(); e != nil {
			return e
		}
		data = buf.Bytes()
	} else {
		data, e = xlsx(rows)
		if e != nil {
			return e
		}
	}
	dir := filepath.Join(s.DataDir, "exports")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	return os.WriteFile(filepath.Join(dir, job.ID+"."+job.Format), data, 0600)
}
func escaped(v string) string { var b bytes.Buffer; xml.EscapeText(&b, []byte(v)); return b.String() }
func column(i int) string {
	v := ""
	for i++; i > 0; i = (i - 1) / 26 {
		v = string(rune('A'+(i-1)%26)) + v
	}
	return v
}
func xlsx(rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	files := map[string]string{
		"[Content_Types].xml":        `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`,
		"_rels/.rels":                `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":            `<?xml version="1.0"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Responses" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
	}
	sheet := strings.Builder{}
	sheet.WriteString(`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><cols><col min="1" max="105" width="28" customWidth="1"/></cols><sheetData>`)
	for i, row := range rows {
		fmt.Fprintf(&sheet, `<row r="%d">`, i+1)
		for j, v := range row {
			fmt.Fprintf(&sheet, `<c r="%s%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, column(j), i+1, escaped(v))
		}
		sheet.WriteString(`</row>`)
	}
	sheet.WriteString(`</sheetData></worksheet>`)
	files["xl/worksheets/sheet1.xml"] = sheet.String()
	for name, data := range files {
		f, e := z.Create(name)
		if e != nil {
			return nil, e
		}
		if _, e = f.Write([]byte(data)); e != nil {
			return nil, e
		}
	}
	if e := z.Close(); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}
