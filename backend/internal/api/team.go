package api

import (
	"net/http"
	"strings"
	"surveyhub/internal/model"
	"surveyhub/internal/store"
	"time"
)

func (s *Server) members(w http.ResponseWriter, r *http.Request) error {
	_, m, e := s.member(r, r.PathValue("workspace"))
	if e != nil {
		return e
	}
	members, e := store.List[model.Member](s.Store, "members", m.WorkspaceID)
	if e != nil {
		return e
	}
	out := []map[string]any{}
	for _, member := range members {
		var u model.User
		if s.Store.Get("users", member.UserID, &u) == nil {
			out = append(out, map[string]any{"membership": member, "user": map[string]string{"id": u.ID, "name": u.Name, "email": u.Email, "status": u.Status}})
		}
	}
	invites := []model.Invitation{}
	if m.Role == "owner" {
		invites, e = store.List[model.Invitation](s.Store, "invitations", m.WorkspaceID)
		if e != nil {
			return e
		}
		for i := range invites {
			invites[i].TokenHash = ""
			if invites[i].Status == "pending" && invites[i].ExpiresAt < model.Now() {
				invites[i].Status = "expired"
			}
		}
	}
	jsonOut(w, 200, map[string]any{"members": out, "invitations": invites})
	return nil
}
func (s *Server) invite(w http.ResponseWriter, r *http.Request) error {
	u, m, e := s.member(r, r.PathValue("workspace"))
	if e != nil {
		return e
	}
	if m.Role != "owner" {
		return fail(403, "Hanya owner dapat mengundang anggota.")
	}
	var in struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if e = decode(w, r, &in); e != nil {
		return e
	}
	in.Email = strings.ToLower(trim(in.Email))
	if !validEmail(in.Email) || (in.Role != "editor" && in.Role != "analyst") {
		return fail(422, "Email dan peran undangan tidak valid.")
	}
	token := model.ID() + model.ID()
	v := model.Invitation{ID: model.ID(), WorkspaceID: m.WorkspaceID, Email: in.Email, Role: in.Role, TokenHash: hash(token), Status: "pending", ExpiresAt: expiration(7 * 24 * time.Hour), CreatedAt: model.Now()}
	e = s.Store.Transaction(func(st *store.Store) error {
		if existing, ok := findUser(st, in.Email); ok {
			var member model.Member
			if st.Get("members", m.WorkspaceID+":"+existing.ID, &member) == nil {
				return fail(409, "Pengguna sudah menjadi anggota.")
			}
		}
		invitations, e := store.List[model.Invitation](st, "invitations", m.WorkspaceID)
		if e != nil {
			return e
		}
		for _, invite := range invitations {
			if invite.Email == in.Email && invite.Status == "pending" && invite.ExpiresAt > model.Now() {
				return fail(409, "Undangan aktif untuk email ini sudah ada.")
			}
		}
		return st.Put("invitations", v.ID, v.WorkspaceID, v.CreatedAt, v)
	})
	if e != nil {
		return e
	}
	link := s.Origin + "/invite?token=" + token
	if e = s.sendMail(v.Email, "Undangan SurveyHub", u.Name+" mengundang Anda ke SurveyHub.\n"+link+"\nBerlaku 7 hari. Masuk dengan email "+v.Email); e != nil {
		v.Status = "failed"
		_ = s.Store.Put("invitations", v.ID, v.WorkspaceID, v.CreatedAt, v)
		return fail(503, "Undangan tidak terkirim. Periksa konfigurasi SMTP.")
	}
	if e = logActivity(s.Store, m.WorkspaceID, u.Name, "Anggota diundang", in.Email); e != nil {
		return e
	}
	v.TokenHash = ""
	result := map[string]any{"invitation": v}
	if !s.Production {
		result["development_link"] = link
	}
	jsonOut(w, 201, result)
	return nil
}
func (s *Server) acceptInvite(w http.ResponseWriter, r *http.Request) error {
	u, e := s.current(r)
	if e != nil {
		return e
	}
	var in struct {
		Token string `json:"token"`
	}
	if e = decode(w, r, &in); e != nil {
		return e
	}
	e = s.Store.Transaction(func(st *store.Store) error {
		invitations, e := store.List[model.Invitation](st, "invitations", "*")
		if e != nil {
			return e
		}
		for _, v := range invitations {
			if v.TokenHash != hash(in.Token) {
				continue
			}
			if v.Status != "pending" || v.ExpiresAt < model.Now() {
				return fail(422, "Undangan sudah digunakan atau kedaluwarsa.")
			}
			if v.Email != u.Email {
				return fail(403, "Masuk dengan alamat email penerima undangan.")
			}
			var ws model.Workspace
			if st.Get("workspaces", v.WorkspaceID, &ws) != nil {
				return fail(404, "Workspace tidak tersedia.")
			}
			member := model.Member{ID: v.WorkspaceID + ":" + u.ID, WorkspaceID: v.WorkspaceID, UserID: u.ID, Role: v.Role, CanRead: v.Role == "analyst", CanExport: v.Role == "analyst", SurveyIDs: []string{}}
			var existing model.Member
			if st.Get("members", member.ID, &existing) == nil {
				return fail(409, "Anda sudah menjadi anggota workspace ini.")
			}
			if e = st.Put("members", member.ID, member.WorkspaceID, model.Now(), member); e != nil {
				return e
			}
			v.Status = "accepted"
			if e = st.Put("invitations", v.ID, v.WorkspaceID, v.CreatedAt, v); e != nil {
				return e
			}
			return logActivity(st, v.WorkspaceID, u.Name, "Undangan diterima", u.Email)
		}
		return fail(404, "Undangan tidak ditemukan.")
	})
	if e != nil {
		return e
	}
	jsonOut(w, 200, map[string]bool{"ok": true})
	return nil
}
func (s *Server) updateMember(w http.ResponseWriter, r *http.Request) error {
	u, m, e := s.member(r, r.PathValue("workspace"))
	if e != nil {
		return e
	}
	if m.Role != "owner" {
		return fail(403, "Hanya owner dapat mengubah akses.")
	}
	var in struct {
		Role       string   `json:"role"`
		CanPublish bool     `json:"can_publish"`
		CanRead    bool     `json:"can_read"`
		CanExport  bool     `json:"can_export"`
		SurveyIDs  []string `json:"survey_ids"`
	}
	if e = decode(w, r, &in); e != nil {
		return e
	}
	if in.Role != "editor" && in.Role != "analyst" {
		return fail(422, "Peran harus editor atau analyst.")
	}
	e = s.Store.Transaction(func(st *store.Store) error {
		var member model.Member
		if st.Get("members", r.PathValue("member"), &member) != nil || member.WorkspaceID != m.WorkspaceID {
			return fail(404, "Anggota tidak ditemukan.")
		}
		if member.Role == "owner" {
			return fail(403, "Peran owner tidak dapat diubah.")
		}
		for _, id := range in.SurveyIDs {
			var v model.Survey
			if st.Get("surveys", id, &v) != nil || v.WorkspaceID != m.WorkspaceID || v.DeletedAt != "" {
				return fail(422, "Penugasan survei tidak valid.")
			}
		}
		member.Role = in.Role
		member.CanPublish = in.CanPublish
		member.CanRead = in.CanRead
		member.CanExport = in.CanExport
		member.SurveyIDs = in.SurveyIDs
		if e := st.Put("members", member.ID, member.WorkspaceID, model.Now(), member); e != nil {
			return e
		}
		return logActivity(st, m.WorkspaceID, u.Name, "Akses anggota diperbarui", member.UserID)
	})
	if e != nil {
		return e
	}
	return s.members(w, r)
}
func (s *Server) removeMember(w http.ResponseWriter, r *http.Request) error {
	u, m, e := s.member(r, r.PathValue("workspace"))
	if e != nil {
		return e
	}
	if m.Role != "owner" {
		return fail(403, "Hanya owner dapat mencabut akses.")
	}
	var member model.Member
	if s.Store.Get("members", r.PathValue("member"), &member) != nil || member.WorkspaceID != m.WorkspaceID {
		return fail(404, "Anggota tidak ditemukan.")
	}
	if member.Role == "owner" {
		return fail(403, "Owner tidak dapat dikeluarkan.")
	}
	e = s.Store.Transaction(func(st *store.Store) error {
		if e := st.Delete("members", member.ID); e != nil {
			return e
		}
		return logActivity(st, m.WorkspaceID, u.Name, "Akses anggota dicabut", member.UserID)
	})
	if e != nil {
		return e
	}
	jsonOut(w, 200, map[string]bool{"ok": true})
	return nil
}
func (s *Server) revokeInvite(w http.ResponseWriter, r *http.Request) error {
	u, m, e := s.member(r, r.PathValue("workspace"))
	if e != nil {
		return e
	}
	if m.Role != "owner" {
		return fail(403, "Hanya owner dapat membatalkan undangan.")
	}
	var v model.Invitation
	if s.Store.Get("invitations", r.PathValue("invitation"), &v) != nil || v.WorkspaceID != m.WorkspaceID {
		return fail(404, "Undangan tidak ditemukan.")
	}
	v.Status = "revoked"
	if e = s.Store.Put("invitations", v.ID, v.WorkspaceID, v.CreatedAt, v); e != nil {
		return e
	}
	if e = logActivity(s.Store, m.WorkspaceID, u.Name, "Undangan dibatalkan", v.Email); e != nil {
		return e
	}
	jsonOut(w, 200, map[string]bool{"ok": true})
	return nil
}
func (s *Server) admin(w http.ResponseWriter, r *http.Request) error {
	u, e := s.current(r)
	if e != nil {
		return e
	}
	if !u.Admin {
		return fail(403, "Akses administrator diperlukan.")
	}
	users, e := store.List[model.User](s.Store, "users", "*")
	if e != nil {
		return e
	}
	out := []model.User{}
	for _, v := range users {
		if q := strings.ToLower(r.URL.Query().Get("q")); q != "" && !strings.Contains(strings.ToLower(v.Name+v.Email), q) {
			continue
		}
		out = append(out, publicUser(v))
	}
	surveys, e := store.List[model.Survey](s.Store, "surveys", "*")
	if e != nil {
		return e
	}
	responses, e := store.List[model.Response](s.Store, "responses", "*")
	if e != nil {
		return e
	}
	workspaces, e := store.List[model.Workspace](s.Store, "workspaces", "*")
	if e != nil {
		return e
	}
	logs, e := store.List[model.Activity](s.Store, "activities", "*")
	if e != nil {
		return e
	}
	if len(logs) > 100 {
		logs = logs[:100]
	}
	jsonOut(w, 200, map[string]any{"users": out, "user_count": len(users), "survey_count": len(surveys), "response_count": len(responses), "workspace_count": len(workspaces), "logs": logs})
	return nil
}
func (s *Server) adminUser(w http.ResponseWriter, r *http.Request) error {
	u, e := s.current(r)
	if e != nil {
		return e
	}
	if !u.Admin {
		return fail(403, "Akses administrator diperlukan.")
	}
	var in struct {
		Status string `json:"status"`
	}
	if e = decode(w, r, &in); e != nil {
		return e
	}
	if in.Status != "active" && in.Status != "disabled" {
		return fail(422, "Status tidak valid.")
	}
	e = s.Store.Transaction(func(st *store.Store) error {
		var target model.User
		if st.Get("users", r.PathValue("user"), &target) != nil {
			return fail(404, "Akun tidak ditemukan.")
		}
		if target.Admin {
			return fail(403, "Akun administrator tidak dapat dinonaktifkan melalui endpoint ini.")
		}
		target.Status = in.Status
		if e := st.Put("users", target.ID, "", target.CreatedAt, target); e != nil {
			return e
		}
		return logActivity(st, "platform", u.Name, "Status akun: "+in.Status, target.Email)
	})
	if e != nil {
		return e
	}
	jsonOut(w, 200, map[string]bool{"ok": true})
	return nil
}
