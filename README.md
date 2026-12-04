# 🌱 สวนครัวของฉัน

เกมทำสวน **3D เดินได้** ปลูกพืชสวนครัวจากเมล็ด เช่น ผักบุ้ง กะเพรา พริก และถั่วฝักยาว เก็บเกี่ยว
ขายในตลาดที่ราคาเปลี่ยนทุกวินาที ส่งออเดอร์ให้ลูกค้า รับกลายพันธุ์ทองคำ/ยักษ์
ซื้อบัวรดน้ำและสปริงเกอร์ แล้วอัปเกรดสวนให้โตขึ้น

เกมเคยเป็นไฟล์ HTML เดียว (เก็บไว้ที่ `legacy/index.html`) ตอนนี้แยกเป็น
**Go backend** (เจ้าของ state + บันทึกเกม) และ **Svelte + TypeScript + three.js frontend**

---

## ✨ ฟีเจอร์

| ระบบ | รายละเอียด |
|---|---|
| 🌱 เมล็ดพันธุ์ 40 ชนิด | 5 หมวด (ผักใบ / สมุนไพร / ผักผล / ผักหัว / ไม้เลื้อย) ปลดล็อกตามเลเวล 1–10 |
| 🌍 สวน 3D เดินได้ | มุมมองบุคคลที่สาม กล้อง Orbit เดินด้วย WASD/ลูกศร หรือ joystick บนมือถือ |
| 🏪 ตลาด 6 แผง | ร้านเมล็ดพันธุ์ / อุปกรณ์ / แผงผลผลิต / ออเดอร์ / ภารกิจ / อัปเกรด — เดินไปใกล้แล้วกด E หรือแตะ |
| 💧 วงจรการเติบโต | 3 เฟส (เมล็ด → ต้นกล้า → โตเต็มที่) ต้องรดน้ำซ้ำเมื่อข้ามเฟส |
| 🚿 อุปกรณ์ | บัวรดน้ำฟรีติดตัวตั้งแต่เริ่ม, สปริงเกอร์ 320 💰 สูงสุด 6 ตัว รัศมี 4.2 ม. |
| 💦 สปริงเกอร์อัตโนมัติ | วางในสวนแล้วรดน้ำแปลงรอบข้างทุกวินาที (รวมตอนออฟไลน์) เก็บคืนได้ |
| 📈 ตลาดมีชีวิต | ราคาแต่ละชนิดแกว่งแบบ mean-reversion, ขายมากราคาตกชั่วคราว |
| 📋 ออเดอร์ลูกค้า | 3 ช่อง หมุนเวียน มีเวลาหมดอายุ ให้โบนัสสูงกว่าตลาด + XP |
| ✨ กลายพันธุ์ | ทองคำ (มูลค่า ×3) และยักษ์ (มูลค่า ×2, ผลผลิต ×2) |
| 🏆 เลเวล & ภารกิจ | XP จากการเก็บเกี่ยว/ออเดอร์, ภารกิจ 3 อย่างพร้อมรางวัล |
| 🛠️ อัปเกรด | ปุ๋ยเร่งโต, ใบอนุญาตตลาด, ต่อรองเมล็ดพันธุ์ + ขยายแปลงถึง 30 แปลง |
| 📦 โกดัง | เก็บผลผลิตไว้ส่งออเดอร์ หรือเปิดขายอัตโนมัติเมื่อเก็บเกี่ยว |
| 💾 บันทึกอัตโนมัติ | เซิร์ฟเวอร์บันทึกทุก ~8 วินาที + ตอนปิดระบบ, โตต่อได้แม้ออฟไลน์ (สูงสุด 4 ชม.) |
| 📱 Responsive | HUD/จอยสติ๊ก/แผงร้านรองรับมือถือ 390px ถึงเดสก์ท็อป |

---

## 🎮 วิธีเล่นและปุ่มควบคุม

### เดสก์ท็อป

| ปุ่ม | การทำงาน |
|---|---|
| `W` `A` `S` `D` หรือปุ่มลูกศร | เดินสัมพัทธ์กับกล้อง |
| ลากเมาส์ | หมุนกล้องรอบตัวละคร |
| ล้อเมาส์ | ซูมเข้า–ออก |
| `E` | โต้ตอบสิ่งที่อยู่ใกล้ (แปลงผัก / แผงร้าน / เก็บสปริงเกอร์) |
| `Esc` | ปิดแผงร้าน / ยกเลิกโหมดวางสปริงเกอร์ |

### มือถือ

- ลาก **จอยสติ๊กซ้าย** เพื่อเดิน
- ลากครึ่งขวาของจอเพื่อหมุนกล้อง
- **แตะ** แปลงหรือแผงร้านเพื่อโต้ตอบ (ต้องเดินเข้าไปใกล้ก่อน)

### เริ่มต้นครั้งแรก

1. **บัวรดน้ำมีติดตัวฟรีตั้งแต่เริ่ม** — รดน้ำได้ทันที ไม่ต้องซื้อ
2. ไปที่ **ร้านเมล็ดพันธุ์** เลือกเมล็ดที่ต้องการ (เริ่มเกมมี 120 💰)
3. เดินกลับเข้าแปลง เลือกเมล็ดในแถบเครื่องมือ แล้วกด `E`/แตะแปลงว่างเพื่อปลูก
4. เลือกเครื่องมือ 💧 รดน้ำ เมื่อพืชข้ามเฟสต้องรดน้ำใหม่
5. เลือกเครื่องมือ 🧺 เก็บเกี่ยว แล้วนำไปขายที่ **แผงขายผลผลิต** หรือเก็บไว้ส่งออเดอร์
6. ซื้อ **สปริงเกอร์ 320 💰** เพื่อให้สวนรดน้ำเองอัตโนมัติ
7. ถ้าเงินหมดและไม่มีพืช/ผลผลิตเหลือ กด **🌱 ขอเมล็ดฟรี** บนแถบเครื่องมือ (คูลดาวน์ 5 นาที)

> ระยะเอื้อม: แปลง ≤ 2.8 ม. · แผงร้าน ≤ 3.6 ม. · เก็บสปริงเกอร์ ≤ 2.2 ม.

### กติกาสำคัญ

1. พืชโตเฉพาะเมื่อ `watered = true` และจะรีเซ็ตน้ำเมื่อข้ามเฟส
2. เก็บเกี่ยวแล้วผลผลิตเข้า **โกดัง** (หรือขายทันทีถ้าเปิดขายอัตโนมัติ)
3. ราคาขาย = `sell × ตัวคูณตลาด × โบนัสอัปเกรด × ตัวคูณกลายพันธุ์`
4. การขายจำนวนมากกดราคาตลาดลงชั่วคราว (`0.992^units` ต่อหน่วย)
5. ออเดอร์จ่าย `sell/หน่วย × จำนวน × 1.75` + โบนัสเลเวล และให้ XP
6. สปริงเกอร์วางได้ในเขตรั้ว ไม่ทับแปลง ห่างกัน ≥ 1.6 ม. และมีได้สูงสุด 6 ตัว

สูตรทั้งหมดอยู่ใน `backend/internal/game/config.go`, `orders.go` และ `equipment.go`
ปรับสมดุลได้โดยไม่ต้องแตะ UI

พืชจากเซฟเดิมยังรดน้ำ เก็บเกี่ยว ขาย และส่งออเดอร์ที่ยังมีอยู่ได้ พืชที่เลิกขายแล้วมีฟิลด์ `retired` ในรายการพืช

---

## 🧱 เทคโนโลยี

- **Backend:** Go 1.24+ ใช้ standard library ล้วน (ไม่มี dependency)
- **Frontend:** Svelte 5 (runes) + TypeScript + Vite + CSS (ไม่ใช้ Tailwind แล้ว)
- **3D:** three.js `^0.186.1` (dependency ภายนอกตัวเดียว)
- **Tooling:** Node.js 20+ (สคริปต์ dev/build/check เขียนด้วย JavaScript)
- **Storage:** ไฟล์ JSON ต่อผู้เล่นใน `backend/data/saves/`

---

## 📁 โครงสร้าง

```
.
├── backend/
│   ├── cmd/server/main.go           # entrypoint: HTTP + game loop + autosave
│   ├── internal/
│   │   ├── catalog/catalog.go       # รายการเมล็ดพันธุ์และพืชจากเซฟเดิม
│   │   ├── game/
│   │   │   ├── types.go             # Player / Plot / Order / Quest / State / Sprinkler
│   │   │   ├── config.go            # สูตรราคา, XP, อัปเกรด, ตัวคูณตลาด
│   │   │   ├── engine.go            # tick, advance, sprinklerWater, snapshot, persistence
│   │   │   ├── equipment.go         # อุปกรณ์ + กฎการวางสปริงเกอร์
│   │   │   ├── actions.go           # ตรวจสอบ + ดำเนินการทุก action
│   │   │   ├── orders.go            # สุ่ม/หมดอายุออเดอร์ลูกค้า
│   │   │   └── quests.go            # สุ่ม/อัปเดตภารกิจ
│   │   ├── api/                     # REST handlers + middleware (cookie, CORS, log)
│   │   └── store/                   # อ่าน/เขียน JSON แบบ atomic
│   └── data/saves/                  # ไฟล์ save (ไม่ commit)
├── frontend/
│   ├── src/
│   │   ├── App.svelte               # shell 3D + boot + polling
│   │   ├── main.ts
│   │   ├── lib/
│   │   │   ├── game.svelte.ts       # store กลาง (Svelte 5 runes) + API calls
│   │   │   ├── api.ts, types.ts, format.ts
│   │   │   ├── stationMeta.ts       # ข้อมูลแผงร้าน 6 จุด
│   │   │   ├── scene/               # world, player, controls, collision, layout,
│   │   │   │                        # crops, interaction, stations, sprinklerPlacement
│   │   │   └── components/          # TopBar, Hotbar, Scene3D, StationPanel, HelpModal,
│   │   │                            # Shop/Inventory/Orders/Quests/Upgrades/Equipment,
│   │   │                            # TutorialTracker, ToastStack
│   │   └── styles/                  # tokens.css, layout.css, scene.css, ui.css
│   ├── index.html
│   └── vite.config.ts               # proxy /api → :8080 + แยก vendor chunk ของ three
├── scripts/                         # dev.mjs, build.mjs, start.mjs, check.mjs (JS)
├── legacy/index.html                # เกมเวอร์ชันเดิม (ไฟล์เดียว) เก็บไว้อ้างอิง
└── AGENTS.md
```

---

## 🚀 เริ่มใช้งาน

```bash
npm run setup     # ติดตั้ง dependency ของ frontend (ครั้งแรกเท่านั้น)
npm run dev       # เปิด backend :8080 + frontend :5173 พร้อมกัน
```

เปิด **http://localhost:5173** แล้วเล่นได้เลย

- ต้องมี **Go 1.24+** และ **Node.js 20+**
- ถ้าพอร์ตชน ระบบจะหยุดพร้อมแจ้ง error (ไม่ได้เปลี่ยนพอร์ตให้อัตโนมัติ)
- ถ้าพอร์ต 8080 ถูกใช้อยู่ ใช้ `PORT=8090 npm run dev` (สคริปต์จะตั้ง proxy ให้ตรงกัน)
- ถ้าพอร์ต 5173 ถูกใช้อยู่ (เช่นมีโปรเจกต์อื่นเปิด dev อยู่) ใช้ `FRONTEND_PORT=5180 npm run dev`
  แล้วเปิด **http://localhost:5180** แทน
- ไม่มี live reload ฝั่ง backend — แก้ Go แล้วต้องรีสตาร์ท (Ctrl+C แล้ว `npm run dev` ใหม่)

### รันแยกโปรเซส

```bash
npm run dev:backend    # Go API → http://localhost:8080
npm run dev:frontend   # Vite   → http://localhost:5173 (proxy /api ไป backend)
```

### ตรวจคุณภาพ / ทดสอบ

```bash
npm run check      # svelte-check + go vet + go test
```

### Build & รันโปรดักชัน (พอร์ตเดียว)

```bash
npm run build      # → dist/public (เว็บ) + dist/growagarden (binary)
npm start          # Go เสิร์ฟทั้ง API และไฟล์เว็บที่ http://localhost:8080
PORT=8090 npm start  # ถ้าพอร์ต 8080 ถูกใช้อยู่
```

> `npm run build` แยก three.js เป็น vendor chunk เพื่อให้ตัวเกมโหลดเร็วและ cache ได้นาน
> (เตือนขนาด chunk ถูกตั้งเพดาน 800 kB เพราะ three.js เองมีขนาดใหญ่)

### Docker (image เดียว)

```bash
docker build -t grow-a-garden-2 .
docker run -p 8080:8080 -v gag-data:/data grow-a-garden-2
```

- image ทำงานด้วย user `gag` (ไม่ใช่ root) และมี HEALTHCHECK เรียก `/api/health`
- ข้อมูลเกมเก็บที่ volume `/data` (`DATA_DIR=/data`) — ลบ volume = รีเซ็ตทุกคน
- ต้องมี `frontend/package-lock.json` ใน repo (มีอยู่แล้ว) เพื่อให้ `npm ci` ทำงาน

### CI

`.github/workflows/ci.yml` รัน 2 งาน: `go vet` + `go test -race` และ
svelte-check + build frontend ทุกครั้งที่ push/PR

---

## ⚙️ Environment variables (backend)

| ตัวแปร | ค่าเริ่มต้น | ความหมาย |
|---|---|---|
| `PORT` | `8080` | พอร์ตของ HTTP API |
| `DATA_DIR` | `data/saves` (เทียบกับ cwd) | โฟลเดอร์เก็บไฟล์ save |
| `STATIC_DIR` | – | ถ้ากำหนด จะเสิร์ฟไฟล์ frontend จากโฟลเดอร์นี้ด้วย (บีบอัด gzip อัตโนมัติ) |
| `GAG_COOKIE_SECURE` | – | ตั้ง `1` เพื่อบังคับคุกกี้ `Secure` เมื่อรันหลัง reverse proxy ที่ไม่ส่ง `X-Forwarded-Proto` |

ตัวอย่าง: `PORT=9090 DATA_DIR=./saves go run ./cmd/server`

> คุกกี้ `gag_player` จะมี `Secure` อัตโนมัติเมื่อคำขอมาแบบ HTTPS
> (ตรวจจาก TLS หรือ `X-Forwarded-Proto: https`)

---

## 🔌 REST API

| Method | Path | รายละเอียด |
|---|---|---|
| `GET` | `/api/health` | สถานะเซิร์ฟเวอร์: `ok`, `players`, `version`, `uptimeSeconds`, `time` |
| `GET` | `/api/catalog` | รายการพืชทั้งหมด |
| `GET` | `/api/bootstrap` | state ผู้เล่น + catalog + upgrades + equipment + farmLayout + config |
| `GET` | `/api/state` | snapshot ล่าสุด (frontend poll ทุก 1 วินาที) |
| `POST` | `/api/action` | กระทำหนึ่งอย่าง คืน `{ ok, state, events }` |
| `POST` | `/api/reset` | เริ่มสวนใหม่ (ใช้โดยปุ่มรีเซ็ตในเกม) |

ทุก response ถูกบีบอัด gzip เมื่อ client ส่ง `Accept-Encoding: gzip`
(ทั้ง JSON และไฟล์ static) และถูกจำกัดอัตรา **25 คำขอ/วินาที ต่อผู้เล่น**
(เก็บได้สูงสุด 50) — เกินแล้วได้ `429` พร้อม header `Retry-After`

`/api/action` รับ body เช่น:

```json
{ "type": "plant", "plot": 0, "plantId": "tomato" }
{ "type": "place_sprinkler", "x": -4.8, "z": 0 }
```

ชนิดที่รองรับ: `plant`, `water`, `water_all`, `harvest`, `clear`, `sell`, `sell_all`,
`fulfill_order`, `decline_order`, `buy_upgrade`, `unlock_plot`, `claim_quest`,
`set_auto_sell`, `buy_equipment`, `place_sprinkler`, `pickup_sprinkler`

ผู้เล่นถูกระบุด้วยคุกกี้ `gag_player` (HttpOnly, อายุ 1 ปี) ที่ออกให้อัตโนมัติ
ข้อผิดพลาดเชิงกติกา (เหรียญไม่พอ, วางสปริงเกอร์ผิดกฎ ฯลฯ) ตอบ `200`
พร้อม `events[].kind = "error"`

---

## 💾 ข้อมูลเกม

- Save อยู่ที่ `backend/data/saves/<player-id>.json` (เขียนแบบ atomic: temp → rename)
- ผู้เล่นใหม่เริ่มด้วย 120 เหรียญ, 8 แปลง, ภารกิจ 3 อย่าง, ออเดอร์ 3 ราย
  และ **ยังไม่มีบัวรดน้ำ/สปริงเกอร์**
- ปิดเซิร์ฟเวอร์ด้วย Ctrl+C จะบันทึกทันที; ตอนเปิดใหม่จะเดินเวลาให้สูงสุด 4 ชั่วโมง
  (สปริงเกอร์ที่วางไว้จะรดน้ำต่อระหว่างออฟไลน์)
- ลบไฟล์ save = รีเซ็ตผู้เล่นคนนั้น

---

## 🧪 Debug hook (เฉพาะ dev)

ในโหมด dev มี `window.__gagScene3D` สำหรับ QA/automation เช่น
`teleport(x, z)`, `debugFrames(n)`, `interactPlot(i)`, `openStation(id)`,
`projectGround(x, z)`, `debugPlacementHint()`, `debugState()`
— hook นี้ไม่ถูก build เข้า production
