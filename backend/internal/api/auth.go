package api

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"net/mail"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"
	"surveyhub/internal/model"
	"surveyhub/internal/store"
	"time"
	"unicode"
)

func validEmail(v string) bool {
	a, e := mail.ParseAddress(v)
	return e == nil && a.Address == v && !strings.ContainsAny(v, "\r\n")
}
func strong(v string) bool {
	if len(v) < 10 || len(v) > 72 {
		return false
	}
	var upper, lower, number bool
	for _, r := range v {
		upper = upper || unicode.IsUpper(r)
		lower = lower || unicode.IsLower(r)
		number = number || unicode.IsDigit(r)
	}
	return upper && lower && number
}
func findUser(st *store.Store, email string) (model.User, bool) {
	users, e := store.List[model.User](st, "users", "*")
	if e != nil {
		return model.User{}, false
	}
	for _, u := range users {
		if u.Email == strings.ToLower(strings.TrimSpace(email)) {
			return u, true
		}
	}
	return model.User{}, false
}
func (s *Server) session(w http.ResponseWriter, u model.User) error {
	token := model.ID() + model.ID()
	session := model.Session{ID: hash(token), UserID: u.ID, ExpiresAt: expiration(7 * 24 * time.Hour)}
	if e := s.Store.Put("sessions", session.ID, u.ID, model.Now(), session); e != nil {
		return e
	}
	http.SetCookie(w, &http.Cookie{Name: "surveyhub_session", Value: token, Path: "/", HttpOnly: true, Secure: s.Production, SameSite: http.SameSiteLaxMode, MaxAge: 604800})
	return nil
}
func (s *Server) register(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if e := decode(w, r, &in); e != nil {
		return e
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if !required(in.Name) || len(in.Name) > 100 || !validEmail(in.Email) || !strong(in.Password) {
		return fail(422, "Nama dan email harus valid. Kata sandi minimal 10 karakter, dengan huruf besar, huruf kecil, dan angka.")
	}
	password, e := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	u := model.User{ID: model.ID(), Name: strings.TrimSpace(in.Name), Email: in.Email, Password: string(password), Status: "active", CreatedAt: model.Now()}
	e = s.Store.Transaction(func(st *store.Store) error {
		if _, ok := findUser(st, in.Email); ok {
			return fail(409, "Email sudah digunakan.")
		}
		if e := st.Put("users", u.ID, "", u.CreatedAt, u); e != nil {
			return e
		}
		return newWorkspace(st, u, u.Name+"'s workspace", "Asia/Bangkok")
	})
	if e != nil {
		return e
	}
	if e = s.session(w, u); e != nil {
		return e
	}
	jsonOut(w, 201, publicUser(u))
	return nil
}
func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if e := decode(w, r, &in); e != nil {
		return e
	}
	u, ok := findUser(s.Store, in.Email)
	if !ok || u.Status != "active" || bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(in.Password)) != nil {
		return fail(401, "Email atau kata sandi tidak sesuai.")
	}
	if e := s.session(w, u); e != nil {
		return e
	}
	jsonOut(w, 200, publicUser(u))
	return nil
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	if c, e := r.Cookie("surveyhub_session"); e == nil {
		if e = s.Store.Delete("sessions", hash(c.Value)); e != nil {
			return e
		}
	}
	http.SetCookie(w, &http.Cookie{Name: "surveyhub_session", Value: "", Path: "/", HttpOnly: true, Secure: s.Production, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	jsonOut(w, 200, map[string]bool{"ok": true})
	return nil
}
func (s *Server) me(w http.ResponseWriter, r *http.Request) error {
	u, e := s.current(r)
	if e != nil {
		return e
	}
	jsonOut(w, 200, publicUser(u))
	return nil
}
func (s *Server) updateMe(w http.ResponseWriter, r *http.Request) error {
	u, e := s.current(r)
	if e != nil {
		return e
	}
	var in struct {
		Name            string `json:"name"`
		CurrentPassword string `json:"current_password"`
		Password        string `json:"password"`
	}
	if e = decode(w, r, &in); e != nil {
		return e
	}
	if !required(in.Name) || len(in.Name) > 100 {
		return fail(422, "Nama wajib diisi, maksimal 100 karakter.")
	}
	if in.Password != "" {
		if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(in.CurrentPassword)) != nil {
			return fail(422, "Kata sandi saat ini tidak sesuai.")
		}
		if !strong(in.Password) {
			return fail(422, "Kata sandi baru minimal 10 karakter, huruf besar, huruf kecil, dan angka.")
		}
		b, _ := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		u.Password = string(b)
	}
	u.Name = in.Name
	if e = s.Store.Put("users", u.ID, "", u.CreatedAt, u); e != nil {
		return e
	}
	jsonOut(w, 200, publicUser(u))
	return nil
}
func (s *Server) sendMail(to, subject, body string) error {
	host := os.Getenv("SMTP_HOST")
	from := os.Getenv("SMTP_FROM")
	if from == "" {
		from = "hello@surveyhub.local"
	}
	if host == "" {
		if s.Production {
			return fmt.Errorf("SMTP_HOST wajib untuk produksi")
		}
		if e := os.MkdirAll(s.mailPath(), 0700); e != nil {
			return e
		}
		return os.WriteFile(filepath.Join(s.mailPath(), model.Now()[:10]+"-"+model.ID()+".eml"), []byte("To: "+to+"\r\nSubject: "+subject+"\r\n\r\n"+body), 0600)
	}
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	var auth smtp.Auth
	if os.Getenv("SMTP_USER") != "" {
		auth = smtp.PlainAuth("", os.Getenv("SMTP_USER"), os.Getenv("SMTP_PASSWORD"), host)
	}
	return smtp.SendMail(host+":"+port, auth, from, []string{to}, []byte("From: "+from+"\r\nTo: "+to+"\r\nSubject: "+subject+"\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n"+body))
}
func (s *Server) forgot(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email string `json:"email"`
	}
	if e := decode(w, r, &in); e != nil {
		return e
	}
	if u, ok := findUser(s.Store, in.Email); ok && u.Status == "active" {
		token := model.ID() + model.ID()
		v := model.Reset{ID: hash(token), UserID: u.ID, ExpiresAt: expiration(time.Hour)}
		if e := s.Store.Put("resets", v.ID, u.ID, model.Now(), v); e != nil {
			return e
		}
		if e := s.sendMail(u.Email, "Reset kata sandi SurveyHub", s.Origin+"/reset-password?token="+token+"\nTautan berlaku 1 jam."); e != nil {
			_ = s.Store.Delete("resets", v.ID)
			log.Printf("reset email failed: %v", e)
		}
	}
	jsonOut(w, 200, map[string]string{"message": "Jika email terdaftar, instruksi reset akan dikirim. Pada development, periksa backend/data/mail."})
	return nil
}
func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if e := decode(w, r, &in); e != nil {
		return e
	}
	if !strong(in.Password) {
		return fail(422, "Kata sandi minimal 10 karakter, huruf besar, huruf kecil, dan angka.")
	}
	e := s.Store.Transaction(func(st *store.Store) error {
		var reset model.Reset
		if st.Get("resets", hash(in.Token), &reset) != nil || reset.ExpiresAt < model.Now() {
			return fail(422, "Tautan reset tidak valid atau telah kedaluwarsa.")
		}
		var u model.User
		if e := st.Get("users", reset.UserID, &u); e != nil {
			return e
		}
		b, _ := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		u.Password = string(b)
		if e := st.Put("users", u.ID, "", u.CreatedAt, u); e != nil {
			return e
		}
		sessions, e := store.List[model.Session](st, "sessions", u.ID)
		if e != nil {
			return e
		}
		for _, v := range sessions {
			if e := st.Delete("sessions", v.ID); e != nil {
				return e
			}
		}
		resets, e := store.List[model.Reset](st, "resets", u.ID)
		if e != nil {
			return e
		}
		for _, v := range resets {
			if e := st.Delete("resets", v.ID); e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		return e
	}
	jsonOut(w, 200, map[string]bool{"ok": true})
	return nil
}
