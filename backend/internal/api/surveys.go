package api

import (
	"net/http"
	"strings"
	"surveyhub/internal/model"
	"surveyhub/internal/store"
	"time"
)

func availability(v model.Survey, count int) string {
	if v.Status != "published" {
		return v.Status
	}
	if !v.Public {
		return "private"
	}
	now := time.Now().UTC()
	if v.StartAt != "" {
		t, _ := time.Parse(time.RFC3339, v.StartAt)
		if now.Before(t) {
			return "scheduled"
		}
	}
	if v.EndAt != "" {
		t, _ := time.Parse(time.RFC3339, v.EndAt)
		if !now.Before(t) {
			return "expired"
		}
	}
	if v.ResponseLimit > 0 && count >= v.ResponseLimit {
		return "limit_reached"
	}
	return "accepting"
}
func (s *Server) enrich(v model.Survey) (model.Survey, error) {
	responses, e := store.List[model.Response](s.Store, "responses", v.ID)
	if e != nil {
		return v, e
	}
	v.ResponseCount = len(responses)
	v.Availability = availability(v, len(responses))
	if v.VersionID != "" {
		var version model.Version
		if s.Store.Get("versions", v.VersionID, &version) == nil {
			v.PublishedTitle = version.Definition.Title
		}
	}
	return v, nil
}
func (s *Server) createSurvey(w http.ResponseWriter, r *http.Request) error {
	u, m, e := s.member(r, r.PathValue("workspace"))
	if e != nil {
		return e
	}
	if e = authorize(m, "", "edit"); e != nil {
		return e
	}
	var in struct {
		Title       string           `json:"title"`
		Description string           `json:"description"`
		Category    string           `json:"category"`
		Questions   []model.Question `json:"questions"`
	}
	if e = decode(w, r, &in); e != nil {
		return e
	}
	if !required(in.Title) || len(in.Title) > 200 {
		return fail(422, "Judul wajib diisi, maksimal 200 karakter.")
	}
	if in.Questions == nil {
		in.Questions = []model.Question{}
	}
	v := model.Survey{ID: model.ID(), WorkspaceID: m.WorkspaceID, Title: in.Title, Description: in.Description, Category: in.Category, Status: "draft", Token: model.ID(), Questions: in.Questions, Public: true, ThankYou: "Terima kasih! Jawaban Anda telah tersimpan.", Color: "green", CreatedAt: model.Now(), UpdatedAt: model.Now(), Revision: 1}
	e = s.Store.Transaction(func(st *store.Store) error {
		if e := st.Put("surveys", v.ID, v.WorkspaceID, v.CreatedAt, v); e != nil {
			return e
		}
		if len(m.SurveyIDs) > 0 {
			m.SurveyIDs = append(m.SurveyIDs, v.ID)
			if e := st.Put("members", m.ID, m.WorkspaceID, model.Now(), m); e != nil {
				return e
			}
		}
		return logActivity(st, m.WorkspaceID, u.Name, "Survei dibuat", v.Title)
	})
	if e != nil {
		return e
	}
	jsonOut(w, 201, v)
	return nil
}
func (s *Server) getSurvey(w http.ResponseWriter, r *http.Request) error {
	v, _, _, e := s.survey(r, "view")
	if e != nil {
		return e
	}
	v, e = s.enrich(v)
	if e != nil {
		return e
	}
	jsonOut(w, 200, v)
	return nil
}
func validateDefinition(d model.Definition, publish bool) map[string]string {
	fields := map[string]string{}
	if !required(d.Title) || len(d.Title) > 200 {
		fields["title"] = "Judul wajib diisi, maksimal 200 karakter."
	}
	if len(d.Questions) > 100 {
		fields["questions"] = "Maksimal 100 pertanyaan."
	}
	if publish && len(d.Questions) == 0 {
		fields["questions"] = "Tambahkan minimal satu pertanyaan."
	}
	ids := map[string]bool{}
	for _, q := range d.Questions {
		key := q.ID
		c := q.Config
		if key == "" || ids[key] {
			fields["questions"] = "ID pertanyaan harus unik dan tidak kosong."
		}
		ids[key] = true
		if !required(q.Title) || len(q.Title) > 1000 {
			fields[key] = "Teks pertanyaan wajib diisi, maksimal 1.000 karakter."
		}
		switch q.Type {
		case "short", "paragraph":
			if c.Min < 0 || c.Max < 0 || (c.Max > 0 && c.Min > c.Max) || c.Min > 100000 || c.Max > 100000 {
				fields[key] = "Batas karakter tidak valid (maksimal 100.000)."
			}
		case "multiple", "checkbox", "dropdown":
			if len(c.Options) < 2 || len(c.Options) > 100 {
				fields[key] = "Gunakan 2–100 opsi."
			}
			seen := map[string]bool{}
			for _, o := range c.Options {
				if !required(o) || len(o) > 300 || seen[o] {
					fields[key] = "Opsi wajib unik, tidak kosong, maksimal 300 karakter."
				}
				seen[o] = true
			}
			if q.Type == "checkbox" && (c.Min < 0 || c.Max < 0 || (c.Max > 0 && c.Min > c.Max) || c.Min > len(c.Options) || c.Max > len(c.Options)) {
				fields[key] = "Batas jumlah pilihan tidak valid."
			}
		case "rating", "scale":
			if c.Min < 0 || c.Max <= c.Min || c.Max > 10 || (q.Type == "rating" && c.Min != 1) {
				fields[key] = "Skala harus memiliki batas valid antara 0–10; rating dimulai dari 1."
			}
		case "date":
			if (c.MinDate != "" && !parseDate(c.MinDate)) || (c.MaxDate != "" && !parseDate(c.MaxDate)) || (c.MinDate != "" && c.MaxDate != "" && c.MinDate > c.MaxDate) {
				fields[key] = "Rentang tanggal tidak valid."
			}
		case "file":
			if c.MaxMB < 1 || c.MaxMB > 5 || len(c.Allowed) == 0 {
				fields[key] = "Batas file 1–5 MB dan minimal satu tipe wajib dipilih."
			}
			for _, ext := range c.Allowed {
				if ext != "pdf" && ext != "png" && ext != "jpg" && ext != "txt" {
					fields[key] = "Tipe file yang didukung: pdf, png, jpg, txt."
				}
			}
		default:
			fields[key] = "Tipe pertanyaan tidak dikenal."
		}
	}
	return fields
}
func (s *Server) builder(w http.ResponseWriter, r *http.Request) error {
	v, _, _, e := s.survey(r, "edit")
	if e != nil {
		return e
	}
	var in struct {
		Title       string           `json:"title"`
		Description string           `json:"description"`
		Questions   []model.Question `json:"questions"`
		Revision    int              `json:"revision"`
	}
	if e = decode(w, r, &in); e != nil {
		return e
	}
	d := model.Definition{Title: in.Title, Description: in.Description, Questions: in.Questions}
	if fields := validateDefinition(d, false); len(fields) > 0 {
		return invalid(fields)
	}
	e = s.Store.Transaction(func(st *store.Store) error {
		if e := st.Get("surveys", v.ID, &v); e != nil {
			return e
		}
		if v.Status == "closed" || v.Status == "archived" {
			return fail(409, "Buka kembali atau pulihkan survei sebelum mengedit.")
		}
		if v.Revision != in.Revision {
			return fail(409, "Survei berubah di sesi lain. Muat ulang sebelum menyimpan.")
		}
		v.Title = d.Title
		v.Description = d.Description
		v.Questions = d.Questions
		v.Revision++
		v.UpdatedAt = model.Now()
		return st.Put("surveys", v.ID, v.WorkspaceID, v.CreatedAt, v)
	})
	if e != nil {
		return e
	}
	v, e = s.enrich(v)
	if e != nil {
		return e
	}
	jsonOut(w, 200, v)
	return nil
}
func (s *Server) updateSurvey(w http.ResponseWriter, r *http.Request) error {
	v, u, _, e := s.survey(r, "publish")
	if e != nil {
		return e
	}
	var in struct {
		StartAt       string `json:"start_at"`
		EndAt         string `json:"end_at"`
		ResponseLimit int    `json:"response_limit"`
		ThankYou      string `json:"thank_you"`
		Public        bool   `json:"public"`
		Revision      int    `json:"revision"`
	}
	if e = decode(w, r, &in); e != nil {
		return e
	}
	if (in.StartAt != "" && !timeValid(in.StartAt)) || (in.EndAt != "" && !timeValid(in.EndAt)) || in.ResponseLimit < 0 || len(in.ThankYou) > 2000 {
		return fail(422, "Periode, batas respons, atau pesan konfirmasi tidak valid.")
	}
	if in.StartAt != "" && in.EndAt != "" {
		a, _ := time.Parse(time.RFC3339, in.StartAt)
		b, _ := time.Parse(time.RFC3339, in.EndAt)
		if !b.After(a) {
			return fail(422, "Waktu selesai harus setelah waktu mulai.")
		}
	}
	e = s.Store.Transaction(func(st *store.Store) error {
		if e := st.Get("surveys", v.ID, &v); e != nil {
			return e
		}
		if v.Revision != in.Revision {
			return fail(409, "Pengaturan berubah di sesi lain. Muat ulang halaman.")
		}
		v.StartAt = in.StartAt
		v.EndAt = in.EndAt
		v.ResponseLimit = in.ResponseLimit
		v.ThankYou = in.ThankYou
		v.Public = in.Public
		v.UpdatedAt = model.Now()
		v.Revision++
		if e := st.Put("surveys", v.ID, v.WorkspaceID, v.CreatedAt, v); e != nil {
			return e
		}
		return logActivity(st, v.WorkspaceID, u.Name, "Pengaturan survei diperbarui", v.Title)
	})
	if e != nil {
		return e
	}
	v, e = s.enrich(v)
	if e != nil {
		return e
	}
	jsonOut(w, 200, v)
	return nil
}
func (s *Server) surveyAction(w http.ResponseWriter, r *http.Request, action string) error {
	permission := "publish"
	if action == "duplicate" {
		permission = "edit"
	}
	if action == "archive" || action == "restore" {
		permission = "owner"
	}
	v, u, m, e := s.survey(r, permission)
	if e != nil {
		return e
	}
	e = s.Store.Transaction(func(st *store.Store) error {
		if e := st.Get("surveys", v.ID, &v); e != nil {
			return e
		}
		switch action {
		case "duplicate":
			v.ID = model.ID()
			v.Token = model.ID()
			v.Title += " (salinan)"
			v.Status = "draft"
			v.VersionID = ""
			v.Revision = 1
			v.CreatedAt = model.Now()
			v.StartAt = ""
			v.EndAt = ""
			v.ResponseCount = 0
			v.PublishedTitle = ""
			if len(m.SurveyIDs) > 0 {
				m.SurveyIDs = append(m.SurveyIDs, v.ID)
				if e := st.Put("members", m.ID, m.WorkspaceID, model.Now(), m); e != nil {
					return e
				}
			}
		case "archive":
			v.Status = "archived"
		case "restore":
			if v.Status != "archived" {
				return fail(409, "Survei bukan arsip.")
			}
			v.Status = "draft"
		case "close":
			v.Status = "closed"
		case "publish":
			if v.Status == "archived" {
				return fail(409, "Pulihkan survei sebelum publikasi.")
			}
			d := model.Definition{Title: v.Title, Description: v.Description, Questions: v.Questions}
			if fields := validateDefinition(d, true); len(fields) > 0 {
				return invalid(fields)
			}
			responses, e := store.List[model.Response](st, "responses", v.ID)
			if e != nil {
				return e
			}
			check := v
			check.Status = "published"
			state := availability(check, len(responses))
			if state == "expired" || state == "limit_reached" {
				return fail(409, "Sesuaikan periode atau batas respons sebelum membuka kembali.")
			}
			versions, e := store.List[model.Version](st, "versions", v.ID)
			if e != nil {
				return e
			}
			version := model.Version{ID: model.ID(), SurveyID: v.ID, Number: len(versions) + 1, Definition: d, CreatedAt: model.Now()}
			if e = st.Put("versions", version.ID, v.ID, version.CreatedAt, version); e != nil {
				return e
			}
			v.VersionID = version.ID
			v.Status = "published"
		}
		if action != "duplicate" {
			v.Revision++
		}
		v.UpdatedAt = model.Now()
		if e := st.Put("surveys", v.ID, v.WorkspaceID, v.CreatedAt, v); e != nil {
			return e
		}
		return logActivity(st, v.WorkspaceID, u.Name, "Survei: "+action, v.Title)
	})
	if e != nil {
		return e
	}
	v, e = s.enrich(v)
	if e != nil {
		return e
	}
	jsonOut(w, 200, v)
	return nil
}
func (s *Server) deleteSurvey(w http.ResponseWriter, r *http.Request) error {
	v, u, _, e := s.survey(r, "owner")
	if e != nil {
		return e
	}
	e = s.Store.Transaction(func(st *store.Store) error {
		if e := st.Get("surveys", v.ID, &v); e != nil {
			return e
		}
		v.DeletedAt = model.Now()
		v.Status = "archived"
		if e := st.Put("surveys", v.ID, v.WorkspaceID, v.CreatedAt, v); e != nil {
			return e
		}
		return logActivity(st, v.WorkspaceID, u.Name, "Survei dihapus (retensi 30 hari)", v.Title)
	})
	if e != nil {
		return e
	}
	jsonOut(w, 200, map[string]bool{"ok": true})
	return nil
}
func findSurvey(st *store.Store, token string) (model.Survey, error) {
	all, e := store.List[model.Survey](st, "surveys", "*")
	if e != nil {
		return model.Survey{}, e
	}
	for _, v := range all {
		if v.Token == token && v.DeletedAt == "" {
			return v, nil
		}
	}
	return model.Survey{}, fail(404, "Survei tidak ditemukan.")
}
func contains(v []string, s string) bool {
	for _, a := range v {
		if a == s {
			return true
		}
	}
	return false
}
func trim(v string) string { return strings.TrimSpace(v) }
