package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"surveyhub/internal/model"
	"surveyhub/internal/store"
	"time"
)

func (s *Server) filtered(v model.Survey, from, to string) ([]model.Response, error) {
	var ws model.Workspace
	if e := s.Store.Get("workspaces", v.WorkspaceID, &ws); e != nil {
		return nil, e
	}
	loc, e := time.LoadLocation(ws.Timezone)
	if e != nil {
		return nil, e
	}
	var start, end time.Time
	if from != "" {
		if !parseDate(from) {
			return nil, fail(422, "Tanggal awal harus YYYY-MM-DD.")
		}
		start, _ = time.ParseInLocation("2006-01-02", from, loc)
	}
	if to != "" {
		if !parseDate(to) {
			return nil, fail(422, "Tanggal akhir harus YYYY-MM-DD.")
		}
		end, _ = time.ParseInLocation("2006-01-02", to, loc)
		end = end.AddDate(0, 0, 1)
	}
	if !start.IsZero() && !end.IsZero() && !end.After(start) {
		return nil, fail(422, "Rentang tanggal tidak valid.")
	}
	all, e := store.List[model.Response](s.Store, "responses", v.ID)
	if e != nil {
		return nil, e
	}
	out := []model.Response{}
	for _, a := range all {
		t, _ := time.Parse(time.RFC3339Nano, a.SubmittedAt)
		if (!start.IsZero() && t.Before(start)) || (!end.IsZero() && !t.Before(end)) {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}
func (s *Server) responses(w http.ResponseWriter, r *http.Request) error {
	v, _, _, e := s.survey(r, "read")
	if e != nil {
		return e
	}
	all, e := s.filtered(v, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if e != nil {
		return e
	}
	if r.URL.Query().Get("sort") == "oldest" {
		sort.Slice(all, func(i, j int) bool { return all[i].SubmittedAt < all[j].SubmittedAt })
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if size < 1 || size > 100 {
		size = 15
	}
	start := (page - 1) * size
	if start > len(all) {
		start = len(all)
	}
	end := start + size
	if end > len(all) {
		end = len(all)
	}
	for i := range all {
		all[i].Fingerprint = ""
	}
	jsonOut(w, 200, map[string]any{"items": all[start:end], "total": len(all), "page": page, "size": size})
	return nil
}
func (s *Server) responseDetail(w http.ResponseWriter, r *http.Request) error {
	var a model.Response
	if s.Store.Get("responses", r.PathValue("response"), &a) != nil {
		return fail(404, "Respons tidak ditemukan.")
	}
	r.SetPathValue("survey", a.SurveyID)
	if _, _, _, e := s.survey(r, "read"); e != nil {
		return e
	}
	a.Fingerprint = ""
	jsonOut(w, 200, a)
	return nil
}

type QuestionStat struct {
	Key         string             `json:"key"`
	Question    model.Question     `json:"question"`
	Answered    int                `json:"answered"`
	Empty       int                `json:"empty"`
	Total       int                `json:"total"`
	Counts      map[string]int     `json:"counts"`
	Percentages map[string]float64 `json:"percentages"`
	Mean        float64            `json:"mean"`
	Median      float64            `json:"median"`
	Values      []float64          `json:"-"`
	Texts       []string           `json:"texts"`
}

func questionKey(q model.Question) string { b, _ := json.Marshal(q); return hash(string(b))[:12] }
func (s *Server) analytics(w http.ResponseWriter, r *http.Request) error {
	v, _, _, e := s.survey(r, "read")
	if e != nil {
		return e
	}
	all, e := s.filtered(v, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if e != nil {
		return e
	}
	var ws model.Workspace
	if e = s.Store.Get("workspaces", v.WorkspaceID, &ws); e != nil {
		return e
	}
	loc, _ := time.LoadLocation(ws.Timezone)
	trend := map[string]int{}
	stats := []*QuestionStat{}
	index := map[string]*QuestionStat{}
	first, last := "", ""
	for _, a := range all {
		t, _ := time.Parse(time.RFC3339Nano, a.SubmittedAt)
		trend[t.In(loc).Format("2006-01-02")]++
		if first == "" || a.SubmittedAt < first {
			first = a.SubmittedAt
		}
		if a.SubmittedAt > last {
			last = a.SubmittedAt
		}
		for _, q := range a.Snapshot.Questions {
			key := questionKey(q)
			stat := index[key]
			if stat == nil {
				stat = &QuestionStat{Key: key, Question: q, Counts: map[string]int{}, Percentages: map[string]float64{}, Texts: []string{}}
				index[key] = stat
				stats = append(stats, stat)
				if q.Type == "multiple" || q.Type == "checkbox" || q.Type == "dropdown" {
					for _, o := range q.Config.Options {
						stat.Counts[o] = 0
					}
				}
				if q.Type == "rating" || q.Type == "scale" {
					for i := q.Config.Min; i <= q.Config.Max; i++ {
						stat.Counts[strconv.Itoa(i)] = 0
					}
				}
			}
			stat.Total++
			value := a.Answers[q.ID]
			if empty(value) {
				stat.Empty++
				continue
			}
			stat.Answered++
			switch q.Type {
			case "multiple", "dropdown", "date":
				stat.Counts[msg(value)]++
			case "checkbox":
				if values, ok := value.([]any); ok {
					for _, item := range values {
						stat.Counts[msg(item)]++
					}
				}
			case "rating", "scale":
				if n, ok := value.(float64); ok {
					stat.Values = append(stat.Values, n)
					stat.Mean += n
					stat.Counts[strconv.FormatFloat(n, 'f', 0, 64)]++
				}
			case "short", "paragraph":
				if len(stat.Texts) < 30 {
					stat.Texts = append(stat.Texts, msg(value))
				}
			}
		}
	}
	for _, stat := range stats {
		if n := len(stat.Values); n > 0 {
			sort.Float64s(stat.Values)
			stat.Mean /= float64(n)
			stat.Median = stat.Values[n/2]
			if n%2 == 0 {
				stat.Median = (stat.Values[n/2-1] + stat.Values[n/2]) / 2
			}
		}
		for k, count := range stat.Counts {
			if stat.Answered > 0 {
				stat.Percentages[k] = float64(count) * 100 / float64(stat.Answered)
			}
		}
	}
	interval := r.URL.Query().Get("interval")
	if interval == "" || interval == "auto" {
		start, end := r.URL.Query().Get("from"), r.URL.Query().Get("to")
		keys := []string{}
		for day := range trend {
			keys = append(keys, day)
		}
		sort.Strings(keys)
		if len(keys) > 0 {
			if start == "" {
				start = keys[0]
			}
			if end == "" {
				end = keys[len(keys)-1]
			}
		}
		fromTime, _ := time.Parse("2006-01-02", start)
		toTime, _ := time.Parse("2006-01-02", end)
		span := toTime.Sub(fromTime).Hours() / 24
		interval = "day"
		if span > 90 {
			interval = "week"
		}
		if span > 365 {
			interval = "month"
		}
	}
	if interval != "day" && interval != "week" && interval != "month" {
		return fail(422, "Interval harus auto, day, week, atau month.")
	}
	trend = aggregateTrend(trend, interval)
	jsonOut(w, 200, map[string]any{"total": len(all), "trend": trend, "interval": interval, "questions": stats, "first_at": first, "last_at": last, "timezone": ws.Timezone})
	return nil
}
func aggregateTrend(daily map[string]int, interval string) map[string]int {
	grouped := map[string]int{}
	for day, count := range daily {
		d, e := time.Parse("2006-01-02", day)
		if e != nil {
			continue
		}
		switch interval {
		case "week":
			d = d.AddDate(0, 0, -(int(d.Weekday())+6)%7)
		case "month":
			d = time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
		}
		grouped[d.Format("2006-01-02")] += count
	}
	return grouped
}
func answerString(v any) string {
	if empty(v) {
		return ""
	}
	if a, ok := v.([]any); ok {
		out := []string{}
		for _, x := range a {
			out = append(out, msg(x))
		}
		return strings.Join(out, "; ")
	}
	if n, ok := v.(float64); ok {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}
