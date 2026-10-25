// Package api เปิด REST API ให้ frontend เรียกผ่าน Vite proxy (/api)
package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"growagarden/internal/catalog"
	"growagarden/internal/game"
)

const (
	cookieName = "gag_player"
	maxBody    = 8 << 10 // 8KB
)

// Server รวม dependency ที่ handler ต้องใช้
type Server struct {
	engine *game.Engine
}

// New สร้าง API server
func New(engine *game.Engine) *Server {
	return &Server{engine: engine}
}

// Handler คืน http.Handler พร้อม middleware ทั้งหมด
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/catalog", s.handleCatalog)
	mux.HandleFunc("GET /api/bootstrap", s.handleBootstrap)
	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("POST /api/action", s.handleAction)
	mux.HandleFunc("POST /api/reset", s.handleReset)

	return s.withRecover(s.withCORS(s.withPlayerID(s.withLogging(mux))))
}

// --- handlers ---

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"players": s.engine.Count(),
		"time":    time.Now().Unix(),
	})
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, catalog.All())
}

func (s *Server) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	id := playerID(r)
	state, _ := s.engine.Snapshot(id)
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
			"maxPlots":   game.MaxPlots,
			"startPlots": game.StartPlots,
			"levelCap":   game.MaxLevel,
			"orderSlots": game.OrderSlots,
			"questSlots": game.QuestSlots,
			"orderTTL":   game.OrderTTL,
		},
	})
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	state, _ := s.engine.Snapshot(playerID(r))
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
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	result := s.engine.Reset(playerID(r))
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
			SameSite: http.SameSiteLaxMode,
		})
		r = r.WithContext(withPlayerIDContext(r.Context(), id))
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	allowed := map[string]bool{
		"http://localhost:5173": true,
		"http://127.0.0.1:5173": true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

func (s *Server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

func (s *Server) withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "เซิร์ฟเวอร์ขัดข้อง"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("เขียน JSON ไม่สำเร็จ: %v", err)
	}
}

func newPlayerID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		// แทบไม่เกิดขึ้น — ถ้าเกิดขึ้นให้ใช้เวลานับ nanoseconds แทน
		return strings.Repeat("0", 8) + time.Now().Format("150405.000000000")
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
