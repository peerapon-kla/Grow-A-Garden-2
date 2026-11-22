// Package api เปิด REST API ให้ frontend เรียกผ่าน Vite proxy (/api)
package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"growagarden/internal/catalog"
	"growagarden/internal/game"
)

const (
	cookieName = "gag_player"
	maxBody    = 8 << 10 // 8KB

	// จำกัดคำขอต่อ IP และต่อผู้เล่น: 25 ครั้ง/วินาที เก็บได้สูงสุด 50
	// (พอสำหรับ polling 1 วิ/ครั้ง + action) — ตรวจ IP ก่อนเพื่อกันการหมุนคุกกี้ใหม่
	ratePerSecond = 25
	rateBurst     = 50
)

// startedAt ใช้คำนวณ uptime ใน /api/health
var startedAt = time.Now()

// Server รวม dependency ที่ handler ต้องใช้
type Server struct {
	engine  *game.Engine
	limiter *rateLimiter
}

// New สร้าง API server
func New(engine *game.Engine) *Server {
	return &Server{
		engine:  engine,
		limiter: newRateLimiter(ratePerSecond, rateBurst),
	}
}

// Handler คืน http.Handler พร้อม middleware ทั้งหมด
// ลำดับ: recover → CORS → playerID → logging → rate limit → gzip → mux
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/catalog", s.handleCatalog)
	mux.HandleFunc("GET /api/bootstrap", s.handleBootstrap)
	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("POST /api/action", s.handleAction)
	mux.HandleFunc("POST /api/reset", s.handleReset)

	var handler http.Handler = mux
	handler = GzipMiddleware(handler)
	handler = s.withRateLimit(handler)
	handler = s.withLogging(handler)
	handler = s.withPlayerID(handler)
	handler = s.withCORS(handler)
	handler = s.withRecover(handler)
	return handler
}

// --- handlers ---

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"players":       s.engine.Count(),
		"time":          time.Now().Unix(),
		"version":       buildVersion(),
		"uptimeSeconds": int64(time.Since(startedAt).Seconds()),
	})
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, catalog.All())
}

func (s *Server) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	id := playerID(r)
	state, ok := s.engine.Snapshot(id)
	if !ok {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "เซิร์ฟเวอร์เต็ม — ลองใหม่ภายหลัง"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"player":    state,
		"plants":    catalog.All(),
		"groups":    catalog.Groups(),
		"upgrades":  game.Upgrades,
		"equipment": game.Equipment,
		"farmLayout": game.FarmLayout{
			Cols:            game.FarmCols,
			Rows:            game.FarmRows,
			Spacing:         game.PlotSpacing,
			PlotSize:        game.PlotSize,
			OriginX:         0,
			OriginZ:         0,
			SprinklerRadius: game.SprinklerRadius,
		},
		"config": map[string]any{
			"maxPlots":       game.MaxPlots,
			"startPlots":     game.StartPlots,
			"levelCap":       game.MaxLevel,
			"orderSlots":     game.OrderSlots,
			"questSlots":     game.QuestSlots,
			"orderTTL":       game.OrderTTL,
			"minSeedReserve": game.MinSeedReserve,
			"helpCooldown":   game.HelpCooldown,
		},
	})
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	state, ok := s.engine.Snapshot(playerID(r))
	if !ok {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "เซิร์ฟเวอร์เต็ม — ลองใหม่ภายหลัง"})
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (s *Server) handleAction(w http.ResponseWriter, r *http.Request) {
	var action game.Action
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&action); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "รูปแบบคำสั่งไม่ถูกต้อง"})
		return
	}
	result := s.engine.Do(playerID(r), action)
	if !result.Ok {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "เซิร์ฟเวอร์เต็ม — ลองใหม่ภายหลัง"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	result := s.engine.Reset(playerID(r))
	if !result.Ok {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "เซิร์ฟเวอร์เต็ม — ลองใหม่ภายหลัง"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// --- middleware ---

// withPlayerID อ่าน player id จากคุกกี้ ถ้ายังไม่มีจะออกคุกกี้ใหม่ให้
func (s *Server) withPlayerID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie(cookieName); err == nil && validID(cookie.Value) {
			r = r.WithContext(withPlayerIDContext(r.Context(), cookie.Value))
			next.ServeHTTP(w, r)
			return
		}

		id := newPlayerID()
		http.SetCookie(w, &http.Cookie{
			Name:     cookieName,
			Value:    id,
			Path:     "/",
			MaxAge:   60 * 60 * 24 * 365,
			HttpOnly: true,
			Secure:   requestIsHTTPS(r),
			SameSite: http.SameSiteLaxMode,
		})
		r = r.WithContext(withPlayerIDContext(r.Context(), id))
		next.ServeHTTP(w, r)
	})
}

// requestIsHTTPS ตรวจว่าคำขอเข้ามาทาง HTTPS หรือไม่
// (รองรับ reverse proxy ที่ส่ง X-Forwarded-Proto และบังคับผ่าน env GAG_COOKIE_SECURE=1)
func requestIsHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	if strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		return true
	}
	return os.Getenv("GAG_COOKIE_SECURE") == "1"
}

// allowedOrigins ค่าเริ่มต้นคือ Vite dev :5173 — เพิ่ม origin อื่นได้ด้วย env
// GAG_ALLOWED_ORIGINS="http://localhost:5180,http://127.0.0.1:5180" (คั่นด้วยจุลภาค)
func allowedOrigins() map[string]bool {
	allowed := map[string]bool{
		"http://localhost:5173": true,
		"http://127.0.0.1:5173": true,
	}
	for _, origin := range strings.Split(os.Getenv("GAG_ALLOWED_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			allowed[origin] = true
		}
	}
	return allowed
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	allowed := allowedOrigins()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// บอก cache ว่า response ต่างกันตาม Origin (กัน ACAO ผิดตัวจาก cache)
		w.Header().Add("Vary", "Origin")
		if origin := r.Header.Get("Origin"); allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// statusRecorder จำ status code ไว้ให้ log
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(body)
}

func (s *Server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		if rec.status == 0 {
			rec.status = http.StatusOK
		}
		slog.Info("http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func (s *Server) withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w}
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("panic ใน handler",
					"path", r.URL.Path,
					"panic", recovered,
					"stack", string(debug.Stack()),
				)
				// เขียน error ได้เฉพาะเมื่อยังไม่เริ่มส่ง response
				if rec.status == 0 {
					writeJSON(rec, http.StatusInternalServerError, map[string]string{"error": "เซิร์ฟเวอร์ขัดข้อง"})
				}
			}
		}()
		next.ServeHTTP(rec, r)
	})
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Warn("เขียน JSON ไม่สำเร็จ", "error", err)
	}
}

func newPlayerID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		// แทบไม่เกิดขึ้น — ใช้เวลา nanosecond ที่เป็นตัวเลขล้วนแทน (ต้องผ่าน validID)
		return strings.Repeat("0", 8) + time.Now().Format("150405000000000")
	}
	return hex.EncodeToString(buf)
}

func validID(id string) bool {
	if len(id) < 8 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

// buildVersion อ่านเวอร์ชันจาก build info (กำหนดตอน build ด้วย -ldflags "-X main.version=...")
// ถ้าไม่มีจะคืน "dev"
func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "dev"
	}
	return info.Main.Version
}
