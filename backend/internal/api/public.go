package api

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"surveyhub/internal/model"
	"surveyhub/internal/store"
	"time"
	"unicode/utf8"
)

func (s *Server) publicSurvey(w http.ResponseWriter, r *http.Request) error {
	v, e := findSurvey(s.Store, r.PathValue("token"))
	if e != nil {
		return e
	}
	v, e = s.enrich(v)
	if e != nil {
		return e
	}
	if v.Status == "draft" || v.Status == "archived" || !v.Public {
		return fail(404, "Survei ini belum tersedia untuk publik.")
	}
	var version model.Version
	if e = s.Store.Get("versions", v.VersionID, &version); e != nil {
		return e
	}
	var ws model.Workspace
	if e = s.Store.Get("workspaces", v.WorkspaceID, &ws); e != nil {
		return fail(404, "Workspace tidak tersedia.")
	}
	jsonOut(w, 200, map[string]any{"definition": version.Definition, "version_id": version.ID, "availability": v.Availability, "timezone": ws.Timezone, "start_at": v.StartAt, "end_at": v.EndAt})
	return nil
}
func empty(v any) bool {
	if v == nil {
		return true
	}
	switch a := v.(type) {
	case string:
		return trim(a) == ""
	case []any:
		return len(a) == 0
	}
	return false
}
func validateAnswers(st *store.Store, survey model.Survey, version model.Version, answers map[string]any) (map[string]string, []model.Upload) {
	fields := map[string]string{}
	files := []model.Upload{}
	known := map[string]bool{}
	for _, q := range version.Definition.Questions {
		known[q.ID] = true
		v := answers[q.ID]
		c := q.Config
		if empty(v) {
			if q.Required {
				fields[q.ID] = "Pertanyaan ini wajib diisi."
			}
			continue
		}
		bad := ""
		switch q.Type {
		case "short", "paragraph":
			a, ok := v.(string)
			if !ok {
				bad = "Jawaban harus berupa teks."
			} else if utf8.RuneCountInString(a) < c.Min || (c.Max > 0 && utf8.RuneCountInString(a) > c.Max) || len(a) > 400000 {
				bad = "Panjang jawaban di luar batas yang diizinkan."
			}
		case "multiple", "dropdown":
			a, ok := v.(string)
			if !ok || !contains(c.Options, a) {
				bad = "Pilih salah satu opsi yang tersedia."
			}
		case "checkbox":
			a, ok := v.([]any)
			if !ok {
				bad = "Jawaban harus berupa daftar pilihan."
			} else {
				seen := map[string]bool{}
				for _, item := range a {
					value, ok := item.(string)
					if !ok || !contains(c.Options, value) || seen[value] {
						bad = "Pilihan tidak valid atau berulang."
					}
					seen[value] = true
				}
				if len(a) < c.Min || (c.Max > 0 && len(a) > c.Max) {
					bad = "Jumlah pilihan di luar batas yang diizinkan."
				}
			}
		case "rating", "scale":
			a, ok := v.(float64)
			if !ok || math.Trunc(a) != a || a < float64(c.Min) || a > float64(c.Max) {
				bad = "Pilih nilai dalam rentang skala."
			}
		case "date":
			a, ok := v.(string)
			if !ok || !parseDate(a) || (c.MinDate != "" && a < c.MinDate) || (c.MaxDate != "" && a > c.MaxDate) {
				bad = "Tanggal tidak valid atau di luar rentang."
			}
		case "file":
			id, ok := v.(string)
			var f model.Upload
			if !ok || st.Get("uploads", id, &f) != nil || f.SurveyID != survey.ID || f.VersionID != version.ID || f.QuestionID != q.ID || f.ResponseID != "" {
				bad = "Unggah file yang valid untuk pertanyaan ini."
			} else {
				files = append(files, f)
			}
		}
		if bad != "" {
			fields[q.ID] = bad
		}
	}
	for id := range answers {
		if !known[id] {
			fields[id] = "Pertanyaan tidak dikenal pada versi ini."
		}
	}
	return fields, files
}
func (s *Server) submit(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		VersionID string         `json:"version_id"`
		Answers   map[string]any `json:"answers"`
	}
	if e := decode(w, r, &in); e != nil {
		return e
	}
	key := r.Header.Get("Idempotency-Key")
	if len(key) < 16 || len(key) > 150 {
		return fail(422, "Idempotency-Key wajib, 16–150 karakter.")
	}
	responseID := hash(r.PathValue("token") + ":" + key)
	b, _ := json.Marshal(in)
	fingerprint := hash(string(b))
	var result model.Response
	replay := false
	var thankyou string
	e := s.Store.Transaction(func(st *store.Store) error {
		v, e := findSurvey(st, r.PathValue("token"))
		if e != nil {
			return e
		}
		thankyou = v.ThankYou
		if st.Get("responses", responseID, &result) == nil {
			if result.Fingerprint != fingerprint {
				return fail(409, "Kunci pengiriman sudah digunakan untuk jawaban berbeda.")
			}
			replay = true
			return nil
		}
		responses, e := store.List[model.Response](st, "responses", v.ID)
		if e != nil {
			return e
		}
		if availability(v, len(responses)) != "accepting" {
			return fail(409, "Survei sedang tidak menerima respons baru.")
		}
		if v.VersionID != in.VersionID {
			return fail(409, "Versi survei diperbarui. Simpan jawaban Anda lalu muat ulang halaman.")
		}
		var version model.Version
		if e = st.Get("versions", v.VersionID, &version); e != nil {
			return e
		}
		fields, files := validateAnswers(st, v, version, in.Answers)
		if len(fields) > 0 {
			return invalid(fields)
		}
		result = model.Response{ID: responseID, SurveyID: v.ID, VersionID: version.ID, Snapshot: version.Definition, Answers: in.Answers, SubmittedAt: model.Now(), Fingerprint: fingerprint}
		if e = st.Put("responses", result.ID, v.ID, result.SubmittedAt, result); e != nil {
			return e
		}
		for _, f := range files {
			f.ResponseID = result.ID
			if e = st.Put("uploads", f.ID, v.ID, f.CreatedAt, f); e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		return e
	}
	status := 201
	if replay {
		status = 200
	}
	jsonOut(w, status, map[string]any{"response_id": result.ID, "submitted_at": result.SubmittedAt, "message": thankyou, "replayed": replay})
	return nil
}
func (s *Server) upload(w http.ResponseWriter, r *http.Request) error {
	v, e := findSurvey(s.Store, r.PathValue("token"))
	if e != nil {
		return e
	}
	v, e = s.enrich(v)
	if e != nil {
		return e
	}
	if v.Availability != "accepting" {
		return fail(409, "Survei tidak menerima unggahan.")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	if e = r.ParseMultipartForm(6 << 20); e != nil {
		return fail(422, "Ukuran unggahan terlalu besar atau format multipart tidak valid.")
	}
	defer r.MultipartForm.RemoveAll()
	var version model.Version
	if e = s.Store.Get("versions", v.VersionID, &version); e != nil {
		return e
	}
	qid := r.FormValue("question_id")
	var q model.Question
	for _, item := range version.Definition.Questions {
		if item.ID == qid {
			q = item
		}
	}
	if q.Type != "file" {
		return fail(422, "Pertanyaan file tidak ditemukan.")
	}
	f, h, e := r.FormFile("file")
	if e != nil {
		return fail(422, "Pilih file untuk diunggah.")
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, 5<<20+1))
	if e != nil {
		return e
	}
	if len(data) == 0 || int64(len(data)) > int64(q.Config.MaxMB)<<20 {
		return fail(422, fmt.Sprintf("File harus berisi data dan maksimal %d MB.", q.Config.MaxMB))
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(h.Filename)), ".")
	if ext == "jpeg" {
		ext = "jpg"
	}
	mime := http.DetectContentType(data)
	expected := map[string]string{"pdf": "application/pdf", "png": "image/png", "jpg": "image/jpeg", "txt": "text/plain"}
	if !contains(q.Config.Allowed, ext) || !strings.HasPrefix(mime, expected[ext]) || expected[ext] == "" {
		return fail(422, "Ekstensi dan isi file tidak sesuai tipe yang diizinkan.")
	}
	if ext == "txt" {
		if !utf8.Valid(data) || strings.ContainsRune(string(data), 0) {
			return fail(422, "File teks tidak valid.")
		}
	}
	if ext == "pdf" && (strings.Contains(strings.ToLower(string(data)), "/javascript") || strings.Contains(strings.ToLower(string(data)), "/embeddedfile") || strings.Contains(strings.ToLower(string(data)), "/launch")) {
		return fail(422, "PDF dengan skrip atau lampiran aktif tidak diizinkan.")
	}
	name := filepath.Base(h.Filename)
	if len(name) > 180 || strings.ContainsAny(name, "\r\n") {
		return fail(422, "Nama file tidak valid.")
	}
	u := model.Upload{ID: model.ID(), SurveyID: v.ID, VersionID: version.ID, QuestionID: qid, Filename: name, MIME: mime, Size: int64(len(data)), CreatedAt: model.Now()}
	dir := filepath.Join(s.DataDir, "uploads")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	path := filepath.Join(dir, u.ID)
	if e = os.WriteFile(path, data, 0600); e != nil {
		return e
	}
	if e = s.Store.Put("uploads", u.ID, v.ID, u.CreatedAt, u); e != nil {
		os.Remove(path)
		return e
	}
	jsonOut(w, 201, map[string]any{"id": u.ID, "filename": u.Filename, "size": u.Size})
	return nil
}
func (s *Server) downloadUpload(w http.ResponseWriter, r *http.Request) error {
	var f model.Upload
	if s.Store.Get("uploads", r.PathValue("upload"), &f) != nil || f.ResponseID == "" {
		return fail(404, "File tidak ditemukan.")
	}
	r.SetPathValue("survey", f.SurveyID)
	if _, _, _, e := s.survey(r, "read"); e != nil {
		return e
	}
	path := filepath.Join(s.DataDir, "uploads", f.ID)
	if _, e := os.Stat(path); e != nil {
		return fail(404, "File tidak tersedia.")
	}
	w.Header().Set("Content-Security-Policy", "sandbox")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", strings.ReplaceAll(f.Filename, "\"", "")))
	w.Header().Set("Content-Type", f.MIME)
	http.ServeFile(w, r, path)
	return nil
}
func (s *Server) PurgeDeleted() error {
	return s.Store.Transaction(func(st *store.Store) error {
		surveys, e := store.List[model.Survey](st, "surveys", "*")
		if e != nil {
			return e
		}
		for _, v := range surveys {
			if v.DeletedAt == "" {
				continue
			}
			t, _ := time.Parse(time.RFC3339Nano, v.DeletedAt)
			if time.Since(t) < 30*24*time.Hour {
				continue
			}
			files, e := store.List[model.Upload](st, "uploads", v.ID)
			if e != nil {
				return e
			}
			for _, f := range files {
				if e = os.Remove(filepath.Join(s.DataDir, "uploads", f.ID)); e != nil && !os.IsNotExist(e) {
					return e
				}
			}
			for _, table := range []string{"versions", "responses", "uploads", "exports"} {
				records, e := store.List[map[string]any](st, table, v.ID)
				if e != nil {
					return e
				}
				for _, record := range records {
					if table == "exports" {
						os.Remove(filepath.Join(s.DataDir, "exports", msg(record["id"])+"."+msg(record["format"])))
					}
					if e = st.Delete(table, msg(record["id"])); e != nil {
						return e
					}
				}
			}
			if e = st.Delete("surveys", v.ID); e != nil {
				return e
			}
		}
		return nil
	})
}
