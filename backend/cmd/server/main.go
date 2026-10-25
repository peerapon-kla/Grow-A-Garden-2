// คำสั่งหลักของ backend: เปิด HTTP API + game loop + บันทึก save อัตโนมัติ
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"growagarden/internal/api"
	"growagarden/internal/game"
	"growagarden/internal/store"
)

func main() {
	log.SetFlags(log.Ltime)

	port := env("PORT", "8080")
	dataDir := env("DATA_DIR", filepath.Join("data", "saves"))

	st, err := store.New(dataDir)
	if err != nil {
		log.Fatalf("เริ่มระบบบันทึกไม่สำเร็จ: %v", err)
	}

	players, loadErr := st.LoadAll()
	if loadErr != nil {
		log.Printf("คำเตือน: %v", loadErr)
	}
	log.Printf("โหลดผู้เล่น %d คน จาก %s", len(players), st.Dir())

	engine := game.New(players)
	handler := api.New(engine).Handler()

	// ถ้ากำหนด STATIC_DIR จะเสิร์ฟไฟล์ frontend ที่ build แล้วจากพอร์ตเดียวกันด้วย
	if staticDir := os.Getenv("STATIC_DIR"); staticDir != "" {
		handler = withStatic(handler, staticDir)
		log.Printf("เสิร์ฟไฟล์ frontend จาก %s", staticDir)
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// game loop: เดินเวลาเกมทุก 1 วินาที
	go func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for range tick.C {
			engine.Tick()
		}
	}()

	// autosave ทุก 8 วินาที (เฉพาะผู้เล่นที่มีการเปลี่ยนแปลง)
	go func() {
		save := time.NewTicker(8 * time.Second)
		defer save.Stop()
		for range save.C {
			flush(engine, st)
		}
	}()

	go func() {
		log.Printf("API พร้อมใช้งานที่ http://localhost:%s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server หยุดทำงาน: %v", err)
		}
	}()

	<-stop
	log.Println("กำลังปิดเซิร์ฟเวอร์...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("ปิด HTTP server ไม่เรียบร้อย: %v", err)
	}
	flush(engine, st)
	log.Println("บันทึกข้อมูลเรียบร้อย ปิดระบบ")
}

// withStatic เสิร์ฟไฟล์ frontend ที่ build แล้ว (โหมด deploy พอร์ตเดียว)
// path ที่ไม่ตรงกับไฟล์จริงจะ fallback ไป index.html เพื่อรองรับ SPA
func withStatic(apiHandler http.Handler, dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	indexFile := filepath.Join(dir, "index.html")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			apiHandler.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}

		clean := path.Clean(r.URL.Path)
		target := filepath.Join(dir, clean)
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			files.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, indexFile)
	})
}

// flush เขียนผู้เล่นที่ถูกแก้ไขลงดิสก์
func flush(engine *game.Engine, st *store.Store) {
	dirty := engine.Flush()
	if len(dirty) == 0 {
		return
	}
	saved := 0
	for id, raw := range dirty {
		if err := st.SaveRaw(id, raw); err != nil {
			log.Printf("บันทึกผู้เล่น %s ไม่สำเร็จ: %v", id, err)
			continue
		}
		saved++
	}
	if saved > 0 {
		log.Printf("บันทึกความคืบหน้า %d คน", saved)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
