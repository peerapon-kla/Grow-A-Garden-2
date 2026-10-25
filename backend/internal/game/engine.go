package game

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"sync"
	"time"

	"growagarden/internal/catalog"
)

// Engine เป็นเจ้าของ state ของผู้เล่นทุกคน และควบคุมเวลาในเกม
// ทุกการอ่าน/แก้ไขต้องผ่าน mutex เพื่อให้ HTTP handler และ game loop ปลอดภัย
type Engine struct {
	mu      sync.Mutex
	players map[string]*Player
	dirty   map[string]bool
	now     func() time.Time
}

// New สร้าง engine จากผู้เล่นที่โหลดมาจากดิสก์ (อาจว่างเปล่า)
func New(players []*Player) *Engine {
	e := &Engine{
		players: make(map[string]*Player, len(players)),
		dirty:   make(map[string]bool),
		now:     time.Now,
	}
	for _, p := range players {
		if p == nil || p.ID == "" {
			continue
		}
		normalize(p)
		e.catchUp(p)
		e.players[p.ID] = p
		e.dirty[p.ID] = true
	}
	return e
}

// GetOrCreate คืนผู้เล่นตาม id โดยสร้างใหม่ถ้ายังไม่มี
func (e *Engine) GetOrCreate(id string) *Player {
	e.mu.Lock()
	defer e.mu.Unlock()
	p, ok := e.players[id]
	if !ok {
		p = newPlayer(id, e.now())
		e.players[id] = p
		e.dirty[id] = true
	}
	return p
}

// Snapshot คืน state ล่าสุดสำหรับส่งให้ client
func (e *Engine) Snapshot(id string) (State, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	p, ok := e.players[id]
	if !ok {
		p = newPlayer(id, e.now())
		e.players[id] = p
		e.dirty[id] = true
	}
	return buildState(p, e.now()), true
}

// Do เรียกใช้ action หนึ่งรายการแล้วคืน state ล่าสุดพร้อม events
func (e *Engine) Do(id string, action Action) Result {
	e.mu.Lock()
	defer e.mu.Unlock()

	p, ok := e.players[id]
	if !ok {
		p = newPlayer(id, e.now())
		e.players[id] = p
		e.dirty[id] = true
	}

	events := []Event{}
	p.UpdatedAt = e.now().Unix()
	e.apply(p, action, &events)
	e.dirty[id] = true

	return Result{Ok: true, State: buildState(p, e.now()), Events: events}
}

// Reset ล้างความคืบหน้าของผู้เล่นและเริ่มสวนใหม่
func (e *Engine) Reset(id string) Result {
	e.mu.Lock()
	defer e.mu.Unlock()

	p := newPlayer(id, e.now())
	e.players[id] = p
	e.dirty[id] = true

	return Result{
		Ok:    true,
		State: buildState(p, e.now()),
		Events: []Event{
			{Kind: "info", Text: "เริ่มสวนใหม่แล้ว! ขอให้โชคดี", Icon: "🌱"},
		},
	}
}

// Tick เดินเวลาให้ทุกผู้เล่น 1 วินาที (เรียกจาก game loop)
func (e *Engine) Tick() {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := e.now()
	for _, p := range e.players {
		// mark dirty เฉพาะเมื่อ advance รายงานว่า state เปลี่ยนจริง
		// (แปลงโต / ข้ามเฟส / กลายพันธุ์ / ตลาดแกว่ง / ออเดอร์หมดอายุ) — ไม่ mark แบบไม่มีเงื่อนไข
		if e.advance(p, MaxTickStep) {
			e.dirty[p.ID] = true
		}
		p.UpdatedAt = now.Unix()
	}
}

// Flush คืนข้อมูลผู้เล่นที่ถูกแก้ไขตั้งแต่ครั้งก่อน ในรูปแบบ JSON ที่ marshal
// ภายใน lock แล้ว (กัน data race กับ game loop) พร้อมล้างธง dirty
func (e *Engine) Flush() map[string][]byte {
	e.mu.Lock()
	defer e.mu.Unlock()

	out := make(map[string][]byte, len(e.dirty))
	for id := range e.dirty {
		player, ok := e.players[id]
		if !ok {
			continue
		}
		raw, err := json.Marshal(player)
		if err != nil {
			continue
		}
		out[id] = raw
	}
	e.dirty = make(map[string]bool)
	return out
}

// Count คืนจำนวนผู้เล่นที่โหลดอยู่
func (e *Engine) Count() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.players)
}

// catchUp เดินเวลาให้ผู้เล่นย้อนหลังเมื่อเซิร์ฟเวอร์เพิ่งเริ่ม (สูงสุด 4 ชั่วโมง)
func (e *Engine) catchUp(p *Player) {
	now := e.now().Unix()
	if p.UpdatedAt <= 0 || now <= p.UpdatedAt {
		p.UpdatedAt = now
		return
	}
	elapsed := now - p.UpdatedAt
	const maxOffline = 4 * 60 * 60
	if elapsed > maxOffline {
		elapsed = maxOffline
	}
	// เดินทีละ 1 วินาที เพื่อให้การรีเซ็ตน้ำและการข้ามเฟสทำงานถูกต้อง
	// (ตัวคืนค่าของ advance ไม่ต้องใช้ — เวลาเปิดเครื่อง New() mark dirty ผู้เล่นทุกคนเป็นที่แล้ว)
	for i := int64(0); i < elapsed; i += int64(MaxTickStep) {
		e.advance(p, MaxTickStep)
	}
	p.UpdatedAt = now
}

// advance เดินเวลา dt วินาที: สปริงเกอร์รดน้ำ, การเติบโต, ตลาด, ออเดอร์
// คืน true ถ้า state ของผู้เล่นเปลี่ยนจริง (ใช้ตัดสินว่าต้อง mark dirty เพื่อบันทึกหรือไม่)
func (e *Engine) advance(p *Player, dt float64) bool {
	// เก็บสถานะก่อนเดินเวลาไว้เทียบ — Plot/Order/Stats เทียบด้วย == ได้เพราะไม่มี
	// field ชนิด pointer/slice/map
	beforePlots := make([]Plot, len(p.Plots))
	copy(beforePlots, p.Plots)
	beforeOrders := make([]Order, len(p.Orders))
	copy(beforeOrders, p.Orders)
	beforeMarket := make(map[string]float64, len(p.Market))
	for k, v := range p.Market {
		beforeMarket[k] = v
	}
	beforeStats := p.Stats

	speed := p.GrowthSpeed()

	// สปริงเกอร์รดน้ำอัตโนมัติก่อนคำนวณการเติบโต
	// (ทำงานทั้งตอน Tick และ catchUp offline — ต้นไม้จึงโตต่อได้แม้ผู้เล่นไม่อยู่)
	sprinklerWater(p)

	for i := range p.Plots {
		plot := &p.Plots[i]
		if plot.PlantID == "" || plot.Stage >= StageMature || !plot.Watered {
			continue
		}
		plant, ok := catalog.Get(plot.PlantID)
		if !ok {
			continue
		}
		plot.Progress += dt * speed
		half := plant.Time / 2

		if plot.Stage == StageSeed && plot.Progress >= half {
			plot.Stage = StageSprout
			plot.Watered = false // ใช้น้ำหมด ต้องรดใหม่
			continue
		}
		if plot.Stage == StageSprout && plot.Progress >= plant.Time {
			plot.Stage = StageMature
			plot.Watered = false
			plot.Mutation = rollMutation()
			if plot.Mutation != MutationNone {
				p.Stats.Mutations++
			}
			p.Stats.Grown++
		}
	}

	advanceMarket(p, dt)
	advanceOrders(p, e.now().Unix())

	return p.stateChanged(beforePlots, beforeOrders, beforeMarket, beforeStats)
}

// stateChanged เทียบสถานะก่อน–หลังการเดินเวลา คืน true ถ้ามีอะไรเปลี่ยนจริง
// (ครอบคลุม: progress/stage/watered/mutation ของแปลง, ค่าตลาด, ออเดอร์, สถิติ)
func (p *Player) stateChanged(beforePlots []Plot, beforeOrders []Order, beforeMarket map[string]float64, beforeStats Stats) bool {
	if p.Stats != beforeStats {
		return true
	}
	if len(beforePlots) != len(p.Plots) {
		return true
	}
	for i := range p.Plots {
		if p.Plots[i] != beforePlots[i] {
			return true
		}
	}
	if len(beforeOrders) != len(p.Orders) {
		return true
	}
	for i := range p.Orders {
		if p.Orders[i] != beforeOrders[i] {
			return true
		}
	}
	if len(beforeMarket) != len(p.Market) {
		return true
	}
	for k, v := range p.Market {
		if bv, ok := beforeMarket[k]; !ok || bv != v {
			return true
		}
	}
	return false
}

// sprinklerWater ให้สปริงเกอร์ที่วางไว้รดน้ำแปลงที่อยู่ในรัศมีโดยอัตโนมัติ
// เรียกทุก tick ก่อน growth loop — ต้นไม้ที่ข้ามเฟสแล้ว (Watered = false) จะถูกรดใหม่ใน tick ถัดไป
func sprinklerWater(p *Player) {
	if len(p.Sprinklers) == 0 {
		return
	}
	for i := range p.Plots {
		plot := &p.Plots[i]
		if plot.PlantID == "" || plot.Stage >= StageMature || plot.Watered {
			continue
		}
		for _, s := range p.Sprinklers {
			if s.coversPlot(i) {
				plot.Watered = true
				break
			}
		}
	}
}

// advanceMarket สุ่มราคาตลาดแบบ mean-reversion (แกว่งขึ้นลงแล้วค่อย ๆ กลับสู่ปกติ)
func advanceMarket(p *Player, dt float64) {
	for _, plant := range catalog.Plants {
		// อัปเดตเฉพาะบางชนิดต่อTick เพื่อให้การแกว่งดูเป็นธรรมชาติและเบาเครื่อง
		if rand.Float64() > 0.35*dt {
			continue
		}
		m := p.Market[plant.ID]
		if m <= 0 {
			m = 1
		}
		m += (1-m)*0.03*dt + (rand.Float64()-0.5)*0.02*dt
		m = clampFloat(m, 0.65, 1.45)
		p.Market[plant.ID] = m
	}
}

// applyMarketPressure กดราคาลงเมื่อขายพืชจำนวนมาก (อุปทานล้นตลาด)
func applyMarketPressure(p *Player, plantID string, units int) {
	if units <= 0 {
		return
	}
	m := p.MarketMultiplier(plantID)
	m *= math.Pow(0.992, float64(units))
	p.Market[plantID] = clampFloat(m, 0.55, 1.45)
}

func rollMutation() string {
	roll := rand.Float64()
	if roll < GoldenChance {
		return MutationGolden
	}
	if roll < GoldenChance+GiantChance {
		return MutationGiant
	}
	return MutationNone
}

func clampFloat(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// buildState แปลง Player เป็น DTO สำหรับ frontend
func buildState(p *Player, now time.Time) State {
	inventory := make([]InventoryEntry, 0, len(p.Inventory))
	invValue := 0
	for plantID, units := range p.Inventory {
		if units <= 0 {
			continue
		}
		plant, ok := catalog.Get(plantID)
		if !ok {
			continue
		}
		inventory = append(inventory, InventoryEntry{PlantID: plantID, Units: units})
		invValue += int(math.Round(p.UnitValue(plant) * float64(units)))
	}
	// เรียงตามลำดับใน catalog เพื่อให้ UI นิ่ง
	orderIndex := make(map[string]int, len(catalog.Plants))
	for i, plant := range catalog.Plants {
		orderIndex[plant.ID] = i
	}
	sort.Slice(inventory, func(a, b int) bool {
		return orderIndex[inventory[a].PlantID] < orderIndex[inventory[b].PlantID]
	})

	market := make(map[string]float64, len(catalog.Plants))
	for _, plant := range catalog.Plants {
		market[plant.ID] = math.Round(p.MarketMultiplier(plant.ID)*1000) / 1000
	}

	upgradeCosts := make(map[string]int, len(Upgrades))
	for _, def := range Upgrades {
		upgradeCosts[def.ID] = UpgradeCost(def, p.Upgrades[def.ID])
	}

	quests := make([]Quest, len(p.Quests))
	copy(quests, p.Quests)
	for i := range quests {
		quests[i].Ready = quests[i].Progress >= quests[i].Target
	}

	orders := make([]Order, len(p.Orders))
	copy(orders, p.Orders)

	plots := make([]Plot, len(p.Plots))
	copy(plots, p.Plots)

	// คัดลอก map/slice ของอุปกรณ์ — ห้ามส่งของจริงใน Player ออกนอก lock
	equipment := make(map[string]bool, len(p.Equipment))
	for id, owned := range p.Equipment {
		equipment[id] = owned
	}
	sprinklers := make([]Sprinkler, len(p.Sprinklers))
	copy(sprinklers, p.Sprinklers)

	return State{
		PlayerID:       p.ID,
		Coins:          p.Coins,
		Level:          p.Level,
		XP:             p.XP,
		XPToNext:       XPForNext(p.Level),
		LevelCap:       MaxLevel,
		AutoSell:       p.AutoSell,
		Plots:          plots,
		UnlockedPlots:  len(p.Plots),
		MaxPlots:       MaxPlots,
		PlotCost:       PlotCost(len(p.Plots)),
		Inventory:      inventory,
		InventoryValue: invValue,
		Orders:         orders,
		Quests:         quests,
		Market:         market,
		Upgrades:       copyIntMap(p.Upgrades),
		UpgradeCosts:   upgradeCosts,
		GrowthSpeed:    math.Round(p.GrowthSpeed()*100) / 100,
		SellBonus:      math.Round(p.SellBonus()*100) / 100,
		SeedDiscount:   math.Round(p.SeedDiscount()*100) / 100,
		Stats:          p.Stats,
		ServerTime:     now.Unix(),
		Equipment:      equipment,
		SprinklerStock: p.SprinklerStock,
		Sprinklers:     sprinklers,
		SprinklerMax:   SprinklerMax,
	}
}

func copyIntMap(src map[string]int) map[string]int {
	out := make(map[string]int, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// newPlayer สร้างผู้เล่นใหม่พร้อมแปลงเริ่มต้น ภารกิจ และออเดอร์แรก
func newPlayer(id string, now time.Time) *Player {
	p := &Player{
		ID:            id,
		CreatedAt:     now.Unix(),
		UpdatedAt:     now.Unix(),
		SchemaVersion: CurrentSchemaVersion,
		Coins:         StartCoins,
		Level:         1,
		XP:            0,
		AutoSell:      false,
		Inventory:     map[string]int{},
		Upgrades: map[string]int{
			"fertilizer":     0,
			"market_license": 0,
			"seed_discount":  0,
		},
		Market: map[string]float64{},
		Seq:    0,

		// เริ่มเกมยังไม่มีอุปกรณ์ — ต้องซื้อบัวรดน้ำที่ร้านก่อนจึงจะรดน้ำได้
		Equipment:      map[string]bool{},
		SprinklerStock: 0,
		Sprinklers:     nil,
	}
	for i := 0; i < StartPlots; i++ {
		p.Plots = append(p.Plots, Plot{Index: i})
	}
	for _, plant := range catalog.Plants {
		p.Market[plant.ID] = 1
	}
	for i := 0; i < QuestSlots; i++ {
		rollQuest(p, now.Unix())
	}
	for i := 0; i < OrderSlots; i++ {
		rollOrder(p, now.Unix())
	}
	return p
}

// normalize ปรับข้อมูลที่โหลดจากดิสก์ให้ครบถ้วน (รองรับ save รุ่นเก่า)
func normalize(p *Player) {
	migrate(p)
	if p.Inventory == nil {
		p.Inventory = map[string]int{}
	}
	if p.Upgrades == nil {
		p.Upgrades = map[string]int{}
	}
	if p.Market == nil {
		p.Market = map[string]float64{}
	}
	for _, def := range Upgrades {
		if _, ok := p.Upgrades[def.ID]; !ok {
			p.Upgrades[def.ID] = 0
		}
	}
	for _, plant := range catalog.Plants {
		if m, ok := p.Market[plant.ID]; !ok || m <= 0 {
			p.Market[plant.ID] = 1
		}
	}
	if p.Level < 1 {
		p.Level = 1
	}
	if len(p.Plots) < StartPlots {
		for i := len(p.Plots); i < StartPlots; i++ {
			p.Plots = append(p.Plots, Plot{Index: i})
		}
	}
	for i := range p.Plots {
		p.Plots[i].Index = i
	}
	for len(p.Quests) < QuestSlots {
		rollQuest(p, p.UpdatedAt)
	}
	for len(p.Orders) < OrderSlots {
		rollOrder(p, p.UpdatedAt)
	}
	if p.UpdatedAt == 0 {
		p.UpdatedAt = time.Now().Unix()
	}
	if p.CreatedAt == 0 {
		p.CreatedAt = p.UpdatedAt
	}
	normalizeEquipment(p)
}

// normalizeEquipment ตรวจข้อมูลอุปกรณ์/สปริงเกอร์จาก save รุ่นเก่าหรือไฟล์ที่ถูกแก้มือ
// หมายเหตุ: save เก่าจะได้ Equipment เป็น map ว่าง (ไม่แจกบัวรดน้ำย้อนหลัง)
func normalizeEquipment(p *Player) {
	if p.Equipment == nil {
		p.Equipment = map[string]bool{}
	}
	// ตัด key ที่ไม่รู้จักหรือไม่ใช่เครื่องมือออก เพื่อไม่ให้ save ที่ถูกแก้มือปลดล็อกของพิเศษ
	for id, owned := range p.Equipment {
		def, ok := EquipmentByID(id)
		if !ok || !owned || def.Kind != EquipmentKindTool {
			delete(p.Equipment, id)
		}
	}

	if p.SprinklerStock < 0 {
		p.SprinklerStock = 0
	}

	// ตรวจสปริงเกอร์ที่โหลดมา: พิกัดเสียหรืออยู่นอกเขตรั้วให้คืนเข้าสต็อก
	// (ผู้เล่นจ่ายเหรียญไปแล้ว จึงไม่ลบทิ้ง — ยกเว้นกรณีเกินเพดานจริง ๆ ด้านล่าง)
	placed := make([]Sprinkler, 0, len(p.Sprinklers))
	seen := make(map[string]bool, len(p.Sprinklers))
	reclaimed := 0
	for _, s := range p.Sprinklers {
		if !insideSprinklerBounds(s.X, s.Z) {
			reclaimed++
			continue
		}
		id := s.ID
		if id == "" || seen[id] {
			p.Seq++
			id = fmt.Sprintf("spr-%d", p.Seq)
			for seen[id] {
				p.Seq++
				id = fmt.Sprintf("spr-%d", p.Seq)
			}
		}
		seen[id] = true
		placed = append(placed, Sprinkler{ID: id, X: s.X, Z: s.Z})
	}
	p.SprinklerStock += reclaimed

	// รวมแล้วห้ามเกินเพดาน: เก็บของที่วางอยู่ไว้ก่อน (ผู้เล่นเห็นในสวน) แล้วตัดส่วนเกินทิ้ง
	// เพื่อกัน save ที่ถูกแก้มือให้มีสปริงเกอร์เกินลิมิต
	if len(placed) > SprinklerMax {
		placed = placed[:SprinklerMax]
	}
	if p.SprinklerStock > SprinklerMax-len(placed) {
		p.SprinklerStock = SprinklerMax - len(placed)
	}
	p.Sprinklers = placed
}

// migrate ปรับ save รุ่นเก่าให้ตรงกับรุ่น schema ปัจจุบัน
// (เตรียมโครงไว้ล่วงหน้า — ขณะนี้ normalize() เติม field ที่หายทั้งหมดแล้ว
// จึงยังไม่มี migration จริง; เมื่อเพิ่มรุ่น schema ที่ต้องย้ายข้อมูลจริง
// ให้เพิ่ม case ที่ต่ำกว่าปัจจุบันแทนการให้หลุดผ่าน switch)
func migrate(p *Player) {
	switch p.SchemaVersion {
	case CurrentSchemaVersion:
		return
	case 0:
		// save ยุคแรกที่ไม่มี schemaVersion — เผื่อ migration อนาคต
	}
	// ค่าที่ไม่รู้จักหรือยุคแรกถือว่าใช้โครงปัจจุบัน (normalize ตรวจซ้ำอีกชั้น)
	p.SchemaVersion = CurrentSchemaVersion
}
