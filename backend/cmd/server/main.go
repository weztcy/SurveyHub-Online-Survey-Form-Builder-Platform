package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"surveyhub/internal/api"
	"surveyhub/internal/seed"
	"surveyhub/internal/store"
	"time"
	_ "time/tzdata"
)

func main() {
	seedFlag := flag.Bool("seed", false, "Tambahkan demo data jika belum ada")
	backup := flag.String("backup", "", "Backup SQLite ke path baru")
	purge := flag.Bool("purge", false, "Purge soft-deleted surveys yang melewati 30 hari")
	flag.Parse()
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "data"
	}
	st, e := store.Open(os.Getenv("DATABASE_URL"), dir)
	if e != nil {
		log.Fatal(e)
	}
	defer st.DB.Close()
	if *backup != "" {
		if e = st.Backup(*backup); e != nil {
			log.Fatal(e)
		}
		log.Print("Backup selesai")
		return
	}
	production := os.Getenv("APP_ENV") == "production"
	if production && os.Getenv("SMTP_HOST") == "" {
		log.Fatal("SMTP_HOST wajib di production")
	}
	if *seedFlag {
		if production {
			log.Fatal("Demo seed dilarang di production")
		}
		if e = seed.Run(st); e != nil {
			log.Fatal(e)
		}
		log.Print("Demo data siap")
	}
	origin := os.Getenv("PUBLIC_ORIGIN")
	if origin == "" {
		origin = "http://localhost:5173"
	}
	s := &api.Server{Store: st, DataDir: dir, Origin: origin, Production: production}
	if *purge {
		if e = s.PurgeDeleted(); e != nil {
			log.Fatal(e)
		}
		log.Print("Purge selesai")
		return
	}
	s.StartMaintenance()
	s.ResumeExports()
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{Addr: addr, Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second, MaxHeaderBytes: 1 << 20}
	log.Printf("SurveyHub API: http://%s", addr)
	log.Fatal(server.ListenAndServe())
}
