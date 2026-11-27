package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"surveyhub/internal/model"
	"surveyhub/internal/store"
	"sync"
	"time"
)

type Server struct {
	Store      *store.Store
	DataDir    string
	Origin     string
	Production bool
	limiter    sync.Mutex
	hits       map[string][]time.Time
}
type APIError struct {
	Status  int
	Message string
	Fields  map[string]string
}

func (e *APIError) Error() string           { return e.Message }
func fail(status int, message string) error { return &APIError{Status: status, Message: message} }
func invalid(fields map[string]string) error {
	return &APIError{Status: 422, Message: "Periksa kembali isian Anda.", Fields: fields}
}
func hash(v string) string { h := sha256.Sum256([]byte(v)); return hex.EncodeToString(h[:]) }
func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return fail(400, "Payload JSON tidak valid: "+e.Error())
	}
	return nil
}
func (s *Server) route(fn func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if e := fn(w, r); e != nil {
			var ae *APIError
			if errors.As(e, &ae) {
				jsonOut(w, ae.Status, map[string]any{"error": map[string]any{"message": ae.Message, "fields": ae.Fields}})
			} else {
				log.Printf("%s %s: %v", r.Method, r.URL.Path, e)
				jsonOut(w, 500, map[string]any{"error": map[string]string{"message": "Terjadi kesalahan penyimpanan. Silakan coba lagi."}})
			}
		}
	}
}
func (s *Server) current(r *http.Request) (model.User, error) {
	var u model.User
	c, e := r.Cookie("surveyhub_session")
	if e != nil {
		return u, fail(401, "Silakan masuk untuk melanjutkan.")
	}
	var session model.Session
	if s.Store.Get("sessions", hash(c.Value), &session) != nil || session.ExpiresAt < model.Now() {
		return u, fail(401, "Sesi berakhir. Silakan masuk kembali.")
	}
	if s.Store.Get("users", session.UserID, &u) != nil || u.Status != "active" {
		return u, fail(401, "Akun tidak aktif.")
	}
	return u, nil
}
func (s *Server) member(r *http.Request, wid string) (model.User, model.Member, error) {
	u, e := s.current(r)
	var m model.Member
	if e != nil {
		return u, m, e
	}
	if s.Store.Get("members", wid+":"+u.ID, &m) != nil {
		return u, m, fail(403, "Anda tidak memiliki akses ke workspace ini.")
	}
	return u, m, nil
}
func (s *Server) survey(r *http.Request, permission string) (model.Survey, model.User, model.Member, error) {
	var v model.Survey
	var u model.User
	var m model.Member
	if s.Store.Get("surveys", r.PathValue("survey"), &v) != nil || v.DeletedAt != "" {
		return v, u, m, fail(404, "Survei tidak ditemukan.")
	}
	u, m, e := s.member(r, v.WorkspaceID)
	if e != nil {
		return v, u, m, e
	}
	return v, u, m, authorize(m, v.ID, permission)
}
func authorize(m model.Member, sid, permission string) error {
	if m.Role == "owner" {
		return nil
	}
	if len(m.SurveyIDs) > 0 && sid != "" {
		found := false
		for _, id := range m.SurveyIDs {
			if id == sid {
				found = true
			}
		}
		if !found {
			return fail(403, "Survei ini tidak ditugaskan kepada Anda.")
		}
	}
	allowed := permission == "view" || (permission == "edit" && m.Role == "editor") || (permission == "read" && (m.Role == "analyst" || m.CanRead)) || (permission == "export" && m.CanExport) || (permission == "publish" && m.Role == "editor" && m.CanPublish)
	if !allowed {
		return fail(403, "Peran Anda tidak mengizinkan tindakan ini.")
	}
	return nil
}
func logActivity(st *store.Store, wid, actor, action, target string) error {
	a := model.Activity{ID: model.ID(), WorkspaceID: wid, Actor: actor, Action: action, Target: target, CreatedAt: model.Now()}
	return st.Put("activities", a.ID, wid, a.CreatedAt, a)
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	add := func(path string, fn func(http.ResponseWriter, *http.Request) error) {
		mux.HandleFunc(path, s.route(fn))
	}
	add("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) error {
		jsonOut(w, 200, map[string]string{"status": "ok", "service": "surveyhub-api"})
		return nil
	})
	add("POST /api/v1/auth/register", s.register)
	add("POST /api/v1/auth/login", s.login)
	add("POST /api/v1/auth/logout", s.logout)
	add("POST /api/v1/auth/forgot-password", s.forgot)
	add("POST /api/v1/auth/reset-password", s.resetPassword)
	add("GET /api/v1/me", s.me)
	add("PATCH /api/v1/me", s.updateMe)
	add("GET /api/v1/workspaces", s.workspaces)
	add("POST /api/v1/workspaces", s.createWorkspace)
	add("GET /api/v1/workspaces/{workspace}", s.getWorkspace)
	add("PATCH /api/v1/workspaces/{workspace}", s.updateWorkspace)
	add("DELETE /api/v1/workspaces/{workspace}", s.deleteWorkspace)
	add("GET /api/v1/workspaces/{workspace}/dashboard", s.dashboard)
	add("GET /api/v1/workspaces/{workspace}/surveys", s.listSurveys)
	add("POST /api/v1/workspaces/{workspace}/surveys", s.createSurvey)
	add("GET /api/v1/surveys/{survey}", s.getSurvey)
	add("PATCH /api/v1/surveys/{survey}", s.updateSurvey)
	add("DELETE /api/v1/surveys/{survey}", s.deleteSurvey)
	add("PUT /api/v1/surveys/{survey}/builder", s.builder)
	for _, a := range []string{"duplicate", "archive", "restore", "publish", "close"} {
		action := a
		add("POST /api/v1/surveys/{survey}/"+action, func(w http.ResponseWriter, r *http.Request) error { return s.surveyAction(w, r, action) })
	}
	add("GET /api/v1/public/surveys/{token}", s.publicSurvey)
	add("POST /api/v1/public/surveys/{token}/responses", s.submit)
	add("POST /api/v1/public/surveys/{token}/uploads", s.upload)
	add("GET /api/v1/uploads/{upload}", s.downloadUpload)
	add("GET /api/v1/surveys/{survey}/responses", s.responses)
	add("GET /api/v1/responses/{response}", s.responseDetail)
	add("GET /api/v1/surveys/{survey}/analytics", s.analytics)
	add("POST /api/v1/surveys/{survey}/exports", s.createExport)
	add("GET /api/v1/exports/{export}", s.getExport)
	add("GET /api/v1/exports/{export}/download", s.downloadExport)
	add("GET /api/v1/workspaces/{workspace}/members", s.members)
	add("POST /api/v1/workspaces/{workspace}/members", s.invite)
	add("PATCH /api/v1/workspaces/{workspace}/members/{member}", s.updateMember)
	add("DELETE /api/v1/workspaces/{workspace}/members/{member}", s.removeMember)
	add("DELETE /api/v1/workspaces/{workspace}/invitations/{invitation}", s.revokeInvite)
	add("POST /api/v1/invitations/accept", s.acceptInvite)
	add("GET /api/v1/admin", s.admin)
	add("PATCH /api/v1/admin/users/{user}", s.adminUser)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != "GET" && r.Method != "HEAD" {
			origin := r.Header.Get("Origin")
			if origin != "" && origin != s.Origin {
				jsonOut(w, 403, map[string]any{"error": map[string]string{"message": "Origin permintaan tidak diizinkan."}})
				return
			}
		}
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		bucket := "general"
		limit := 1500
		if strings.Contains(r.URL.Path, "/auth/") {
			bucket = "auth"
			limit = 30
		}
		if strings.Contains(r.URL.Path, "/public/") {
			bucket = "public"
			limit = 240
		}
		s.limiter.Lock()
		if s.hits == nil {
			s.hits = map[string][]time.Time{}
		}
		now := time.Now()
		key := ip + bucket
		recent := s.hits[key][:0]
		for _, t := range s.hits[key] {
			if now.Sub(t) < time.Minute {
				recent = append(recent, t)
			}
		}
		blocked := len(recent) >= limit
		if !blocked {
			recent = append(recent, now)
		}
		s.hits[key] = recent
		if len(s.hits) > 10000 {
			for k, v := range s.hits {
				if len(v) == 0 || now.Sub(v[len(v)-1]) > time.Minute {
					delete(s.hits, k)
				}
			}
		}
		s.limiter.Unlock()
		if blocked {
			w.Header().Set("Retry-After", "60")
			jsonOut(w, 429, map[string]any{"error": map[string]string{"message": "Terlalu banyak permintaan. Coba lagi dalam satu menit."}})
			return
		}
		defer func() {
			if v := recover(); v != nil {
				log.Printf("panic: %v", v)
				jsonOut(w, 500, map[string]any{"error": map[string]string{"message": "Kesalahan internal."}})
			}
		}()
		mux.ServeHTTP(w, r)
	})
}
func (s *Server) mailPath() string { return filepath.Join(s.DataDir, "mail") }
func (s *Server) cleanOrphans() {
	files, _ := store.List[model.Upload](s.Store, "uploads", "*")
	for _, f := range files {
		t, _ := time.Parse(time.RFC3339Nano, f.CreatedAt)
		if f.ResponseID == "" && time.Since(t) > 24*time.Hour {
			if os.Remove(filepath.Join(s.DataDir, "uploads", f.ID)) == nil {
				_ = s.Store.Delete("uploads", f.ID)
			}
		}
	}
}
func (s *Server) StartMaintenance() {
	s.cleanOrphans()
	go func() {
		for range time.NewTicker(time.Hour).C {
			s.cleanOrphans()
		}
	}()
}
func required(v string) bool             { return strings.TrimSpace(v) != "" }
func publicUser(u model.User) model.User { u.Password = ""; return u }
func expiration(d time.Duration) string  { return time.Now().UTC().Add(d).Format(time.RFC3339Nano) }
func parseDate(v string) bool            { _, e := time.Parse("2006-01-02", v); return e == nil }
func timeValid(v string) bool            { _, e := time.Parse(time.RFC3339, v); return e == nil }
func msg(v any) string                   { return fmt.Sprint(v) }
