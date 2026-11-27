package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"surveyhub/internal/model"
	"surveyhub/internal/seed"
	"surveyhub/internal/store"
	"sync"
	"testing"
	"time"
)

type testApp struct {
	s     *Server
	url   string
	owner *http.Client
	wid   string
	t     *testing.T
}

func setup(t *testing.T) *testApp {
	t.Helper()
	dir := t.TempDir()
	st, e := store.Open("", dir)
	if e != nil {
		t.Fatal(e)
	}
	s := &Server{Store: st, DataDir: dir, Origin: "http://localhost:5173"}
	server := httptest.NewServer(s.Handler())
	t.Cleanup(func() { server.Close(); st.DB.Close() })
	jar, _ := cookiejar.New(nil)
	a := &testApp{s: s, url: server.URL, owner: &http.Client{Jar: jar}, t: t}
	a.request(a.owner, "POST", "/auth/register", map[string]any{"name": "Owner Test", "email": "owner@test.demo", "password": "TestingPass123!"}, 201)
	workspaces := a.request(a.owner, "GET", "/workspaces", nil, 200).([]any)
	a.wid = workspaces[0].(map[string]any)["workspace"].(map[string]any)["id"].(string)
	return a
}
func (a *testApp) request(client *http.Client, method, path string, body any, expected int) any {
	a.t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, a.url+"/api/v1"+path, reader)
	req.Header.Set("Content-Type", "application/json")
	if strings.HasSuffix(path, "/responses") && method == "POST" {
		req.Header.Set("Idempotency-Key", "integration-key-00001")
	}
	resp, e := client.Do(req)
	if e != nil {
		a.t.Fatal(e)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != expected {
		a.t.Fatalf("%s %s: status=%d want=%d body=%s", method, path, resp.StatusCode, expected, b)
	}
	var result any
	if len(b) > 0 {
		json.Unmarshal(b, &result)
	}
	return result
}
func (a *testApp) newSurvey(title string) model.Survey {
	a.t.Helper()
	v := a.request(a.owner, "POST", "/workspaces/"+a.wid+"/surveys", map[string]any{"title": title, "questions": seed.Questions()}, 201)
	b, _ := json.Marshal(v)
	var s model.Survey
	json.Unmarshal(b, &s)
	return s
}
func TestEndToEndVersionsExportsAndValidation(t *testing.T) {
	a := setup(t)
	v := a.newSurvey("All question types")
	publicPath := "/public/surveys/" + v.Token
	a.request(http.DefaultClient, "GET", publicPath, nil, 404)
	a.request(a.owner, "POST", "/surveys/"+v.ID+"/publish", nil, 200)
	pub := a.request(http.DefaultClient, "GET", publicPath, nil, 200).(map[string]any)
	version := pub["version_id"].(string)
	// Upload authentic text and reject a file whose extension contradicts its content.
	upload := func(name, content string, expected int) string {
		var b bytes.Buffer
		mw := multipart.NewWriter(&b)
		mw.WriteField("question_id", "attachment")
		part, _ := mw.CreateFormFile("file", name)
		part.Write([]byte(content))
		mw.Close()
		req, _ := http.NewRequest("POST", a.url+"/api/v1"+publicPath+"/uploads", &b)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		resp, e := http.DefaultClient.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		if resp.StatusCode != expected {
			t.Fatalf("upload: %d %+v", resp.StatusCode, out)
		}
		if id, ok := out["id"].(string); ok {
			return id
		}
		return ""
	}
	upload("fake.png", "not an image", 422)
	fileID := upload("feedback.txt", "Useful customer feedback", 201)
	answers := map[string]any{"name": "=SUM(1,2)", "satisfaction": 5, "discovery": "Media sosial", "features": []string{"Kemudahan penggunaan", "Desain & tampilan"}, "frequency": "Setiap hari", "recommend": 9, "visit": "2026-11-15", "feedback": "A useful product", "attachment": fileID}
	body := map[string]any{"version_id": version, "answers": answers}
	bad := map[string]any{"version_id": version, "answers": map[string]any{"satisfaction": 11}}
	a.request(http.DefaultClient, "POST", publicPath+"/responses", bad, 422)
	out := a.request(http.DefaultClient, "POST", publicPath+"/responses", body, 201).(map[string]any)
	a.request(http.DefaultClient, "POST", publicPath+"/responses", body, 200)
	rid := out["response_id"].(string)
	a.request(http.DefaultClient, "GET", "/responses/"+rid, nil, 401)
	a.request(http.DefaultClient, "GET", "/uploads/"+fileID, nil, 401)
	req, _ := http.NewRequest("GET", a.url+"/api/v1/uploads/"+fileID, nil)
	res, e := a.owner.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	fileData, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || string(fileData) != "Useful customer feedback" {
		t.Fatal("private file download failed")
	}
	// Builder edits never rewrite the published version or historical response.
	a.s.Store.Get("surveys", v.ID, &v)
	questions := seed.Questions()
	questions[1].Title = "Renamed rating"
	saved := a.request(a.owner, "PUT", "/surveys/"+v.ID+"/builder", map[string]any{"title": "Edited title", "description": "new", "questions": questions, "revision": v.Revision}, 200).(map[string]any)
	if saved["response_count"] != float64(1) {
		t.Fatal("builder save reset the displayed response count")
	}
	pub = a.request(http.DefaultClient, "GET", publicPath, nil, 200).(map[string]any)
	if pub["definition"].(map[string]any)["title"] != "All question types" {
		t.Fatal("draft leaked to public")
	}
	a.request(a.owner, "POST", "/surveys/"+v.ID+"/publish", nil, 200)
	detail := a.request(a.owner, "GET", "/responses/"+rid, nil, 200).(map[string]any)
	if detail["snapshot"].(map[string]any)["title"] != "All question types" {
		t.Fatal("historical snapshot changed")
	}
	stats := a.request(a.owner, "GET", "/surveys/"+v.ID+"/analytics", nil, 200).(map[string]any)
	if stats["total"] != float64(1) {
		t.Fatal("idempotency did not deduplicate")
	}
	a.request(a.owner, "GET", "/surveys/"+v.ID+"/responses?from=2099-01-01", nil, 200)
	a.request(a.owner, "GET", "/surveys/"+v.ID+"/analytics?from=bad", nil, 422)
	for _, format := range []string{"csv", "xlsx"} {
		job := a.request(a.owner, "POST", "/surveys/"+v.ID+"/exports", map[string]string{"format": format}, 202).(map[string]any)
		id := job["id"].(string)
		for i := 0; i < 100; i++ {
			job = a.request(a.owner, "GET", "/exports/"+id, nil, 200).(map[string]any)
			if job["status"] != "pending" {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if job["status"] != "ready" {
			t.Fatalf("export failed: %+v", job)
		}
		resp, e := a.owner.Get(a.url + "/api/v1/exports/" + id + "/download")
		if e != nil {
			t.Fatal(e)
		}
		data, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if format == "csv" {
			if !strings.Contains(string(data), "'=SUM(1,2)") {
				t.Fatal("CSV formula injection not escaped")
			}
		} else {
			z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
			if e != nil || len(z.File) != 5 {
				t.Fatal("invalid XLSX archive")
			}
		}
	}
	duplicate := a.request(a.owner, "POST", "/surveys/"+v.ID+"/duplicate", nil, 200).(map[string]any)
	if duplicate["response_count"] != float64(0) || duplicate["status"] != "draft" {
		t.Fatal("duplicate copied responses")
	}
	a.request(a.owner, "POST", "/surveys/"+v.ID+"/archive", nil, 200)
	a.request(http.DefaultClient, "GET", publicPath, nil, 404)
	a.request(a.owner, "POST", "/surveys/"+v.ID+"/restore", nil, 200)
	a.request(a.owner, "DELETE", "/surveys/"+v.ID, nil, 200)
	a.request(a.owner, "GET", "/surveys/"+v.ID, nil, 404)
}
func TestConcurrentResponseLimitAndIdempotency(t *testing.T) {
	a := setup(t)
	v := a.newSurvey("Concurrency")
	a.request(a.owner, "PATCH", "/surveys/"+v.ID, map[string]any{"response_limit": 1, "public": true, "thank_you": "Saved", "revision": v.Revision}, 200)
	a.request(a.owner, "POST", "/surveys/"+v.ID+"/publish", nil, 200)
	a.s.Store.Get("surveys", v.ID, &v)
	b, _ := json.Marshal(map[string]any{"version_id": v.VersionID, "answers": map[string]any{"satisfaction": 4, "discovery": "Media sosial", "recommend": 8}})
	var wg sync.WaitGroup
	statuses := make(chan int, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			req, _ := http.NewRequest("POST", a.url+"/api/v1/public/surveys/"+v.Token+"/responses", bytes.NewReader(b))
			req.Header.Set("Idempotency-Key", fmt.Sprintf("parallel-submission-%02d", n))
			res, e := http.DefaultClient.Do(req)
			if e != nil {
				statuses <- 0
				return
			}
			io.Copy(io.Discard, res.Body)
			res.Body.Close()
			statuses <- res.StatusCode
		}(i)
	}
	wg.Wait()
	close(statuses)
	accepted, rejected := 0, 0
	for status := range statuses {
		if status == 201 {
			accepted++
		} else if status == 409 {
			rejected++
		} else {
			t.Errorf("unexpected status %d", status)
		}
	}
	if accepted != 1 || rejected != 11 {
		t.Fatalf("limit race: accepted=%d rejected=%d", accepted, rejected)
	}
}
func TestRBACIsolationInvitationsAndRevocation(t *testing.T) {
	a := setup(t)
	v := a.newSurvey("Private workspace")
	jar, _ := cookiejar.New(nil)
	analyst := &http.Client{Jar: jar}
	a.request(analyst, "POST", "/auth/register", map[string]any{"name": "Analyst", "email": "analyst@test.demo", "password": "TestingPass123!"}, 201)
	a.request(analyst, "GET", "/surveys/"+v.ID, nil, 403)
	a.request(analyst, "POST", "/workspaces/"+a.wid+"/surveys", map[string]string{"title": "Unauthorized"}, 403)
	invite := a.request(a.owner, "POST", "/workspaces/"+a.wid+"/members", map[string]string{"email": "analyst@test.demo", "role": "analyst"}, 201).(map[string]any)
	token := strings.Split(invite["development_link"].(string), "token=")[1]
	a.request(a.owner, "POST", "/invitations/accept", map[string]string{"token": token}, 403)
	a.request(analyst, "POST", "/invitations/accept", map[string]string{"token": token}, 200)
	a.request(analyst, "GET", "/surveys/"+v.ID+"/analytics", nil, 200)
	a.request(analyst, "POST", "/surveys/"+v.ID+"/publish", nil, 403)
	a.request(analyst, "PUT", "/surveys/"+v.ID+"/builder", map[string]string{}, 403)
	a.request(analyst, "GET", "/admin", nil, 403)
	u, _ := findUser(a.s.Store, "analyst@test.demo")
	mid := a.wid + ":" + u.ID
	a.request(a.owner, "PATCH", "/workspaces/"+a.wid+"/members/"+mid, map[string]any{"role": "analyst", "can_export": false, "survey_ids": []string{v.ID}}, 200)
	a.request(analyst, "POST", "/surveys/"+v.ID+"/exports", map[string]string{"format": "csv"}, 403)
	a.request(a.owner, "DELETE", "/workspaces/"+a.wid+"/members/"+mid, nil, 200)
	a.request(analyst, "GET", "/surveys/"+v.ID+"/analytics", nil, 403)
}
func TestPeriodsPasswordsCSRFAndOptimisticRevision(t *testing.T) {
	a := setup(t)
	v := a.newSurvey("Scheduled survey")
	a.request(a.owner, "PATCH", "/surveys/"+v.ID, map[string]any{"start_at": expiration(24 * time.Hour), "end_at": expiration(48 * time.Hour), "public": true, "revision": v.Revision}, 200)
	a.request(a.owner, "POST", "/surveys/"+v.ID+"/publish", nil, 200)
	a.s.Store.Get("surveys", v.ID, &v)
	a.request(http.DefaultClient, "POST", "/public/surveys/"+v.Token+"/responses", map[string]any{"version_id": v.VersionID, "answers": map[string]any{}}, 409)
	a.request(a.owner, "PUT", "/surveys/"+v.ID+"/builder", map[string]any{"title": v.Title, "questions": v.Questions, "revision": 1}, 409)
	req, _ := http.NewRequest("POST", a.url+"/api/v1/auth/logout", nil)
	req.Header.Set("Origin", "https://malicious.example")
	resp, e := a.owner.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatal("cross-origin mutation accepted")
	}
	a.request(http.DefaultClient, "POST", "/auth/forgot-password", map[string]string{"email": "missing@test.demo"}, 200)
	a.request(http.DefaultClient, "POST", "/auth/forgot-password", map[string]string{"email": "owner@test.demo"}, 200)
	entries, _ := os.ReadDir(filepath.Join(a.s.DataDir, "mail"))
	if len(entries) != 1 {
		t.Fatal("development email missing")
	}
	mail, _ := os.ReadFile(filepath.Join(a.s.DataDir, "mail", entries[0].Name()))
	token := strings.Split(strings.Split(string(mail), "token=")[1], "\n")[0]
	a.request(http.DefaultClient, "POST", "/auth/reset-password", map[string]string{"token": token, "password": "NewTestingPass123!"}, 200)
	a.request(a.owner, "GET", "/me", nil, 401)
	a.request(http.DefaultClient, "POST", "/auth/reset-password", map[string]string{"token": token, "password": "NewTestingPass123!"}, 422)
	a.request(a.owner, "POST", "/auth/login", map[string]string{"email": "owner@test.demo", "password": "NewTestingPass123!"}, 200)
	a.request(a.owner, "POST", "/auth/logout", nil, 200)
	a.request(a.owner, "GET", "/me", nil, 401)
}

func TestPublishConfigurationAndAnswerBoundaries(t *testing.T) {
	a := setup(t)
	blank := a.request(a.owner, "POST", "/workspaces/"+a.wid+"/surveys", map[string]any{"title": "Needs questions"}, 201).(map[string]any)
	a.request(a.owner, "POST", "/surveys/"+blank["id"].(string)+"/publish", nil, 422)
	cases := []struct {
		name string
		q    model.Question
	}{
		{"duplicate choices", model.Question{ID: "q", Type: "multiple", Title: "Test", Config: model.Config{Options: []string{"same", "same"}}}},
		{"invalid rating", model.Question{ID: "q", Type: "rating", Title: "Test", Config: model.Config{Min: 1, Max: 1}}},
		{"invalid date bounds", model.Question{ID: "q", Type: "date", Title: "Test", Config: model.Config{MinDate: "2026-12-01", MaxDate: "2026-11-01"}}},
		{"unsafe extension", model.Question{ID: "q", Type: "file", Title: "Test", Config: model.Config{MaxMB: 5, Allowed: []string{"exe"}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if len(validateDefinition(model.Definition{Title: "Test", Questions: []model.Question{c.q}}, true)) == 0 {
				t.Fatal("invalid configuration accepted")
			}
		})
	}
	v := a.newSurvey("End date and close")
	a.request(a.owner, "POST", "/surveys/"+v.ID+"/publish", nil, 200)
	a.s.Store.Get("surveys", v.ID, &v)
	a.request(a.owner, "POST", "/surveys/"+v.ID+"/close", nil, 200)
	a.request(http.DefaultClient, "POST", "/public/surveys/"+v.Token+"/responses", map[string]any{"version_id": v.VersionID, "answers": map[string]any{}}, 409)
	a.request(a.owner, "POST", "/surveys/"+v.ID+"/publish", nil, 200)
	a.s.Store.Get("surveys", v.ID, &v)
	a.request(a.owner, "PATCH", "/surveys/"+v.ID, map[string]any{"end_at": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), "revision": v.Revision, "public": true}, 200)
	a.request(http.DefaultClient, "POST", "/public/surveys/"+v.Token+"/responses", map[string]any{"version_id": v.VersionID, "answers": map[string]any{}}, 409)
	a.request(a.owner, "POST", "/surveys/"+v.ID+"/publish", nil, 409)
}

func TestAdministratorDisableAndWorkspaceIsolation(t *testing.T) {
	a := setup(t)
	owner, _ := findUser(a.s.Store, "owner@test.demo")
	owner.Admin = true
	if e := a.s.Store.Put("users", owner.ID, "", owner.CreatedAt, owner); e != nil {
		t.Fatal(e)
	}
	jar, _ := cookiejar.New(nil)
	other := &http.Client{Jar: jar}
	otherUser := a.request(other, "POST", "/auth/register", map[string]any{"name": "Other user", "email": "other@test.demo", "password": "TestingPass123!"}, 201).(map[string]any)
	a.request(a.owner, "GET", "/admin?q=Other", nil, 200)
	a.request(other, "GET", "/workspaces/"+a.wid+"/dashboard", nil, 403)
	a.request(a.owner, "PATCH", "/admin/users/"+otherUser["id"].(string), map[string]string{"status": "disabled"}, 200)
	a.request(other, "GET", "/me", nil, 401)
	a.request(other, "POST", "/auth/login", map[string]string{"email": "other@test.demo", "password": "TestingPass123!"}, 401)
	a.request(a.owner, "PATCH", "/admin/users/"+otherUser["id"].(string), map[string]string{"status": "active"}, 200)
	a.request(other, "POST", "/auth/login", map[string]string{"email": "other@test.demo", "password": "TestingPass123!"}, 200)
	a.request(a.owner, "PATCH", "/admin/users/"+owner.ID, map[string]string{"status": "disabled"}, 403)
}

func TestTrendIntervals(t *testing.T) {
	daily := map[string]int{"2026-11-01": 2, "2026-11-02": 3, "2026-11-03": 4, "2026-12-01": 5}
	weekly := aggregateTrend(daily, "week")
	if weekly["2026-10-26"] != 2 || weekly["2026-11-02"] != 7 || weekly["2026-11-30"] != 5 {
		t.Fatal("weekly aggregation lost dates/counts")
	}
	monthly := aggregateTrend(daily, "month")
	if monthly["2026-11-01"] != 9 || monthly["2026-12-01"] != 5 {
		t.Fatal("monthly aggregation lost counts")
	}
}
