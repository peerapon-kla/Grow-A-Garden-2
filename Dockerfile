# Grow A Garden 2 — image เดียว เสิร์ฟ API + ไฟล์เว็บที่ build แล้ว (Go stdlib เท่านั้น)
# ใช้งาน:
#   docker build -t grow-a-garden-2 .
#   docker run -p 8080:8080 -v gag-data:/data grow-a-garden-2
#   → เปิด http://localhost:8080

# ---------- ขั้นที่ 1: build frontend ----------
FROM node:24-alpine AS web
WORKDIR /app
# ติดตั้ง dependency แยกชั้นเพื่อใช้ cache เมื่อ package ไม่เปลี่ยน
COPY frontend/package.json frontend/package-lock.json ./frontend/
RUN cd frontend && npm ci
COPY frontend ./frontend
RUN cd frontend && npm run build

# ---------- ขั้นที่ 2: build backend ----------
FROM golang:1.24-alpine AS server
WORKDIR /src
COPY backend/go.mod ./
COPY backend ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/growagarden ./cmd/server

# ---------- ขั้นที่ 3: runtime ----------
FROM alpine:3.20
RUN apk add --no-cache ca-certificates \
    && addgroup -S gag && adduser -S -G gag gag \
    && mkdir -p /data && chown gag:gag /data
WORKDIR /app

COPY --from=server /out/growagarden /app/growagarden
COPY --from=web /app/frontend/dist /app/public

ENV PORT=8080 \
    STATIC_DIR=/app/public \
    DATA_DIR=/data

EXPOSE 8080
VOLUME ["/data"]
USER gag

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/api/health || exit 1

ENTRYPOINT ["/app/growagarden"]
