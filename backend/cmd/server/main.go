// คำสั่งหลักของ backend: เปิด HTTP API + game loop + บันทึก save อัตโนมัติ
package main

import (
	"context"
	"log/slog"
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
	// log แบบมีโครงสร้าง (key=value) ภาษาไทยในข้อความ
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	port := env("PORT", "8080")
	dataDir := env("DATA_DIR", filepath.Join("data", "saves"))

	st, err := store.New(dataDir)
	if err != nil {
		slog.Error("เริ่มระบบบันทึกไม่สำเร็จ", "error", err)
		os.Exit(1)
	}

	players, loadErr := st.LoadAll()
	if loadErr != nil {
		slog.Warn("โหลด save บางไฟล์ไม่สำเร็จ", "error", loadErr)
	}
	slog.Info("โหลดผู้เล่นสำเร็จ", "players", len(players), "dir", st.Dir())

	engine := game.New(players)
	handler := api.New(engine).Handler()

	// ถ้ากำหนด STATIC_DIR จะเสิร์ฟไฟล์ frontend ที่ build แล้วจากพอร์ตเดียวกันด้วย
	if staticDir := os.Getenv("STATIC_DIR"); staticDir != "" {
		handler = api.GzipMiddleware(withStatic(handler, staticDir))
		slog.Info("เสิร์ฟไฟล์ frontend", "dir", staticDir)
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
		slog.Info("API พร้อมใช้งาน", "url", "http://localhost:"+port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server หยุดทำงาน", "error", err)
			os.Exit(1)
		}
	}()

	<-stop
	slog.Info("กำลังปิดเซิร์ฟเวอร์")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.Warn("ปิด HTTP server ไม่เรียบร้อย", "error", err)
	}
	flush(engine, st)
	slog.Info("บันทึกข้อมูลเรียบร้อย ปิดระบบ")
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

// flush เขียนผู้เล่นที่ถูกแก้ไขลงดิสก์ แล้ว commit เฉพาะ revision ที่เขียนสำเร็จ
func flush(engine *game.Engine, st *store.Store) {
	pending := engine.Flush()
	if len(pending) == 0 {
		return
	}
	saved := 0
	for _, save := range pending {
		if err := st.SaveRaw(save.ID, save.Raw); err != nil {
			slog.Error("บันทึกผู้เล่นไม่สำเร็จ", "player", save.ID, "error", err)
			continue
		}
		// ถ้า state เปลี่ยนระหว่างเขียน (revision ใหม่) Commit จะไม่ล้าง dirty
		// ทำให้ autosave รอบหน้าบันทึกข้อมูลล่าสุดอีกครั้ง
		engine.Commit(save.ID, save.Revision)
		saved++
	}
	if saved > 0 {
		slog.Info("บันทึกความคืบหน้า", "players", saved)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
