package seed

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"math/rand"
	"surveyhub/internal/model"
	"surveyhub/internal/store"
	"time"
)

func Questions() []model.Question {
	return []model.Question{
		{ID: "name", Type: "short", Title: "Siapa nama Anda?", Config: model.Config{Max: 100}},
		{ID: "satisfaction", Type: "rating", Title: "Seberapa puas Anda dengan pengalaman bersama kami?", Required: true, Config: model.Config{Min: 1, Max: 5, MinLabel: "Kurang puas", MaxLabel: "Sangat puas"}},
		{ID: "discovery", Type: "multiple", Title: "Dari mana Anda mengenal kami?", Required: true, Config: model.Config{Options: []string{"Media sosial", "Rekomendasi teman", "Mesin pencari", "Acara / komunitas"}}},
		{ID: "features", Type: "checkbox", Title: "Apa yang paling Anda sukai?", Config: model.Config{Options: []string{"Kemudahan penggunaan", "Desain & tampilan", "Layanan pelanggan", "Fitur yang lengkap"}, Max: 3}},
		{ID: "frequency", Type: "dropdown", Title: "Seberapa sering Anda menggunakan produk kami?", Config: model.Config{Options: []string{"Setiap hari", "Beberapa kali seminggu", "Seminggu sekali", "Sesekali"}}},
		{ID: "recommend", Type: "scale", Title: "Seberapa mungkin Anda merekomendasikan kami?", Required: true, Config: model.Config{Min: 0, Max: 10, MinLabel: "Tidak mungkin", MaxLabel: "Sangat mungkin"}},
		{ID: "visit", Type: "date", Title: "Kapan terakhir Anda menggunakan layanan kami?", Config: model.Config{}},
		{ID: "feedback", Type: "paragraph", Title: "Apa yang bisa kami lakukan lebih baik?", Config: model.Config{Max: 2000}},
		{ID: "attachment", Type: "file", Title: "Punya tangkapan layar atau dokumen pendukung?", Config: model.Config{MaxMB: 5, Allowed: []string{"pdf", "png", "jpg", "txt"}}},
	}
}
func Run(st *store.Store) error {
	var existing model.User
	if st.Get("users", "demo-owner", &existing) == nil {
		return nil
	}
	return st.Transaction(func(st *store.Store) error {
		pass, e := bcrypt.GenerateFromPassword([]byte("SurveyHub2026!"), bcrypt.DefaultCost)
		if e != nil {
			return e
		}
		now := time.Now().UTC()
		date := now.AddDate(0, -3, 0).Format(time.RFC3339Nano)
		people := []struct {
			ID, Name, Email, Role string
			Admin                 bool
		}{{"demo-owner", "Dimas Pratama", "dimas@surveyhub.demo", "owner", true}, {"demo-editor", "Nadia Putri", "nadia@surveyhub.demo", "editor", false}, {"demo-analyst", "Raka Wijaya", "raka@surveyhub.demo", "analyst", false}, {"demo-4", "Sarah Chen", "sarah@surveyhub.demo", "editor", false}, {"demo-5", "Arif Rahman", "arif@surveyhub.demo", "analyst", false}, {"demo-6", "Maya Lestari", "maya@surveyhub.demo", "editor", false}}
		ws := model.Workspace{ID: "workspace-studio", Name: "Studio Workspace", OwnerID: "demo-owner", Timezone: "Asia/Bangkok", CreatedAt: date}
		if e = st.Put("workspaces", ws.ID, ws.OwnerID, date, ws); e != nil {
			return e
		}
		for _, p := range people {
			u := model.User{ID: p.ID, Name: p.Name, Email: p.Email, Password: string(pass), Status: "active", Admin: p.Admin, CreatedAt: date}
			if e = st.Put("users", u.ID, "", date, u); e != nil {
				return e
			}
			m := model.Member{ID: ws.ID + ":" + u.ID, WorkspaceID: ws.ID, UserID: u.ID, Role: p.Role, CanPublish: p.Role == "owner" || p.ID == "demo-editor", CanRead: true, CanExport: p.Role != "editor", SurveyIDs: []string{}}
			if e = st.Put("members", m.ID, ws.ID, date, m); e != nil {
				return e
			}
		}
		catalog := []struct {
			Title, Description, Category, Color, Status string
			Count                                       int
		}{
			{"Customer Satisfaction Survey", "Bantu kami menciptakan pengalaman yang lebih baik. Pendapat Anda sangat berarti bagi kami.", "Customer experience", "green", "published", 348},
			{"Employee Engagement Q4", "Dengarkan suara tim, bangun lingkungan kerja yang lebih baik bersama.", "Human resources", "purple", "published", 186},
			{"Product Feedback — November", "Apa yang Anda sukai dan apa yang perlu kami tingkatkan? Bagikan cerita Anda.", "Product research", "orange", "published", 243},
			{"Event Registration", "Daftarkan diri Anda untuk acara komunitas kreatif kami berikutnya.", "Events", "blue", "published", 127},
			{"Website Usability Study", "Ceritakan pengalaman Anda menjelajahi website kami.", "User research", "rose", "draft", 0},
			{"Brand Awareness Research", "Kenali bagaimana audiens melihat dan merasakan brand kami.", "Marketing", "lime", "draft", 0},
			{"New Hire Onboarding", "Selamat bergabung! Bantu kami menyempurnakan perjalanan onboarding Anda.", "Human resources", "blue", "published", 64},
			{"Community Check-in", "Mari saling mengenal dan membangun komunitas yang lebih terhubung.", "Community", "green", "published", 93},
			{"Workshop Evaluation", "Terima kasih telah hadir. Bagikan pelajaran dan pengalaman Anda.", "Events", "purple", "closed", 112},
			{"Design Sprint Retrospective", "Refleksi perjalanan sprint: apa yang berhasil dan apa selanjutnya?", "Product research", "orange", "closed", 48},
			{"Feature Request Board", "Bantu tentukan fitur berikutnya untuk produk kami.", "Product research", "rose", "draft", 0},
			{"Customer Interview Sign-up", "Kami ingin mendengar cerita Anda. Bergabunglah dalam sesi interview.", "Customer experience", "lime", "draft", 0},
			{"2026 Learning & Development", "Petakan kebutuhan pembelajaran dan tumbuh bersama tim.", "Human resources", "green", "published", 79},
			{"Summer Campaign Review", "Hasil dan masukan dari kampanye musim panas.", "Marketing", "orange", "archived", 86},
			{"Partner Experience Survey", "Membangun kemitraan yang lebih kuat melalui masukan Anda.", "Customer experience", "blue", "draft", 0},
			{"Creative Meetup RSVP", "Satu sore untuk terhubung, berkarya, dan bertukar ide.", "Events", "purple", "published", 37},
		}
		rng := rand.New(rand.NewSource(42))
		names := []string{"Ayu Pratiwi", "Budi Santoso", "Citra Dewi", "Deni Saputra", "Elena Kusuma", "Fajar Hidayat", "Gita Ananda", "Hendra Wijaya", "Intan Sari", "Joko Prasetyo", "Kevin Tan", "Laras Permata", "Mira Safitri", "Niko Aditya", "Olivia Putri", "Putra Wibowo"}
		feedback := []string{"Pengalamannya menyenangkan, terima kasih!", "Desainnya bersih dan mudah digunakan.", "Akan lebih baik jika ada lebih banyak panduan.", "Tim support sangat membantu dan responsif.", "Saya suka pembaruan terakhir. Teruskan!", "Prosesnya cepat dan intuitif.", "Semoga fitur pencarian bisa ditingkatkan.", "Sangat membantu pekerjaan sehari-hari."}
		for i, item := range catalog {
			id := fmt.Sprintf("survey-%02d", i+1)
			created := now.AddDate(0, 0, -45+i).Format(time.RFC3339Nano)
			qs := Questions()
			if i != 0 {
				qs = qs[:6]
			}
			v := model.Survey{ID: id, WorkspaceID: ws.ID, Title: item.Title, Description: item.Description, Category: item.Category, Color: item.Color, Status: item.Status, Token: fmt.Sprintf("demo-%s", id), Questions: qs, Revision: 1, Public: true, ThankYou: "Terima kasih telah berbagi! Masukan Anda membantu kami menjadi lebih baik.", CreatedAt: created, UpdatedAt: now.Add(-time.Duration(i*7) * time.Hour).Format(time.RFC3339Nano)}
			version := model.Version{ID: "version-" + id, SurveyID: id, Number: 1, Definition: model.Definition{Title: v.Title, Description: v.Description, Questions: qs}, CreatedAt: created}
			if item.Status != "draft" {
				v.VersionID = version.ID
				if e = st.Put("versions", version.ID, id, created, version); e != nil {
					return e
				}
			}
			if e = st.Put("surveys", id, ws.ID, created, v); e != nil {
				return e
			}
			for j := 0; j < item.Count; j++ {
				at := now.Add(-time.Duration(rng.Intn(28*24*60)) * time.Minute)
				rating := float64(3 + rng.Intn(3))
				answers := map[string]any{"name": names[rng.Intn(len(names))], "satisfaction": rating, "discovery": qs[2].Config.Options[rng.Intn(4)], "features": []any{qs[3].Config.Options[rng.Intn(4)]}, "frequency": qs[4].Config.Options[rng.Intn(4)], "recommend": float64(5 + rng.Intn(6))}
				if i == 0 {
					answers["visit"] = at.Format("2006-01-02")
					if j%4 != 0 {
						answers["feedback"] = feedback[rng.Intn(len(feedback))]
					}
				}
				a := model.Response{ID: fmt.Sprintf("seed-%02d-%04d", i+1, j+1), SurveyID: id, VersionID: version.ID, Snapshot: version.Definition, Answers: answers, SubmittedAt: at.Format(time.RFC3339Nano), Fingerprint: "seed"}
				if e = st.Put("responses", a.ID, id, a.SubmittedAt, a); e != nil {
					return e
				}
			}
			a := model.Activity{ID: model.ID(), WorkspaceID: ws.ID, Actor: people[i%len(people)].Name, Action: map[bool]string{true: "Survei dipublikasikan", false: "Draft diperbarui"}[item.Status == "published"], Target: item.Title, CreatedAt: v.UpdatedAt}
			if e = st.Put("activities", a.ID, ws.ID, a.CreatedAt, a); e != nil {
				return e
			}
		}
		return nil
	})
}
