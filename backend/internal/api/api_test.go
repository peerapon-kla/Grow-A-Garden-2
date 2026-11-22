// ปรีเดกซ์ 2: integration test ของ REST API ทุก middleware (cookie, CORS, body limit)
// รันด้วย httptest โดยไม่ต้องแตะดิสก์ (engine ใช้ save ในหน่วยความจำ)
package api

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"growagarden/internal/game"
)

func newTestServer() http.Handler {
	return New(game.New(nil)).Handler()
}

func testRequest(t *testing.T, h http.Handler, method, path, body string, headers http.Header) *http.Response {
	t.Helper()
	var reader *bytes.Reader
	if body != "" {
		reader = bytes.NewReader([]byte(body))
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if headers != nil {
		for k, vs := range headers {
			for _, v := range vs {
				req.Header.Add(k, v)
			}
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result()
}

// forwardCookie สกัดคุกกี้ gag_player ออกจาก response เพื่อส่งต่อใน request ถัดไป
func forwardCookie(t *testing.T, resp *http.Response) http.Header {
	t.Helper()
	header := http.Header{}
	c := resp.Header.Get("Set-Cookie")
	if c != "" {
		header.Add("Cookie", c)
	}
	return header
}

func TestHealthOK(t *testing.T) {
	resp := testRequest(t, newTestServer(), http.MethodGet, "/api/health", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health = %d, ต้องการ 200", resp.StatusCode)
	}
}

func TestStateIssuesCookie(t *testing.T) {
	h := newTestServer()
	resp := testRequest(t, h, http.MethodGet, "/api/state", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("state = %d, ต้องการ 200", resp.StatusCode)
	}

	var found *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == cookieName {
			found = c
		}
	}
	if found == nil {
		t.Fatalf("ควรออกคุกกี้ %s", cookieName)
	}
	if !found.HttpOnly {
		t.Fatalf("คุกกี้ต้องเป็น HttpOnly")
	}
	if found.SameSite != http.SameSiteLaxMode {
		t.Fatalf("SameSite = %v, ต้องการ Lax", found.SameSite)
	}
}

func TestRepeatedRequestKeepsSamePlayer(t *testing.T) {
	h := newTestServer()
	first := testRequest(t, h, http.MethodGet, "/api/state", "", nil)
	hdr := forwardCookie(t, first)
	second := testRequest(t, h, http.MethodGet, "/api/state", "", hdr)

	var s1, s2 struct {
		PlayerID string `json:"playerId"`
	}
	if err := json.NewDecoder(first.Body).Decode(&s1); err != nil {
		t.Fatalf("อ่าน state แรกไม่ได้: %v", err)
	}
	if err := json.NewDecoder(second.Body).Decode(&s2); err != nil {
		t.Fatalf("อ่าน state สองไม่ได้: %v", err)
	}
	if s1.PlayerID == "" || s1.PlayerID != s2.PlayerID {
		t.Fatalf("playerId ต้องเริ่มเดิมเมื่อส่งคุกกี้เดิม (แรก=%q ซ้ำ=%q)", s1.PlayerID, s2.PlayerID)
	}
}

func TestBootstrapHasAllSections(t *testing.T) {
	h := newTestServer()
	hdr := forwardCookie(t, testRequest(t, h, http.MethodGet, "/api/state", "", nil))
	resp := testRequest(t, h, http.MethodGet, "/api/bootstrap", "", hdr)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bootstrap = %d, ต้องการ 200", resp.StatusCode)
	}
	var doc map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		t.Fatalf("bootstrap ต้องเป็น JSON: %v", err)
	}
	for _, key := range []string{"player", "plants", "groups", "upgrades", "equipment", "farmLayout", "config"} {
		if _, ok := doc[key]; !ok {
			t.Fatalf("bootstrap ต้องมี key %q ทั้งหมด: %v", key, doc)
		}
	}
}

func TestActionPlantOK(t *testing.T) {
	h := newTestServer()
	hdr := forwardCookie(t, testRequest(t, h, http.MethodGet, "/api/state", "", nil))
	resp := testRequest(t, h, http.MethodPost, "/api/action", `{"type":"plant","plot":0,"plantId":"morning_glory"}`, hdr)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("action = %d, ต้องการ 200", resp.StatusCode)
	}
	var doc struct {
		OK    bool `json:"ok"`
		State struct {
			Coins int `json:"coins"`
			Plots []struct {
				PlantID string `json:"plantId"`
			} `json:"plots"`
		} `json:"state"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		t.Fatalf("action ต้องเป็น JSON: %v", err)
	}
	if !doc.OK {
		t.Fatalf("plant ที่ถูกต้องต้อง ok = true")
	}
	if doc.State.Plots[0].PlantID != "morning_glory" {
		t.Fatalf("แปลง 0 ต้องมีพืชปลูกแล้ว: %+v", doc.State.Plots[0])
	}
	if doc.State.Coins != game.StartCoins-10 {
		t.Fatalf("เหรียญหลังปลูก = %d, ต้องการ %d", doc.State.Coins, game.StartCoins-10)
	}
}

func TestActionRejectsUnknownField(t *testing.T) {
	h := newTestServer()
	hdr := forwardCookie(t, testRequest(t, h, http.MethodGet, "/api/state", "", nil))
	resp := testRequest(t, h, http.MethodPost, "/api/action", `{"type":"plant","plot":0,"plantId":"morning_glory","haxx":"1"}`, hdr)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("field แปลกต้องได้ 400, ได้ %d", resp.StatusCode)
	}
}

func TestActionRejectsOversizeBody(t *testing.T) {
	h := newTestServer()
	hdr := forwardCookie(t, testRequest(t, h, http.MethodGet, "/api/state", "", nil))
	big := `{"type":"plant","plot":0,"pad":"` + strings.Repeat("a", 8<<10+1024) + `"}`
	resp := testRequest(t, h, http.MethodPost, "/api/action", big, hdr)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("body เลยแรงเพ้ 8KB ต้องได้ 400, ได้ %d", resp.StatusCode)
	}
}

func TestActionRejectsBadJSON(t *testing.T) {
	h := newTestServer()
	hdr := forwardCookie(t, testRequest(t, h, http.MethodGet, "/api/state", "", nil))
	resp := testRequest(t, h, http.MethodPost, "/api/action", `{not json`, hdr)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("JSON เสียต้องได้ 400, ได้ %d", resp.StatusCode)
	}
}

func TestResetRestoresInitialCoins(t *testing.T) {
	h := newTestServer()
	hdr := forwardCookie(t, testRequest(t, h, http.MethodGet, "/api/state", "", nil))
	testRequest(t, h, http.MethodPost, "/api/action", `{"type":"plant","plot":0,"plantId":"morning_glory"}`, hdr)
	resp := testRequest(t, h, http.MethodPost, "/api/reset", "", hdr)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("reset = %d, ต้องการ 200", resp.StatusCode)
	}
	var doc struct {
		State struct {
			Coins int `json:"coins"`
		} `json:"state"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	if doc.State.Coins != game.StartCoins {
		t.Fatalf("เหรียญหลังรีเซ็ต = %d, ต้องกัน %d", doc.State.Coins, game.StartCoins)
	}
}

func TestCORSPreflightAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/api/action", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	resp := rec.Result()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight = %d, ต้องการ 204", resp.StatusCode)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("Access-Control-Allow-Origin = %q", got)
	}
	if got := resp.Header.Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("Access-Control-Allow-Credentials = %q", got)
	}
}

func TestCORSPreflightDisallowedOrigin(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/api/action", nil)
	req.Header.Set("Origin", "http://evil.example")
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	resp := rec.Result()
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("origin ที่ไม่อนุญาตต้องไม่มี Access-Control-Allow-Origin header, ได้ %q", got)
	}
}

// --- Phase 4: health/gzip/rate limit/cookie Secure ---

func TestHealthHasVersionAndUptime(t *testing.T) {
	resp := testRequest(t, newTestServer(), http.MethodGet, "/api/health", "", nil)
	var body struct {
		OK            bool   `json:"ok"`
		Version       string `json:"version"`
		UptimeSeconds int64  `json:"uptimeSeconds"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("อ่าน health ไม่ได้: %v", err)
	}
	if !body.OK {
		t.Fatalf("health.ok ต้องเป็น true")
	}
	if body.Version == "" {
		t.Fatalf("health.version ต้องไม่ว่าง (build info)")
	}
	if body.UptimeSeconds < 0 {
		t.Fatalf("health.uptimeSeconds ต้อง >= 0, ได้ %d", body.UptimeSeconds)
	}
}

func TestGzipCompressesJSON(t *testing.T) {
	headers := http.Header{"Accept-Encoding": {"gzip, deflate"}}
	resp := testRequest(t, newTestServer(), http.MethodGet, "/api/catalog", "", headers)
	if got := resp.Header.Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, ต้องการ gzip", got)
	}
	if !strings.Contains(strings.Join(resp.Header.Values("Vary"), ","), "Accept-Encoding") {
		t.Fatalf("ควรมี Vary: Accept-Encoding")
	}
	reader, err := gzip.NewReader(resp.Body)
	if err != nil {
		t.Fatalf("เปิด gzip body ไม่ได้: %v", err)
	}
	var plants []map[string]any
	if err := json.NewDecoder(reader).Decode(&plants); err != nil {
		t.Fatalf("ถอด gzip JSON ไม่ได้: %v", err)
	}
	if len(plants) == 0 {
		t.Fatalf("catalog ต้องมีพืชอย่างน้อยหนึ่งชนิด")
	}
}

func TestGzipSkippedWithoutAcceptEncoding(t *testing.T) {
	resp := testRequest(t, newTestServer(), http.MethodGet, "/api/health", "", nil)
	if got := resp.Header.Get("Content-Encoding"); got != "" {
		t.Fatalf("ไม่ควรบีบอัดเมื่อ client ไม่ได้ขอก, ได้ %q", got)
	}
}

func TestRateLimitRejectsBurst(t *testing.T) {
	h := newTestServer()
	first := testRequest(t, h, http.MethodGet, "/api/state", "", nil)
	hdr := forwardCookie(t, first)

	limited := false
	for i := 0; i < 80; i += 1 {
		resp := testRequest(t, h, http.MethodGet, "/api/state", "", hdr)
		if resp.StatusCode == http.StatusTooManyRequests {
			if got := resp.Header.Get("Retry-After"); got == "" {
				t.Fatalf("429 ต้องมี Retry-After")
			}
			limited = true
			break
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("คำขอปกติต้องได้ 200, ได้ %d", resp.StatusCode)
		}
	}
	if !limited {
		t.Fatalf("ยิงรัว 80 ครั้งควรโดนจำกัดอัตรา (429)")
	}
}

// TestRateLimitNoCookieCannotBypassByRotatingID ตรวจว่าการไม่ส่งคุกกี้ (จึงได้ id ใหม่ทุกครั้ง)
// ไม่สามารถหลบ rate limit ได้ เพราะเราจำกัดที่ IP ก่อน
func TestRateLimitNoCookieCannotBypassByRotatingID(t *testing.T) {
	h := newTestServer()
	limited := false
	for i := 0; i < 80; i++ {
		resp := testRequest(t, h, http.MethodGet, "/api/state", "", nil)
		if resp.StatusCode == http.StatusTooManyRequests {
			if got := resp.Header.Get("Retry-After"); got == "" {
				t.Fatalf("429 ต้องมี Retry-After")
			}
			limited = true
			break
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("คำขอปกติต้องได้ 200, ได้ %d", resp.StatusCode)
		}
	}
	if !limited {
		t.Fatalf("การหมุน player id ใหม่ไม่ควรหลบ rate limit ต่อ IP")
	}
}

func TestCookieNotSecureOverHTTP(t *testing.T) {
	resp := testRequest(t, newTestServer(), http.MethodGet, "/api/state", "", nil)
	for _, c := range resp.Cookies() {
		if c.Name == cookieName && c.Secure {
			t.Fatalf("คุกกี้ไม่ควรมี Secure เมื่อเป็น HTTP ธรรมดา")
		}
	}
}

func TestCookieSecureBehindProxy(t *testing.T) {
	headers := http.Header{"X-Forwarded-Proto": {"https"}}
	resp := testRequest(t, newTestServer(), http.MethodGet, "/api/state", "", headers)
	var found *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == cookieName {
			found = c
		}
	}
	if found == nil {
		t.Fatalf("ควรออกคุกกี้ %s", cookieName)
	}
	if !found.Secure {
		t.Fatalf("คุกกี้ต้องมี Secure เมื่อคำขอมาจาก HTTPS (X-Forwarded-Proto)")
	}
}
