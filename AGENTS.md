# AGENTS.md — Grow A Garden 2

## ภาพรวมโปรเจกต์

เกมจำลองการทำสวนแบบ **3D เดินได้** (multiplayer-ready): เดินสำรวจสวน ปลูกพืช
เก็บเกี่ยว ขายในตลาดที่ราคาแกว่ง ส่งออเดอร์ให้ลูกค้า ซื้ออุปกรณ์ อัปเกรดสวน และไต่เลเวล
ผู้เล่นและผู้ใช้ทั้งหมดเป็นภาษาไทย — **UI, คอมเมนต์, ข้อความ toast, log ต้องเป็นภาษาไทย**
(identifier ในโค้ดเป็นภาษาอังกฤษได้)

เดิมเกมเป็นไฟล์ `index.html` เดียว เก็บไว้ที่ `legacy/index.html` เพื่ออ้างอิงเท่านั้น
**ห้ามแก้ `legacy/`** — โค้ดที่ใช้งานจริงคือ `backend/` + `frontend/`

## เทคโนโลยี (ตกลงแล้ว ห้ามเปลี่ยนโดยไม่ถาม)

- **Backend:** Go (standard library ล้วน) — ไม่มี dependency, ไม่มี framework, ไม่มี ORM
- **Frontend:** Svelte 5 (runes) + TypeScript + Vite
- **3D renderer:** `three` (three.js) **รุ่น ^0.186.1** — dependency ภายนอกเพียงตัวเดียว
  ที่อนุญาต เพิ่ม library 3D/ฟิสิกส์/animation อื่นไม่ได้
- **CSS:** เขียนเองใน `frontend/src/styles/` + `<style>` scoped ของแต่ละ component
  (ไม่มี Tailwind แล้ว อย่าเพิ่มกลับ)
- **JavaScript:** ใช้ใน `scripts/*.mjs` (dev/build/check) เท่านั้น
- **Storage:** ไฟล์ JSON ต่อผู้เล่น (`backend/data/saves/<id>.json`)
- Node.js 20+ / Go 1.24+

## คำสั่งที่ใช้บ่อย

```bash
npm run setup       # ติดตั้ง dependency frontend (ครั้งแรก)
npm run dev         # backend :8080 + frontend :5173 พร้อมกัน (ใช้เป็นหลัก)
npm run dev:backend # go run ./cmd/server
npm run dev:frontend
npm run check       # svelte-check + go vet + go test -race
npm run e2e         # smoke test ผ่าน Chrome CDP (ต้องรัน npm run dev ก่อน; ข้ามได้ถ้าไม่มี Chrome)
npm run build       # dist/public + dist/growagarden
npm start           # เสิร์ฟโปรดักชันพอร์ตเดียว :8080
```

- **ไม่มี live reload ฝั่ง Go** — แก้ backend ต้องรีสตาร์ท (`npm run dev` ใหม่)
- Vite proxy `/api` → `http://localhost:8080` (ตั้งใน `frontend/vite.config.ts`)
- ถ้าพอร์ต 8080 ถูกใช้อยู่: `PORT=8090 npm run dev` (สคริปต์จะตั้ง proxy ให้อัตโนมัติ)
- ถ้าพอร์ต 5173 ถูกใช้อยู่ (เช่นโปรเจกต์อื่นถืออยู่): `FRONTEND_PORT=5180 npm run dev`
  (สคริปต์ส่ง `GAG_ALLOWED_ORIGINS` ให้ backend และ e2e อ่านพอร์ตเดียวกัน)
- พอร์ตชน = หยุดพร้อม error (strictPort) ไม่เลื่อนพอร์ตอัตโนมัติ
- `npm run build` แยก `three` เป็น vendor chunk (`three-*.js`) — เตือนขนาดไฟล์ถูกตั้งเพดาน
  ไว้ที่ 800 kB เพราะตัว three.js เองใหญ่กว่า 500 kB

## โครงสร้างไฟล์

```
backend/
  cmd/server/main.go        entrypoint, static serving (STATIC_DIR), autosave, graceful shutdown
  internal/catalog/         ข้อมูลพืช 45 ชนิด — แหล่งจริงเพียงแหล่งเดียว
  internal/game/
    types.go                Player / Plot / Order / Quest / State / Action / EquipmentDef /
                            Sprinkler / FarmLayout / UpgradeDef / constants
    config.go               สูตรทั้งหมด: XP, ราคาแปลง, ราคาอัปเกรด, unit value, mutation
    engine.go               mutex, game loop (Tick), advance (sprinklerWater), market,
                            buildState, newPlayer, normalize
    equipment.go            รายการอุปกรณ์, กฎการวางสปริงเกอร์, ระยะครอบแปลง
    actions.go              apply() + doPlant/doWater/doBuyEquipment/doPlaceSprinkler/... ทุก action
    orders.go               rollOrder, advanceOrders, declineOrder, ลูกค้า
    quests.go               rollQuest, bumpQuest, ชนิดภารกิจ
  internal/api/             handlers + middleware (cookie gag_player, CORS, log, recover)
  internal/store/           LoadAll / Save / SaveRaw (atomic temp→rename)
  data/saves/               ไฟล์ save จริง (gitignore)
frontend/src/
  App.svelte                shell 3D + boot + polling + Esc routing + splash/error
  lib/
    game.svelte.ts          store กลาง (runes) + act()/refresh()/toast + helper ราคา
    api.ts                  fetch client
    types.ts                ชนิดข้อมูลต้องตรงกับ JSON ของ Go
    format.ts               formatNumber, compactNumber, formatDuration, marketTrend, percent
    stationMeta.ts          ชื่อ/ไอคอน/คำอธิบายแผงร้าน 6 จุด (ใช้ร่วมกันทั้ง 3D และ UI)
    scene/
      world.ts              ท้องฟ้า แสง พื้นหญ้า รั้ว ต้นไม้ แผงร้าน + static instancing
      player.ts             ตัวละคร 3D + บัวรดน้ำในมือ
      controls.ts           WASD/ลูกศร, ลากเมาส์หมุนกล้อง, wheel ซูม, joystick มือถือ
      collision.ts          AABB + การเลื่อนแบบชน
      layout.ts             ค่าคงที่ผังโลก: แปลง 6×5, รั้ว, ประตู, ตลาด, จุดเกิด
      crops.ts              แปลง/พืช 3D ตาม stage, marker, สปริงเกอร์, ไฮไลต์
      interaction.ts        raycast แปลง/แผงร้าน/สปริงเกอร์ + prompt + ระยะเอื้อม
      stations.ts           วงไฮไลต์/โคมไฟ/จุดยืนหน้าแผง + ระยะ STATION_REACH
      sprinklerPlacement.ts ghost วางสปริงเกอร์ + ตรวจกฎเดียวกับ backend
    components/             TopBar, Hotbar, TutorialTracker, StationPanel, EquipmentPanel,
                            ShopPanel, InventoryPanel, OrdersPanel, QuestsPanel,
                            UpgradesPanel, ToastStack, HelpModal, Scene3D
  styles/                   tokens.css (ตัวแปร/รีเซ็ต), layout.css (topbar/toolbar),
                            scene.css (shell 3D), ui.css (ปุ่ม/การ์ด/toast/modal)
scripts/                    dev.mjs, build.mjs, start.mjs, check.mjs
```

## สถาปัตยกรรม backend (สำคัญ)

**Backend เป็นเจ้าของ state ทั้งหมด** — frontend ไม่คำนวณแต้ม/เหรียญ/การเติบโตเอง
ทุกการกระทำส่ง `POST /api/action` แล้วรับ state กลับมาทั้งก้อน

```
request ──► withPlayerID (คุกกี้ gag_player) ──► handler ──► engine.Do (lock) ──► buildState
                                                                  │
game loop (1s) ──► engine.Tick (lock) ──► advance():
                    sprinklerWater → growth → market → orders
autosave (8s) ──► engine.Flush() (marshal ใต้ lock) ──► store.SaveRaw()
                                                    └─► engine.Commit(id, revision)
```

- `Engine` มี `sync.Mutex` ตัวเดียว ครอบทุกการอ่าน/เขียน state ของผู้เล่น
- `Tick` เดินเวลาตามเวลาจริงที่ผ่านไป (ปัดเป็น step, อย่างน้อย 1 และไม่เกิน `MaxTickSteps`) — การเติบโตหยุดเมื่อไม่ได้รดน้ำ
- `advance()` เรียก `sprinklerWater(p)` ก่อน growth loop เสมอ จึงทำงานทั้งตอน Tick
  และตอน `catchUp()` offline — สปริงเกอร์รดแปลงที่ยังโตไม่เต็มที่ในรัศมีให้อัตโนมัติ
- `buildState` สร้าง DTO ที่มีค่าคำนวณแล้ว (xpToNext, plotCost, upgradeCosts,
  inventoryValue, ready) และ **คัดลอก** map/slice ของอุปกรณ์/สปริงเกอร์/แปลง
- **ห้ามคืน pointer ของ Player ออกนอก lock** — ใช้ `Flush()` ที่ marshal เป็น JSON ใต้ lock
  และคืน `[]PlayerSave{ID, Raw, Revision}`; caller ต้องเรียก `Commit(id, revision)` หลังเขียนสำเร็จ
  (ถ้า revision เปลี่ยนระหว่างเขียนจะไม่ล้าง dirty เพื่อบันทึกรอบถัดไป)
  (เคยเป็น data race มาก่อน อย่าทำซ้ำ)
- ตอนโหลด save จะ `catchUp()` เดินเวลา offline ทีละ 1 วินาที สูงสุด 4 ชั่วโมง
- `normalize()` รองรับ save รุ่นเก่า/field ที่หาย; `normalizeEquipment()` ตรวจอุปกรณ์
  และคืนสปริงเกอร์ที่พิกัดเสีย/นอกเขตรั้วกลับเข้าสต็อก พร้อมบังคับเพดาน 6 ตัว

### Middleware และการ deploy

- ลำดับ middleware: `recover → CORS → playerID → logging → rate limit → gzip → mux`
- **gzip** บีบอัดทั้ง JSON และไฟล์ static (`Accept-Encoding: gzip`, ยกเว้น HEAD/Range)
- **rate limit**: token bucket 25 คำขอ/วินาที เก็บได้ 50 ต่อ **IP และต่อผู้เล่น** → เกินได้ `429` + `Retry-After`
  (ตรวจ IP ก่อนเพื่อกันการหมุนคุกกี้ใหม่หนี limit)
- **เพดานผู้เล่น**: `MaxPlayers = 1000` ใน memory — เกินได้ `503` (ไม่สร้างผู้เล่นใหม่)
- **log**: `log/slog` (key=value) — panic บันทึก stack ผ่าน `debug.Stack()`
- **cookie `gag_player`**: `HttpOnly`, `SameSite=Lax`, และ `Secure` อัตโนมัติเมื่อ HTTPS
  (TLS หรือ `X-Forwarded-Proto: https`) หรือบังคับด้วย env `GAG_COOKIE_SECURE=1`
- `/api/health` คืน `ok / players / version / uptimeSeconds / time`
- `Dockerfile` (multi-stage node → golang → alpine) เสิร์ฟพอร์ตเดียว, user `gag`,
  volume `/data`, HEALTHCHECK เรียก `/api/health`; มี `.dockerignore` แล้ว

### การบันทึก

- ไฟล์: `backend/data/saves/<playerID>.json` เขียนแบบ atomic (`CreateTemp` → `Sync` → `Rename`)
  แล้วสำรองรุ่นก่อนหน้าเป็น `<id>.json.bak` แบบ best-effort
- ตอนโหลด: ไฟล์หลักเสียจะลอง `.bak` ก่อน; ถ้าใช้ได้จะ quarantine ไฟล์หลักเป็น `.corrupt-<unix>`
  และตรวจว่า `id` ในไฟล์ตรงกับชื่อไฟล์ (ไฟล์ที่ซ้ำ/ชื่อผิดจะถูกข้ามพร้อม warning)
- `newPlayer` ตั้งค่าเริ่มต้น: 120 เหรียญ, 8 แปลง, 3 ภารกิจ, 3 ออเดอร์, ตลาด = 1.0,
  **บัวรดน้ำฟรีติดตัว**, ยังไม่มีสปริงเกอร์, revision = 1
- อย่า commit ไฟล์ save (อยู่ใน `.gitignore`)

## โมเดลข้อมูล

```go
Plot   { index, plantId, stage, progress, watered, mutation, plantedAt }
Sprinkler { id, x, z }
Player { id, createdAt, updatedAt, coins, level, xp, autoSell,
         plots[], inventory{plantId:units}, orders[], quests[],
         upgrades{fertilizer|market_license|seed_discount}, market{plantId:mult}, stats, seq,
         revision, lastHelpAt,
         equipment{equipmentId:owned}, sprinklerStock, sprinklers[] }
```

- `stage`: 0 ว่าง, 1 เมล็ด 🌰, 2 ต้นกล้า 🌱, 3 โตเต็มที่
- `watered` ถูกรีเซ็ตเป็น `false` เมื่อ stage 1→2 และ 2→3 (ต้องรดน้ำใหม่)
- `inventory` เก็บเป็น **จำนวนหน่วย** (ไม่ใช่เหรียญ) — ราคาคำนวณตอนขายด้วยตลาดปัจจุบัน
- `market[plantId]` = ตัวคูณ 0.55–1.45 (ค่าเริ่มต้น 1) ใช้ทั้งราคาขายและรางวัลออเดอร์
- `equipment` มี `watering_can` ฟรีตั้งแต่เริ่ม (save เก่าได้เพิ่มตอน normalize) ส่วนสปริงเกอร์แยกเป็น
  `sprinklerStock` (ยังไม่วาง) + `sprinklers[]` (วางแล้ว มีพิกัด x/z)
- `State` (DTO) เพิ่ม: `xpToNext`, `unlockedPlots`, `maxPlots`, `plotCost`, `inventoryValue`,
  `upgradeCosts`, `growthSpeed`, `sellBonus`, `seedDiscount`, `serverTime`, `revision`, `helpReady`,
  `equipment`, `sprinklerStock`, `sprinklers`, `sprinklerMax`
- `stats` มี `watered` และ `produceSold` เพิ่มจากสถิติเดิม
- `revision` ใช้กัน response เก่าทับ state ใหม่; `helpReady` = ขอเมล็ดฟรีได้ตอนนี้
- `events[]` = ข้อความ toast จากเซิร์ฟเวอร์ (`success | error | info | reward | level`)
- `FarmLayout` (bootstrap) = cols/rows/spacing/plotSize/originX/originZ/sprinklerRadius
  — ต้องตรงกับ `frontend/src/lib/scene/layout.ts` และ `crops.ts`

OpenAPI ไม่มี — สัญญาคือ struct ใน `types.go` คู่กับ `frontend/src/lib/types.ts`

## ระบบเศรษฐกิจและอุปกรณ์ (จุดที่ต้องระวังเวลาแก้สมดุล)

ค่าคงที่ทั้งหมดอยู่ใน `types.go` (const), `config.go` และ `equipment.go`:

| ระบบ | สูตร/ที่อยู่ |
|---|---|
| XP ต่อเลเวล | `80 + (level-1)*55` (`XPForNext`) |
| ราคาแปลงถัดไป | `120 × 1.55^(unlocked-8)` (`PlotCost`) |
| ราคาอัปเกรด | `baseCost × 1.8^level` (`UpgradeCost`) |
| ราคาต่อหน่วย | `sell / yield × market × sellBonus` (`UnitValue`) |
| ราคาเก็บเกี่ยว | `sell × market × sellBonus × mutation` (`HarvestValue`) |
| กลายพันธุ์ | ทองคำ ×3, ยักษ์ ×2 และ yield ×2 (`HarvestUnits`) — ถ้าปิดขายอัตโนมัติ ทองคำจ่ายส่วนต่างเป็นเหรียญทันที |
| แรงกดราคา | `market ×= 0.992^units`, ต่ำสุด 0.55 (`applyMarketPressure`) |
| เงินสำรอง | ซื้ออัปเกรด/แปลง/อุปกรณ์ต้องเหลือ ≥ `MinSeedReserve` (10 💰) เว้นแต่มีพืช/ผลผลิตอยู่แล้ว |
| ขอความช่วยเหลือ | `claim_help` ให้ 10 💰 เมื่อเงินหมดและไม่มีพืช/ผลผลิต คูลดาวน์ 300 วิ (`HelpCooldown`) |
| ตลาดแกว่ง | mean-reversion 3%/วิ + noise, clamp 0.65–1.45 (`advanceMarket`) |
| รางวัลออเดอร์ | `sell/yield × units × 1.75` + level×3 + 20, XP ตามเวลา (`rollOrder`) |
| ภารกิจ | 4 ชนิด: harvest / earn / orders / plant (`rollQuest`) |
| บัวรดน้ำ | ฟรีติดตัวตั้งแต่เริ่ม, `kind: tool`, มีได้ 1 ชิ้น, **ไม่มีแล้วรดน้ำไม่ได้** |
| สปริงเกอร์ | 320 💰/ตัว, `kind: deployable`, สูงสุด 6 ตัว, รัศมี 4.2 ม. |
| กฎวางสปริงเกอร์ | ในเขตรั้ว x ∈ [-9.1, 9.1], z ∈ [-7.7, 7.7]; ห่างกลางแปลง ≥ `PlotSize/2+0.2`; ห่างสปริงเกอร์อื่น ≥ 1.6 ม. |
| สปริงเกอร์อัตโนมัติ | `sprinklerWater()` รดทุก tick ให้แปลงที่ยังไม่โตเต็มที่และยังไม่มีน้ำ |

**ทุกอย่างต้องคำนวณฝั่ง backend** — อย่าให้ frontend ตัดสินใจเรื่องเหรียญหรือการเติบโต
frontend มี helper (`buyPrice`, `unitValue`, `harvestValue`) และกฎวางใน
`sprinklerPlacement.ts` เพื่อ **แสดงผล/พรีวิว** เท่านั้น — backend ตรวจซ้ำเสมอ

## การเพิ่ม/แก้ไขพืช

1. เพิ่ม entry ใน `backend/internal/catalog/catalog.go` (ตามกลุ่ม มีคอมเมนต์หัวข้อ)
2. `id` เป็น snake_case และตรงกับ key, `group` ต้องเป็นหนึ่งใน 5 หมวดเดิมหรือเพิ่มใหม่
   (ถ้าเพิ่ม group ใหม่ UI จะได้ตัวกรองอัตโนมัติจาก `/api/bootstrap`)
3. ต้องมี `sell > buy`, `yield >= 1`, `time > 0`, `unlockLevel` 1–10
4. ร้านค้า/การปลูก/การเติบโต/ออเดอร์/ตลาด/โมเดล 3D ทำงานอัตโนมัติ ไม่ต้องแก้ logic
5. **ไม่ต้องแก้ frontend** — catalog ถูกส่งมาจาก backend และ `crops.ts` สร้างโมเดลตาม type/group
6. ตรวจ `npm run check` (มี Go test ตรวจค่าพื้นฐานของพืช)

## การเพิ่ม action ใหม่ (checklist ครบ 4 จุด)

1. `backend/internal/game/types.go` — เพิ่ม field ใน `Action` (ถ้าต้องใช้)
2. `backend/internal/game/actions.go` — เพิ่ม `case` ใน `apply()` + ฟังก์ชัน `doXxx`
   - ตรวจกติกา แล้วใช้ `success/info/fail(events, ...)` แจ้งผล (อย่า return HTTP error)
   - อัปเดต `p.UpdatedAt`, stats, quests และ `bumpQuest` ตามความเหมาะสม
3. `frontend/src/lib/types.ts` — เพิ่ม variant ใน union `Action`
4. `frontend/src/lib/game.svelte.ts` หรือ component/scene — เรียก `game.act({ type: ... })`

action ที่มีอยู่: `plant`, `water`, `water_all`, `harvest`, `clear`, `sell`, `sell_all`,
`fulfill_order`, `decline_order`, `buy_upgrade`, `unlock_plot` (ส่ง `plot` = index ถัดไป),
`claim_quest`, `claim_help`, `set_auto_sell`, `buy_equipment`, `place_sprinkler`,
`pickup_sprinkler`

## Frontend

- `game.svelte.ts` เป็น store เดียว (class + `$state`) export เป็น `game`
  — ห้ามสร้าง store ซ้ำ ใช้ `game.state` เป็นแหล่งข้อมูลแสดงผล
- Boot: `App.svelte` → `game.boot()` → `game.start()` (poll `/api/state` ทุก 1 วินาที)
  - หยุด poll ขณะ `pending > 0` (กัน state เก่ามาทับ action ที่เพิ่งส่ง)
  - พัก poll เมื่อแท็บถูกซ่อน (`visibilitychange`)
- เวลานับถอยหลังออเดอร์ใช้ `game.remainingSeconds()` ซึ่งอิง `clockOffset` จาก `serverTime`
- **ฉาก 3D:** `Scene3D.svelte` สร้าง renderer/scene/กล้อง + `createWorld/Stations/Farm/Player`
  - `active` = false ขณะเปิด HelpModal/StationPanel → หยุด input แต่ยังเรนเดอร์
  - โหมดวางสปริงเกอร์ยังเดิน/หมุนกล้องได้ แต่ interaction แปลง/ร้านถูกปิด
  - เงาเปิดเฉพาะ `(pointer: fine)`; มือถือปิดเงาและจำกัด pixel ratio 1.5
  - draw call ถูกลดด้วย InstancedMesh (หญ้า/ดอกไม้/รั้ว/ต้นไม้/แผงร้าน/ขอบแปลง/ป้ายแปลง)
  - ป้ายร้านเป็น DOM overlay ฉายจาก 3D: ซ่อนไกลเกิน 21 ม., ซ่อนป้ายที่ซ้อนกัน,
    และไม่ให้ป้ายทั่วไปบังกลางจอ
- **การเดิน/กล้อง:** `controls.ts` — WASD/ลูกศร, ลากเมาส์/นิ้วหมุน, wheel ซูม,
  joystick มือถือ; `E` โต้ตอบ, `Esc` ปิดแผง/ยกเลิกวาง
- **ระยะเอื้อม:** แปลง ≤ 2.8 ม. (`PLOT_REACH`), แผงร้าน ≤ 3.6 ม. (`STATION_REACH`),
  เก็บสปริงเกอร์ ≤ 2.2 ม. (`SPRINKLER_REACH`) — ต้องเดินไปใกล้ก่อน
- **HUD:** `Hotbar` (รดน้ำ/เก็บเกี่ยว/ขุด/เมล็ด/สปริงเกอร์/รดทั้งสวน), `TopBar`,
  `TutorialTracker` (4 ขั้น แล้วจางหายเอง), `StationPanel` (focus trap + คืน focus),
  `ToastStack`, `HelpModal`
- ทุกข้อความผู้ใช้ผ่าน `game.toast(...)` หรือ events จาก backend
- `render` เป็น declarative ทั้งหมด — ห้ามแก้ DOM เอง (ยกเว้นใน CDP test ชั่วคราว)
- **Debug hook:** `window.__gagScene3D` มีเฉพาะ `import.meta.env.DEV` (ไม่ติด production)
  ใช้สำหรับ QA (teleport, debugFrames, interactPlot, projectGround, debugPlacementHint ฯลฯ)
  — คงไว้เพราะมีประโยชน์กับ headless test

### CSS conventions

- ใช้ตัวแปรใน `styles/tokens.css` (`--green-700`, `--surface`, `--radius-md`, `--shadow-sm`, ฯลฯ)
- คลาสกลางใน `ui.css`: `.btn`, `.btn-primary/gold/sky/danger`, `.btn-sm`, `.list-card`,
  `.chip`, `.badge`, `.progress`, `.toast`, `.modal`, `.empty-state`, `.hint-box`
- `layout.css`: `.topbar`, `.hud-*`, `.brand-*`, `.icon-button`, `.panel-toolbar`
- `scene.css`: `.scene-shell`, `.scene-layer`, `.top-layer` เท่านั้น
- สไตล์เฉพาะ component ใส่ `<style>` scoped ในไฟล์ `.svelte`
- ตัวเลขใช้ `font-variant-numeric: tabular-nums` (`.tabular`)
- ต้องรองรับ 390px (มือถือ) และ ≥1024px (เดสก์ท็อป) — หลีกเลี่ยง `overflow-x`
- ปุ่มบนมือถือควรมีพื้นที่แตะ ≥ 44px (แผงร้านบังคับผ่าน CSS แล้ว)
- `prefers-reduced-motion` ถูกลด animation ของ UI (tokens.css) และของพืช/เมฆใน 3D

### รูปแบบตัวเลข/ข้อความ

- ใช้ `formatNumber()` (มี comma) หรือ `compactNumber()` สำหรับตัวเลขยาว
- ระยะเวลาใช้ `formatDuration()` (mm:ss) หรือหน่วย “วิ” ในข้อความสั้น
- อย่าเขียนหน่วยซ้ำ: `120 💰` (ไม่ใช่ `120 เหรียญ 💰`)
- Emoji ใช้เป็นไอคอนประจำพืช/ระบบ (มีอยู่แล้วใน catalog และ UI)
- ชื่อเทคโนโลยี (`WASD`, `WebGL`, `three.js`, `Go`, `Svelte`) เป็นภาษาอังกฤษได้

## Don'ts

- ❌ ห้ามเพิ่ม dependency ฝั่ง Go (standard library เท่านั้น)
- ❌ ห้ามเพิ่ม framework/CSS library หรือ 3D library อื่น — ใช้ `three` ที่มีอยู่เท่านั้น
- ❌ ห้ามย้ายการคำนวณเศรษฐกิจ/การเติบโต/กฎวางสปริงเกอร์ไปฝั่ง client
  (frontend แสดงผล/พรีวิวได้ แต่ backend ต้องตรวจซ้ำ)
- ❌ ห้ามใช้ pointer ของ `Player` นอก lock / ห้ามลบ mutex
- ❌ ห้ามแก้ `legacy/index.html`
- ❌ ห้ามใช้ `localStorage` เก็บ state เกม (ใช้เซิร์ฟเวอร์เท่านั้น)
- ❌ ห้ามเปลี่ยนชื่อคุกกี้ `gag_player` หรือ path `/api/*` โดยไม่อัปเดตทั้งสองฝั่ง
- ❌ ห้ามเขียน UI เป็นภาษาอังกฤษ (ยกเว้นชื่อเทคโนโลยีในหน้า Help)
- ❌ ห้าม commit ไฟล์ใน `backend/data/saves/` หรือ `dist/`, `node_modules/`

## การตรวจสอบก่อนส่งงาน

1. `npm run check` ต้องผ่านทั้งหมด (svelte-check 0 error/0 warning, go vet, go test)
2. `npm run dev` แล้วเปิด http://localhost:5173
3. Console ต้องไม่มี error และ network ไม่มี 404
4. ทดสอบ flow 3D:
   เดินเข้าแปลง → ซื้อบัวรดน้ำ → เลือกเมล็ด → ปลูก → รดน้ำ → ข้ามเฟส → รดซ้ำ →
   เก็บเกี่ยว → ขายที่แผงผลผลิต / ส่งออเดอร์
5. ทดสอบอุปกรณ์: ซื้อสปริงเกอร์ → วางในสวน (ถูกกฎ) → auto-water → เก็บคืน;
   วางนอกเขต/ทับแปลง/ชิดตัวเดิมต้องขึ้น ghost แดงและไม่ส่ง action
6. ทดสอบ modal: เปิด/ปิดด้วย Esc + backdrop, เดินหยุดขณะ modal, focus trap,
   คืน focus, Tutorial ครบ 4 ขั้นแล้วซ่อน
7. ทดสอบ responsive ที่ 390px และ 1440px (ไม่มี horizontal scroll,
   hotbar/joystick/prompt/ป้ายร้าน/modal ไม่ทับกัน)
8. รีสตาร์ท backend แล้ว state ต้องยังอยู่ (บัวรดน้ำ/สปริงเกอร์/แปลง/เหรียญ)
9. ก่อน deploy: `npm run build && PORT=8090 npm start` แล้วเปิดทดสอบจริง
10. อย่าทิ้ง process, ไฟล์ save ทดสอบ หรือ `DATA_DIR` ชั่วคราวค้างไว้
