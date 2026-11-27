package api

import (
	"net/http"
	"strings"
	"surveyhub/internal/model"
	"surveyhub/internal/store"
	"time"
)

func newWorkspace(st *store.Store, u model.User, name, tz string) error {
	w := model.Workspace{ID: model.ID(), Name: name, Timezone: tz, OwnerID: u.ID, CreatedAt: model.Now()}
	if e := st.Put("workspaces", w.ID, u.ID, w.CreatedAt, w); e != nil {
		return e
	}
	m := model.Member{ID: w.ID + ":" + u.ID, WorkspaceID: w.ID, UserID: u.ID, Role: "owner", CanPublish: true, CanRead: true, CanExport: true, SurveyIDs: []string{}}
	if e := st.Put("members", m.ID, w.ID, w.CreatedAt, m); e != nil {
		return e
	}
	return logActivity(st, w.ID, u.Name, "Workspace dibuat", name)
}
func (s *Server) workspaces(w http.ResponseWriter, r *http.Request) error {
	u, e := s.current(r)
	if e != nil {
		return e
	}
	members, e := store.List[model.Member](s.Store, "members", "*")
	if e != nil {
		return e
	}
	out := []map[string]any{}
	for _, m := range members {
		if m.UserID == u.ID {
			var v model.Workspace
			if s.Store.Get("workspaces", m.WorkspaceID, &v) == nil {
				out = append(out, map[string]any{"workspace": v, "membership": m})
			}
		}
	}
	jsonOut(w, 200, out)
	return nil
}
func (s *Server) createWorkspace(w http.ResponseWriter, r *http.Request) error {
	u, e := s.current(r)
	if e != nil {
		return e
	}
	var in struct {
		Name     string `json:"name"`
		Timezone string `json:"timezone"`
	}
	if e = decode(w, r, &in); e != nil {
		return e
	}
	if !required(in.Name) || len(in.Name) > 100 {
		return fail(422, "Nama workspace wajib diisi, maksimal 100 karakter.")
	}
	if _, e = time.LoadLocation(in.Timezone); e != nil {
		return fail(422, "Zona waktu tidak valid.")
	}
	if e = newWorkspace(s.Store, u, in.Name, in.Timezone); e != nil {
		return e
	}
	return s.workspaces(w, r)
}
func (s *Server) getWorkspace(w http.ResponseWriter, r *http.Request) error {
	_, m, e := s.member(r, r.PathValue("workspace"))
	if e != nil {
		return e
	}
	var v model.Workspace
	if e = s.Store.Get("workspaces", m.WorkspaceID, &v); e != nil {
		return e
	}
	jsonOut(w, 200, map[string]any{"workspace": v, "membership": m})
	return nil
}
func (s *Server) updateWorkspace(w http.ResponseWriter, r *http.Request) error {
	u, m, e := s.member(r, r.PathValue("workspace"))
	if e != nil {
		return e
	}
	if m.Role != "owner" {
		return fail(403, "Hanya owner dapat mengubah workspace.")
	}
	var in struct {
		Name     string `json:"name"`
		Timezone string `json:"timezone"`
	}
	if e = decode(w, r, &in); e != nil {
		return e
	}
	if !required(in.Name) || len(in.Name) > 100 {
		return fail(422, "Nama workspace wajib diisi, maksimal 100 karakter.")
	}
	if _, e = time.LoadLocation(in.Timezone); e != nil {
		return fail(422, "Zona waktu tidak valid.")
	}
	var v model.Workspace
	if e = s.Store.Get("workspaces", m.WorkspaceID, &v); e != nil {
		return e
	}
	v.Name = in.Name
	v.Timezone = in.Timezone
	if e = s.Store.Put("workspaces", v.ID, v.OwnerID, v.CreatedAt, v); e != nil {
		return e
	}
	if e = logActivity(s.Store, v.ID, u.Name, "Workspace diperbarui", v.Name); e != nil {
		return e
	}
	return s.getWorkspace(w, r)
}
func (s *Server) deleteWorkspace(w http.ResponseWriter, r *http.Request) error {
	u, m, e := s.member(r, r.PathValue("workspace"))
	if e != nil {
		return e
	}
	if m.Role != "owner" {
		return fail(403, "Hanya owner dapat menghapus workspace.")
	}
	e = s.Store.Transaction(func(st *store.Store) error {
		surveys, e := store.List[model.Survey](st, "surveys", m.WorkspaceID)
		if e != nil {
			return e
		}
		for _, v := range surveys {
			v.DeletedAt = model.Now()
			v.Status = "archived"
			if e = st.Put("surveys", v.ID, v.WorkspaceID, v.CreatedAt, v); e != nil {
				return e
			}
		}
		members, e := store.List[model.Member](st, "members", m.WorkspaceID)
		if e != nil {
			return e
		}
		for _, member := range members {
			if e = st.Delete("members", member.ID); e != nil {
				return e
			}
		}
		if e = logActivity(st, m.WorkspaceID, u.Name, "Workspace dihapus", "Soft delete; retensi 30 hari"); e != nil {
			return e
		}
		return st.Delete("workspaces", m.WorkspaceID)
	})
	if e != nil {
		return e
	}
	jsonOut(w, 200, map[string]bool{"ok": true})
	return nil
}
func (s *Server) scopedSurveys(r *http.Request) ([]model.Survey, model.Member, error) {
	_, m, e := s.member(r, r.PathValue("workspace"))
	if e != nil {
		return nil, m, e
	}
	all, e := store.List[model.Survey](s.Store, "surveys", m.WorkspaceID)
	if e != nil {
		return nil, m, e
	}
	out := []model.Survey{}
	for _, v := range all {
		if v.DeletedAt == "" && authorize(m, v.ID, "view") == nil {
			v, e = s.enrich(v)
			if e != nil {
				return nil, m, e
			}
			out = append(out, v)
		}
	}
	return out, m, nil
}
func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) error {
	surveys, m, e := s.scopedSurveys(r)
	if e != nil {
		return e
	}
	counts := map[string]int{"draft": 0, "published": 0, "closed": 0, "archived": 0}
	total := 0
	trend := map[string]int{}
	for _, v := range surveys {
		counts[v.Status]++
		total += v.ResponseCount
		responses, e := store.List[model.Response](s.Store, "responses", v.ID)
		if e != nil {
			return e
		}
		for _, a := range responses {
			trend[a.SubmittedAt[:10]]++
		}
	}
	activity, e := store.List[model.Activity](s.Store, "activities", m.WorkspaceID)
	if e != nil {
		return e
	}
	if m.Role != "owner" {
		filtered := []model.Activity{}
		for _, a := range activity {
			for _, v := range surveys {
				if a.Target == v.Title {
					filtered = append(filtered, a)
					break
				}
			}
		}
		activity = filtered
	}
	if len(activity) > 8 {
		activity = activity[:8]
	}
	team, e := store.List[model.Member](s.Store, "members", m.WorkspaceID)
	if e != nil {
		return e
	}
	jsonOut(w, 200, map[string]any{"surveys": surveys, "counts": counts, "total_responses": total, "trend": trend, "activity": activity, "team_count": len(team)})
	return nil
}
func (s *Server) listSurveys(w http.ResponseWriter, r *http.Request) error {
	surveys, _, e := s.scopedSurveys(r)
	if e != nil {
		return e
	}
	out := []model.Survey{}
	for _, v := range surveys {
		if q := r.URL.Query().Get("q"); q != "" && !strings.Contains(strings.ToLower(v.Title), strings.ToLower(q)) {
			continue
		}
		if status := r.URL.Query().Get("status"); status != "" && v.Status != status {
			continue
		}
		out = append(out, v)
	}
	jsonOut(w, 200, out)
	return nil
}
