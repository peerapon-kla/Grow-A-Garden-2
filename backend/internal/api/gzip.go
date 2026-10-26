package api

import (
	"compress/gzip"
	"net/http"
	"strings"
)

// GzipMiddleware บีบอัด response เมื่อ client รองรับ gzip
// ใช้ร่วมกับทั้ง API (JSON) และไฟล์ static ที่ build แล้ว (JS/CSS/HTML)
func GzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// ไม่บีบอัดเมื่อ client ไม่รับ, เป็น HEAD (ไม่มี body) หรือขอช่วงไฟล์ (Range)
		if !acceptsGzip(r) || r.Method == http.MethodHead || r.Header.Get("Range") != "" {
			next.ServeHTTP(w, r)
			return
		}
		gw := &gzipResponseWriter{ResponseWriter: w}
		defer func() {
			if err := gw.Close(); err != nil {
				// เขียนไม่ครบเพราะ client ตัดการเชื่อมต่อ — ไม่ใช่ปัญหาของเซิร์ฟเวอร์
				_ = err
			}
		}()
		next.ServeHTTP(gw, r)
	})
}

func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name := strings.TrimSpace(strings.SplitN(part, ";", 2)[0])
		if name == "gzip" {
			return true
		}
	}
	return false
}

// gzipResponseWriter ตัดสินใจบีบอัดตอน WriteHeader
// (ต้องดู status + Content-Encoding ที่ handler ตั้งไว้ก่อน)
type gzipResponseWriter struct {
	http.ResponseWriter
	writer   *gzip.Writer
	started  bool
	compress bool
}

func (w *gzipResponseWriter) WriteHeader(status int) {
	if w.started {
		return
	}
	w.started = true
	switch {
	case status < 200, status == http.StatusNoContent, status == http.StatusNotModified:
		w.compress = false
	case w.Header().Get("Content-Encoding") != "":
		w.compress = false
	default:
		w.compress = true
	}
	if w.compress {
		header := w.Header()
		header.Del("Content-Length")
		header.Set("Content-Encoding", "gzip")
		header.Add("Vary", "Accept-Encoding")
		w.writer = gzip.NewWriter(w.ResponseWriter)
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *gzipResponseWriter) Write(body []byte) (int, error) {
	if !w.started {
		w.WriteHeader(http.StatusOK)
	}
	if w.compress {
		return w.writer.Write(body)
	}
	return w.ResponseWriter.Write(body)
}

// Close ปิด gzip stream (flush ส่วนที่ค้าง)
func (w *gzipResponseWriter) Close() error {
	if w.writer != nil {
		return w.writer.Close()
	}
	return nil
}
