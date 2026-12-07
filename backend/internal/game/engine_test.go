package game

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

const testPlayerID = "deadbeefdeadbeefdeadbeefdeadbeef"

func newTestEngine() (*Engine, *Player) {
	e := New(nil)
	e.now = func() time.Time { return time.Unix(1_700_000_000, 0) }
	return e, e.GetOrCreate(testPlayerID)
}

// buyWateringCan ตรวจว่าผู้เล่นมีบัวรดน้ำ (ของฟรีติดตัวตั้งแต่เริ่มเกม)
// เก็บชื่อเดิมไว้เพื่อให้เทสต์เดิมเรียกได้โดยไม่ต้องแก้ทุกจุด
func buyWateringCan(t *testing.T, e *Engine, p *Player) {
	t.Helper()
	if !p.OwnsEquipment("watering_can") {
		t.Fatalf("ผู้เล่นควรมีบัวรดน้ำฟรีตั้งแต่เริ่ม")
	}
}

// flushAndCommit เรียก Flush แล้ว Commit ทุกไฟล์ เหมือน autosave ที่เขียนสำเร็จ
func flushAndCommit(e *Engine) {
	for _, save := range e.Flush() {
		e.Commit(save.ID, save.Revision)
	}
}

// giveAllPlots เปิดแปลงครบทั้งผัง (6×5) เพื่อทดสอบตำแหน่งสปริงเกอร์
func giveAllPlots(p *Player) {
	p.Plots = nil
	for i := 0; i < FarmCols*FarmRows; i++ {
		p.Plots = append(p.Plots, Plot{Index: i})
	}
}

func TestNewPlayerDefaults(t *testing.T) {
	_, p := newTestEngine()

	if p.Coins != StartCoins {
		t.Fatalf("coins เริ่มต้น = %d, ต้องการ %d", p.Coins, StartCoins)
	}
	if len(p.Plots) != StartPlots {
		t.Fatalf("จำนวนแปลงเริ่มต้น = %d, ต้องการ %d", len(p.Plots), StartPlots)
	}
	if len(p.Quests) != QuestSlots {
		t.Fatalf("จำนวนภารกิจ = %d, ต้องการ %d", len(p.Quests), QuestSlots)
	}
	if len(p.Orders) != OrderSlots {
		t.Fatalf("จำนวนออเดอร์ = %d, ต้องการ %d", len(p.Orders), OrderSlots)
	}
	for _, plant := range p.Market {
		if plant != 1 {
			t.Fatalf("ตัวคูณตลาดเริ่มต้นควรเป็น 1")
		}
	}
	if !p.OwnsEquipment("watering_can") {
		t.Fatalf("ผู้เล่นใหม่ต้องมีบัวรดน้ำฟรีติดตัว")
	}
	if p.Revision < 1 {
		t.Fatalf("ผู้เล่นใหม่ต้องมี revision เริ่มต้น (ได้ %d)", p.Revision)
	}
	if p.LastHelpAt != 0 {
		t.Fatalf("ผู้เล่นใหม่ต้องยังไม่เคยกดขอเมล็ดฟรี")
	}
}

func TestPlantGrowAndHarvest(t *testing.T) {
	e, p := newTestEngine()
	coinsBefore := p.Coins

	result := e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})
	if p.Plots[0].Stage != StageSeed {
		t.Fatalf("หลังปลูก stage = %d, ต้องการ %d", p.Plots[0].Stage, StageSeed)
	}
	price := coinsBefore - p.Coins
	if price != 10 {
		t.Fatalf("ราคาเมล็ด = %d, ต้องการ 10", price)
	}
	if len(result.Events) == 0 || result.Events[0].Kind != "success" {
		t.Fatalf("ควรมี event success หลังปลูก")
	}

	// ยังไม่รดน้ำ → ไม่โต
	e.Tick()
	if p.Plots[0].Progress != 0 {
		t.Fatalf("ไม่รดน้ำแต่ progress = %v", p.Plots[0].Progress)
	}

	// ต้องมีบัวรดน้ำก่อน
	buyWateringCan(t, e, p)

	// รดน้ำแล้วโต 3 วินาที (time 5 → ครึ่งแรก 2.5)
	e.Do(p.ID, Action{Type: "water", Plot: 0})
	e.Tick()
	e.Tick()
	e.Tick()

	if p.Plots[0].Stage != StageSprout {
		t.Fatalf("stage = %d, ต้องการ %d (ต้นกล้า)", p.Plots[0].Stage, StageSprout)
	}
	if p.Plots[0].Watered {
		t.Fatalf("หลังข้ามเฟส น้ำควรหมด")
	}

	// รดน้ำอีกรอบให้โตเต็มที่
	e.Do(p.ID, Action{Type: "water", Plot: 0})
	e.Tick()
	e.Tick()
	if p.Plots[0].Stage != StageMature {
		t.Fatalf("stage = %d, ต้องการ %d (โตเต็มที่)", p.Plots[0].Stage, StageMature)
	}

	// กลายพันธุ์ถูกสุ่มตอนโตเต็มที่ (ยักษ์ให้ผลผลิต ×2) — กำหนดค่าให้เทสต์ deterministic
	p.Plots[0].Mutation = MutationNone

	// เก็บเกี่ยว → เข้าโกดัง (autoSell ปิดเป็นค่าเริ่มต้น)
	weight := p.Plots[0].WeightGrams
	harvest := e.Do(p.ID, Action{Type: "harvest", Plot: 0})
	regrowing := harvest.State.Plots[0]
	if regrowing.PlantID != "morning_glory" || regrowing.Stage != StageSprout || !regrowing.Regrowing || regrowing.Watered || regrowing.WeightGrams != 0 {
		t.Fatalf("ผักบุ้งหลังตัดควรเหลือต้นเดิมรอรดน้ำ: %+v", regrowing)
	}
	if weight <= 0 || len(harvest.Events) == 0 || !strings.Contains(harvest.Events[0].Text, fmt.Sprintf("%.2f กก.", float64(weight)/1000)) {
		t.Fatalf("ควรแจ้งน้ำหนักของผลผลิตที่เก็บเกี่ยว: %+v", harvest.Events)
	}
	if p.Inventory["morning_glory"] != 1 {
		t.Fatalf("โกดังควรมี 1 หน่วย ได้ %d", p.Inventory["morning_glory"])
	}
	if p.Stats.Harvested != 1 {
		t.Fatalf("สถิติเก็บเกี่ยว = %d, ต้องการ 1", p.Stats.Harvested)
	}
	e.Tick()
	if p.Plots[0] != regrowing {
		t.Fatalf("ต้นเดิมต้องรอน้ำก่อนโตอีกรอบ")
	}
	result = e.Do(p.ID, Action{Type: "harvest", Plot: 0})
	if len(result.Events) != 1 || result.Events[0].Kind != "error" || p.Stats.Harvested != 1 {
		t.Fatalf("เก็บซ้ำก่อนผลผลิตรอบใหม่โตต้องไม่ได้ผลผลิต")
	}
	coinsBefore = p.Coins
	e.Do(p.ID, Action{Type: "water", Plot: 0})
	for range 3 {
		e.Tick()
	}
	if plot := p.Plots[0]; plot.Stage != StageMature || plot.Regrowing || plot.WeightGrams <= 0 {
		t.Fatalf("รดน้ำต้นเดิมหนึ่งครั้งแล้วควรได้ผลผลิตรอบใหม่: %+v", plot)
	}
	p.Plots[0].Mutation = MutationNone
	e.Do(p.ID, Action{Type: "harvest", Plot: 0})
	if p.Stats.Harvested != 2 || p.Stats.Planted != 1 || p.Coins != coinsBefore {
		t.Fatalf("รอบสองควรเก็บจากต้นเดิมได้โดยไม่ต้องปลูกหรือจ่ายค่าเมล็ดซ้ำ")
	}
}

func TestHarvestCarrotClearsPlot(t *testing.T) {
	e, p := newTestEngine()
	p.Level = 3
	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "carrot"})
	for range 2 {
		e.Do(p.ID, Action{Type: "water", Plot: 0})
		for range 5 {
			e.Tick()
		}
	}
	e.Do(p.ID, Action{Type: "harvest", Plot: 0})
	e.Do(p.ID, Action{Type: "harvest", Plot: 0})
	if p.Plots[0] != (Plot{Index: 0}) || p.Stats.Harvested != 1 || p.Inventory["carrot"] == 0 {
		t.Fatalf("แครอทควรให้ผลผลิตครั้งเดียวแล้วคืนแปลงว่าง: %+v", p.Plots[0])
	}
}

func TestPumpkinRegrowthAfterReload(t *testing.T) {
	e, p := newTestEngine()
	p.Level = 6
	p.Coins = 500
	e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "sprinkler"})
	e.Do(p.ID, Action{Type: "place_sprinkler", X: -7.9, Z: -2.4})
	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "pumpkin"})
	for range 15 {
		e.Tick()
	}
	if plot := p.Plots[0]; plot.Stage != StageMature || plot.WeightGrams < 3000 || plot.WeightGrams > 30000 {
		t.Fatalf("ฟักทองที่โตแล้วควรหนัก 3–30 กก.: %+v", plot)
	}
	e.Do(p.ID, Action{Type: "harvest", Plot: 0})

	// จำลองเซฟที่เพิ่งบันทึกและเปิดเกมใหม่ สปริงเกอร์ต้องรดต้นเดิมต่อได้ตอนออฟไลน์
	p.UpdatedAt = time.Now().Add(-10 * time.Second).Unix()
	var saved Player
	if err := json.Unmarshal(e.Flush()[0].Raw, &saved); err != nil {
		t.Fatal(err)
	}
	if !saved.Plots[0].Regrowing {
		t.Fatalf("เซฟต้องเก็บสถานะต้นเดิมที่กำลังโตอีกรอบ")
	}
	reloaded := New([]*Player{&saved})
	state, _ := reloaded.Snapshot(p.ID)
	if plot := state.Plots[0]; plot.Stage != StageMature || plot.Regrowing || plot.WeightGrams < 3000 || len(state.Sprinklers) != 1 {
		t.Fatalf("สปริงเกอร์ควรช่วยให้ฟักทองรอบใหม่โตตอนออฟไลน์: %+v", plot)
	}
}

func TestRetiredSeedSaveCompatibility(t *testing.T) {
	const plantID = "sunflower"
	now := time.Now()
	saved := newPlayer(testPlayerID, now)
	saved.Level = MaxLevel
	saved.Plots[0] = Plot{Index: 0, PlantID: plantID, Stage: StageMature}
	saved.Inventory[plantID] = 1
	saved.Orders[0] = Order{ID: "ord-old", PlantID: plantID, Units: 1, RewardCoins: 20, ExpiresAt: now.Unix() + OrderTTL}
	e := New([]*Player{saved})
	e.now = func() time.Time { return now }
	if saved.Plots[0].WeightGrams <= 0 || saved.Plots[0].Regrowing {
		t.Fatalf("แปลงที่โตแล้วในเซฟเดิมควรได้รับน้ำหนักพร้อมเก็บ")
	}

	result := e.Do(testPlayerID, Action{Type: "plant", Plot: 1, PlantID: plantID})
	if result.State.Plots[1].PlantID != "" || result.State.Coins != StartCoins || len(result.Events) != 1 || result.Events[0].Kind != "error" {
		t.Fatalf("การปลูกเมล็ดที่เลิกขายต้องขึ้นข้อผิดพลาดโดยไม่เสียเหรียญหรือใช้แปลง")
	}

	result = e.Do(testPlayerID, Action{Type: "fulfill_order", OrderID: "ord-old"})
	if result.State.Coins != StartCoins+20 || len(result.State.Inventory) != 0 {
		t.Fatalf("ควรใช้ผลผลิตเดิมส่งออเดอร์เดิมได้")
	}

	result = e.Do(testPlayerID, Action{Type: "harvest", Plot: 0})
	if result.State.Plots[0].PlantID != "" || len(result.State.Inventory) != 1 || result.State.Inventory[0].PlantID != plantID {
		t.Fatalf("ควรเก็บเกี่ยวพืชในแปลงจากเซฟเดิมได้")
	}

	result = e.Do(testPlayerID, Action{Type: "sell", PlantID: plantID, Qty: 1})
	if result.State.Coins <= StartCoins+20 || len(result.State.Inventory) != 1 || result.State.Inventory[0].Units != 2 {
		t.Fatalf("ควรขายผลผลิตจากเซฟเดิมได้")
	}
}

func TestHarvestWithAutoSell(t *testing.T) {
	e, p := newTestEngine()
	p.AutoSell = true

	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})
	p.Plots[0].Stage = StageMature // ข้ามเวลาเพื่อทดสอบการขาย
	coinsBefore := p.Coins

	e.Do(p.ID, Action{Type: "harvest", Plot: 0})
	if p.Coins <= coinsBefore {
		t.Fatalf("ขายอัตโนมัติควรได้เหรียญเพิ่ม (ก่อน %d หลัง %d)", coinsBefore, p.Coins)
	}
	if len(p.Inventory) != 0 {
		t.Fatalf("ขายอัตโนมัติไม่ควรเหลือของในโกดัง")
	}
}

func TestHarvestGoldenPaysBonusWithAutoSellOff(t *testing.T) {
	e, p := newTestEngine()
	p.AutoSell = false
	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})
	p.Plots[0].Stage = StageMature
	p.Plots[0].Mutation = MutationGolden
	coinsBefore := p.Coins

	e.Do(p.ID, Action{Type: "harvest", Plot: 0})

	// ผักบุ้งขาย 20 → ทองคำมูลค่า 60, เก็บของ 1 หน่วย และได้โบนัสส่วนต่าง 40 ทันที
	if p.Inventory["morning_glory"] != 1 {
		t.Fatalf("ควรเก็บผลผลิตปกติ 1 หน่วยเข้าโกดัง (ได้ %d)", p.Inventory["morning_glory"])
	}
	if p.Coins != coinsBefore+40 {
		t.Fatalf("โบนัสทองคำควรเป็น +40 (ก่อน %d หลัง %d)", coinsBefore, p.Coins)
	}
}

func TestHarvestGiantDoublesUnitsWithoutBonus(t *testing.T) {
	e, p := newTestEngine()
	p.AutoSell = false
	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})
	p.Plots[0].Stage = StageMature
	p.Plots[0].Mutation = MutationGiant
	coinsBefore := p.Coins

	e.Do(p.ID, Action{Type: "harvest", Plot: 0})

	if p.Inventory["morning_glory"] != 2 {
		t.Fatalf("ยักษ์ควรได้ผลผลิต 2 หน่วย (ได้ %d)", p.Inventory["morning_glory"])
	}
	if p.Coins != coinsBefore {
		t.Fatalf("ยักษ์ไม่ควรจ่ายโบนัสเหรียญซ้ำ (coins %d → %d)", coinsBefore, p.Coins)
	}
}

func TestHarvestImmatureFails(t *testing.T) {
	e, p := newTestEngine()
	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})

	result := e.Do(p.ID, Action{Type: "harvest", Plot: 0})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("เก็บเกี่ยวต้นอ่อนควรได้ event error")
	}
}

func TestCannotAffordSeed(t *testing.T) {
	e, p := newTestEngine()
	p.Coins = 5

	result := e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("เหรียญไม่พอควรได้ event error")
	}
	if p.Plots[0].PlantID != "" {
		t.Fatalf("ไม่ควรปลูกได้เมื่อเหรียญไม่พอ")
	}
}

func TestLockedPlantByLevel(t *testing.T) {
	e, p := newTestEngine()

	result := e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "grape"})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("พืชที่ยังไม่ปลดล็อกควรปลูกไม่ได้")
	}
}

func TestSellFromInventory(t *testing.T) {
	e, p := newTestEngine()
	p.Inventory["morning_glory"] = 4
	coinsBefore := p.Coins

	e.Do(p.ID, Action{Type: "sell", PlantID: "morning_glory", Qty: 2})

	if p.Inventory["morning_glory"] != 2 {
		t.Fatalf("ควรเหลือ 2 หน่วย ได้ %d", p.Inventory["morning_glory"])
	}
	if p.Coins <= coinsBefore {
		t.Fatalf("การขายควรได้เหรียญเพิ่ม")
	}
}

func TestSellAllAndMarketPressure(t *testing.T) {
	e, p := newTestEngine()
	p.Inventory["morning_glory"] = 20
	before := p.MarketMultiplier("morning_glory")

	e.Do(p.ID, Action{Type: "sell_all"})

	if len(p.Inventory) != 0 {
		t.Fatalf("ขายทั้งหมดแล้วโกดังควรว่าง")
	}
	after := p.MarketMultiplier("morning_glory")
	if after >= before {
		t.Fatalf("ขายจำนวนมากควรกดราคาตลาดลง (ก่อน %v หลัง %v)", before, after)
	}
}

func TestFulfillOrder(t *testing.T) {
	e, p := newTestEngine()
	p.Inventory["morning_glory"] = 5
	p.Orders = []Order{{
		ID:            "ord-test",
		PlantID:       "morning_glory",
		Units:         3,
		RewardCoins:   250,
		RewardXP:      15,
		CustomerName:  "ป้าแดง ตลาดสด",
		CustomerEmoji: "👩‍🦰",
		ExpiresAt:     p.UpdatedAt + 100,
	}}
	coinsBefore := p.Coins
	xpBefore := p.XP

	e.Do(p.ID, Action{Type: "fulfill_order", OrderID: "ord-test"})

	if p.Coins != coinsBefore+250 {
		t.Fatalf("เหรียญหลังส่งออเดอร์ = %d, ต้องการ %d", p.Coins, coinsBefore+250)
	}
	if p.Inventory["morning_glory"] != 2 {
		t.Fatalf("ควรเหลือ 2 หน่วย ได้ %d", p.Inventory["morning_glory"])
	}
	if p.Stats.OrdersDone != 1 {
		t.Fatalf("จำนวนออเดอร์ที่ส่ง = %d, ต้องการ 1", p.Stats.OrdersDone)
	}
	if p.XP <= xpBefore && p.Level == 1 {
		t.Fatalf("ควรได้ XP จากออเดอร์")
	}
	if len(p.Orders) != OrderSlots {
		t.Fatalf("ควรมีออเดอร์ใหม่เติมเต็มช่อง (%d)", len(p.Orders))
	}
}

func TestClaimQuestGivesReward(t *testing.T) {
	e, p := newTestEngine()
	p.Quests = []Quest{{
		ID:          "quest-test",
		Kind:        QuestHarvest,
		Title:       "เก็บเกี่ยวพืช 6 ครั้ง",
		Target:      6,
		Progress:    6,
		RewardCoins: 150,
		RewardXP:    20,
	}}
	coinsBefore := p.Coins

	e.Do(p.ID, Action{Type: "claim_quest", QuestID: "quest-test"})

	if p.Coins != coinsBefore+150 {
		t.Fatalf("เหรียญหลังรับรางวัล = %d, ต้องการ %d", p.Coins, coinsBefore+150)
	}
	if len(p.Quests) != QuestSlots {
		t.Fatalf("ควรมีภารกิจใหม่แทนที่ (%d)", len(p.Quests))
	}
}

func TestCannotClaimUnfinishedQuest(t *testing.T) {
	e, p := newTestEngine()
	e.Do(p.ID, Action{Type: "claim_quest", QuestID: p.Quests[0].ID})
	// ถ้าภารกิจบังเอิญเสร็จทันที (progress 0) ต้องไม่ได้รับเหรียญผิดปกติ
	if p.Quests[0].Progress >= p.Quests[0].Target && p.Quests[0].Target > 0 {
		t.Fatalf("ภารกิจใหม่ไม่ควรเสร็จทันที")
	}
}

func TestUnlockPlot(t *testing.T) {
	e, p := newTestEngine()
	p.Coins = 10_000
	before := len(p.Plots)

	e.Do(p.ID, Action{Type: "unlock_plot", Plot: before})

	if len(p.Plots) != before+1 {
		t.Fatalf("จำนวนแปลง = %d, ต้องการ %d", len(p.Plots), before+1)
	}
	if p.Coins >= 10_000 {
		t.Fatalf("ควรถูกหักเหรียญจากการเปิดแปลง")
	}
}

func TestUnlockPlotRejectsWrongIndex(t *testing.T) {
	e, p := newTestEngine()
	p.Coins = 10_000
	before := len(p.Plots)

	result := e.Do(p.ID, Action{Type: "unlock_plot", Plot: before + 3})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("เปิดแปลงผิดคิวควรถูกปฏิเสธ: %+v", result.Events)
	}
	if len(p.Plots) != before || p.Coins != 10_000 {
		t.Fatalf("คำสั่งที่ผิดไม่ควรเปลี่ยนจำนวนแปลงหรือเหรียญ")
	}
}

func TestClaimHelpOnlyWhenStuck(t *testing.T) {
	e, p := newTestEngine()
	now := p.UpdatedAt

	// มีเงินเกินสำรอง → ขอไม่ได้
	result := e.Do(p.ID, Action{Type: "claim_help"})
	if len(result.Events) == 0 || result.Events[0].Kind != "info" {
		t.Fatalf("มีเงินอยู่ควรได้ event info: %+v", result.Events)
	}
	if p.Coins != StartCoins {
		t.Fatalf("ไม่ควรได้เมล็ดฟรีเมื่อยังมีเงิน")
	}

	// เงินหมดและไม่มีพืช/ของ → ขอได้
	p.Coins = 0
	result = e.Do(p.ID, Action{Type: "claim_help"})
	if len(result.Events) == 0 || result.Events[0].Kind != "success" {
		t.Fatalf("ผู้เล่นติดตายควรขอเมล็ดฟรีได้: %+v", result.Events)
	}
	if p.Coins != MinSeedReserve {
		t.Fatalf("ควรได้เงินสำรอง %d (ได้ %d)", MinSeedReserve, p.Coins)
	}
	if p.LastHelpAt != now {
		t.Fatalf("ควรบันทึกเวลาขอความช่วยเหลือ (%d, ต้องการ %d)", p.LastHelpAt, now)
	}

	// ใช้เงินหมดอีกครั้งทันที → ติดคูลดาวน์
	p.Coins = 0
	result = e.Do(p.ID, Action{Type: "claim_help"})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("ขอซ้ำทันทีควรติดคูลดาวน์: %+v", result.Events)
	}
	if p.Coins != 0 {
		t.Fatalf("ติดคูลดาวน์ไม่ควรได้เงิน")
	}

	// มีพืชอยู่ในแปลง → ไม่ถือว่าติดตาย
	p.Coins = 0
	p.LastHelpAt = 0
	p.Plots[0] = Plot{PlantID: "morning_glory", Stage: StageSeed}
	result = e.Do(p.ID, Action{Type: "claim_help"})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("ยังมีพืชอยู่ควรขอเมล็ดฟรีไม่ได้: %+v", result.Events)
	}
}

func TestHelpReadyInState(t *testing.T) {
	e, p := newTestEngine()
	state, _ := e.Snapshot(p.ID)
	if state.HelpReady {
		t.Fatalf("ผู้เล่นมีเงินเริ่มต้นไม่ควรเห็นปุ่มขอเมล็ดฟรีพร้อมใช้")
	}

	p.Coins = 0
	p.LastHelpAt = 0
	state, _ = e.Snapshot(p.ID)
	if !state.HelpReady {
		t.Fatalf("ผู้เล่นเงินหมดและไม่มีพืชควรเห็นปุ่มขอเมล็ดฟรี")
	}
}

func TestSpendingMustKeepSeedReserve(t *testing.T) {
	e, p := newTestEngine()
	p.Coins = 320 // เท่าราคาสปริงเกอร์พอดี

	result := e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "sprinkler"})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("ซื้อจนหมดไม่เหลือเงินซื้อเมล็ดควรถูกปฏิเสธ: %+v", result.Events)
	}
	if p.Coins != 320 || p.SprinklerStock != 0 {
		t.Fatalf("คำสั่งที่ถูกปฏิเสธไม่ควรหักเหรียญหรือเพิ่มของ")
	}

	// มีพืชอยู่ในสวน → ไม่ต้องกันเงินสำรอง
	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})
	p.Coins = 320
	result = e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "sprinkler"})
	if len(result.Events) == 0 || result.Events[0].Kind != "success" {
		t.Fatalf("มีพืชอยู่ควรซื้อได้แม้เหลือ 0: %+v", result.Events)
	}
	if p.SprinklerStock != 1 {
		t.Fatalf("ควรได้สปริงเกอร์ 1 ตัว")
	}
}

func TestPlayerCapRejectsNewPlayers(t *testing.T) {
	e, _ := newTestEngine()
	e.maxPlayers = 1

	if _, ok := e.Snapshot("ffffffffffffffffffffffffffffffff"); ok {
		t.Fatalf("ผู้เล่นใหม่ควรถูกปฏิเสธเมื่อเซิร์ฟเวอร์เต็ม")
	}
	if result := e.Do("eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", Action{Type: "claim_help"}); result.Ok {
		t.Fatalf("action ของผู้เล่นใหม่ควรถูกปฏิเสธเมื่อเต็ม")
	}
	if result := e.Reset("dddddddddddddddddddddddddddddddd"); result.Ok {
		t.Fatalf("reset ของผู้เล่นใหม่ควรถูกปฏิเสธเมื่อเต็ม")
	}
	if e.Count() != 1 {
		t.Fatalf("จำนวนผู้เล่นต้องคงที่ (ได้ %d)", e.Count())
	}
}

func TestBuyUpgradeAndEffects(t *testing.T) {
	e, p := newTestEngine()
	p.Coins = 10_000

	e.Do(p.ID, Action{Type: "buy_upgrade", Upgrade: "fertilizer"})
	e.Do(p.ID, Action{Type: "buy_upgrade", Upgrade: "market_license"})
	e.Do(p.ID, Action{Type: "buy_upgrade", Upgrade: "seed_discount"})

	if p.Upgrades["fertilizer"] != 1 || p.Upgrades["market_license"] != 1 || p.Upgrades["seed_discount"] != 1 {
		t.Fatalf("อัปเกรดไม่ถูกบันทึก: %v", p.Upgrades)
	}
	if p.GrowthSpeed() <= 1 {
		t.Fatalf("ปุ๋ยควรเพิ่มความเร็วเติบโต")
	}
	if p.SellBonus() <= 1 {
		t.Fatalf("ใบอนุญาตตลาดควรเพิ่มราคาขาย")
	}
	if p.SeedDiscount() >= 1 {
		t.Fatalf("ส่วนลดเมล็ดควรลดราคาซื้อ")
	}
}

func TestLevelUpUnlocksPlants(t *testing.T) {
	e, p := newTestEngine()
	events := []Event{}

	e.addXP(p, 200, &events)

	if p.Level < 2 {
		t.Fatalf("ควรขึ้นเลเวลอย่างน้อย 2 ได้ %d", p.Level)
	}
	found := false
	for _, ev := range events {
		if ev.Kind == "level" {
			found = true
		}
	}
	if !found {
		t.Fatalf("ควรมี event เลเวลอัป")
	}
}

func TestStateSnapshot(t *testing.T) {
	e, p := newTestEngine()
	p.Inventory["morning_glory"] = 2
	p.Quests[0].Progress = p.Quests[0].Target

	state, ok := e.Snapshot(p.ID)
	if !ok {
		t.Fatalf("ต้องได้ state")
	}
	if state.UnlockedPlots != len(p.Plots) {
		t.Fatalf("unlockedPlots = %d, ต้องการ %d", state.UnlockedPlots, len(p.Plots))
	}
	if state.PlotCost <= 0 {
		t.Fatalf("plotCost ต้องมากกว่า 0")
	}
	if state.InventoryValue <= 0 {
		t.Fatalf("มูลค่าโกดังต้องมากกว่า 0")
	}
	if !state.Quests[0].Ready {
		t.Fatalf("ภารกิจที่ทำครบต้องมี Ready = true")
	}
}

func TestOfflineProgressOnLoad(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	saved := newPlayer(testPlayerID, now)
	saved.Plots[0] = Plot{PlantID: "morning_glory", Stage: StageSeed, Progress: 0, Watered: true}
	saved.UpdatedAt = now.Add(-3 * time.Second).Unix()

	e := New([]*Player{saved})
	e.now = func() time.Time { return now }

	if saved.Plots[0].Progress < 2 {
		t.Fatalf("ควรเดินเวลา offline ต่อ ได้ progress %v", saved.Plots[0].Progress)
	}
}

func TestFlushReturnsJSONAndCommitClearsDirty(t *testing.T) {
	e, p := newTestEngine()

	pending := e.Flush()
	if len(pending) != 1 || pending[0].ID != p.ID {
		t.Fatalf("Flush ควรคืนข้อมูลของผู้เล่นที่ถูกแก้ไข (ได้ %+v)", pending)
	}
	save := pending[0]
	if save.Revision != p.Revision {
		t.Fatalf("revision ใน save = %d, ต้องการ %d", save.Revision, p.Revision)
	}

	var decoded Player
	if err := json.Unmarshal(save.Raw, &decoded); err != nil {
		t.Fatalf("ข้อมูลที่ Flush ควรเป็น JSON ที่ถูกต้อง: %v", err)
	}
	if decoded.ID != p.ID || decoded.Coins != p.Coins {
		t.Fatalf("ข้อมูลที่ Flush ไม่ตรงกับผู้เล่น")
	}

	// ยังไม่ Commit → ต้องยัง dirty
	if len(e.Flush()) != 1 {
		t.Fatalf("ก่อน Commit ข้อมูลต้องยังค้างให้บันทึก")
	}
	e.Commit(p.ID, save.Revision)
	if len(e.Flush()) != 0 {
		t.Fatalf("หลัง Commit ต้องไม่มีข้อมูลค้าง")
	}

	// action ใหม่ต้องทำให้ dirty และ revision เพิ่ม
	revisionBefore := p.Revision
	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})
	if p.Revision <= revisionBefore {
		t.Fatalf("action ต้องเพิ่ม revision (ก่อน %d หลัง %d)", revisionBefore, p.Revision)
	}
	pending = e.Flush()
	if len(pending) != 1 {
		t.Fatalf("หลังมี action ควรมีข้อมูลให้บันทึกอีกครั้ง (ได้ %d)", len(pending))
	}

	// Commit ด้วย revision เก่าต้องไม่ล้าง dirty (state ใหม่กว่ารอบที่เขียน)
	e.Commit(p.ID, save.Revision)
	if len(e.Flush()) != 1 {
		t.Fatalf("Commit revision เก่าต้องไม่ล้าง dirty")
	}
	e.Commit(p.ID, pending[0].Revision)
	if len(e.Flush()) != 0 {
		t.Fatalf("Commit revision ล่าสุดต้องล้าง dirty")
	}
}

// --- ระบบอุปกรณ์และสปริงเกอร์ ---

func TestWaterRequiresWateringCan(t *testing.T) {
	e, p := newTestEngine()
	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})

	// สถานะผิดปกติ (save ถูกแก้มือให้ไม่มีบัว) ต้องยังรดน้ำไม่ได้
	delete(p.Equipment, "watering_can")
	for _, action := range []Action{
		{Type: "water", Plot: 0},
		{Type: "water_all"},
	} {
		result := e.Do(p.ID, action)
		if len(result.Events) == 0 || result.Events[0].Kind != "error" {
			t.Fatalf("%s ควรถูกปฏิเสธถ้าไม่มีบัวรดน้ำ: %+v", action.Type, result.Events)
		}
	}
	if p.Plots[0].Watered {
		t.Fatalf("ไม่มีบัวรดน้ำแต่แปลงถูกรดน้ำ")
	}
}

func TestWateringCanIsFreeFromStart(t *testing.T) {
	e, p := newTestEngine()
	coinsBefore := p.Coins

	if !p.OwnsEquipment("watering_can") {
		t.Fatalf("ผู้เล่นใหม่ต้องมีบัวรดน้ำ")
	}

	// ซื้อซ้ำต้องไม่เสียเหรียญ และได้ event info
	result := e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "watering_can"})
	if p.Coins != coinsBefore {
		t.Fatalf("บัวรดน้ำต้องฟรี (ก่อน %d หลัง %d)", coinsBefore, p.Coins)
	}
	if len(result.Events) == 0 || result.Events[0].Kind != "info" {
		t.Fatalf("ซื้อบัวที่มีอยู่แล้วควรได้ event info: %+v", result.Events)
	}

	// รดน้ำได้ทันทีโดยไม่ต้องซื้ออะไร
	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})
	e.Do(p.ID, Action{Type: "water", Plot: 0})
	if !p.Plots[0].Watered {
		t.Fatalf("มีบัวรดน้ำแล้วแต่รดน้ำไม่ได้")
	}
	if p.Stats.Watered != 1 {
		t.Fatalf("สถิติรดน้ำ = %d, ต้องการ 1", p.Stats.Watered)
	}
}

func TestBuySprinklerStockAndCap(t *testing.T) {
	e, p := newTestEngine()
	p.Coins = 100_000

	e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "sprinkler"})
	if p.SprinklerStock != 1 {
		t.Fatalf("สต็อกสปริงเกอร์ = %d, ต้องการ 1", p.SprinklerStock)
	}

	for i := 0; i < 20; i++ {
		e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "sprinkler"})
	}
	if p.SprinklerTotal() != SprinklerMax {
		t.Fatalf("สปริงเกอร์รวม = %d, ต้องการ %d", p.SprinklerTotal(), SprinklerMax)
	}
	if p.SprinklerStock > SprinklerMax {
		t.Fatalf("สต็อกเกินเพดาน: %d", p.SprinklerStock)
	}

	// ซื้อเพิ่มอีกต้องไม่เสียเหรียญ
	coinsBefore := p.Coins
	result := e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "sprinkler"})
	if p.Coins != coinsBefore {
		t.Fatalf("ซื้อเกินเพดานไม่ควรเสียเหรียญ")
	}
	if len(result.Events) == 0 || result.Events[0].Kind != "info" {
		t.Fatalf("ซื้อเกินเพดานควรได้ event info: %+v", result.Events)
	}
}

func TestPlaceSprinklerRules(t *testing.T) {
	e, p := newTestEngine()
	p.Coins = 100_000
	giveAllPlots(p)

	// ยังไม่มีสต็อก → วางไม่ได้
	result := e.Do(p.ID, Action{Type: "place_sprinkler", X: 7.9, Z: -2.4})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("ไม่มีสต็อกควรวางไม่ได้: %+v", result.Events)
	}

	e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "sprinkler"})

	// นอกเขตรั้ว
	result = e.Do(p.ID, Action{Type: "place_sprinkler", X: 12, Z: 0})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("วางนอกเขตรั้วควรถูกปฏิเสธ: %+v", result.Events)
	}

	// ทับกลางแปลง (แปลง index 5 อยู่ที่ x=6, z=-4.8)
	result = e.Do(p.ID, Action{Type: "place_sprinkler", X: 6, Z: -4.8})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("วางทับแปลงควรถูกปฏิเสธ: %+v", result.Events)
	}

	// พิกัด NaN ต้องไม่หลุดเข้าไปได้
	n := math.NaN()
	result = e.Do(p.ID, Action{Type: "place_sprinkler", X: n, Z: 0})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("พิกัด NaN ควรถูกปฏิเสธ: %+v", result.Events)
	}
	if len(p.Sprinklers) != 0 {
		t.Fatalf("คำสั่งที่ผิดไม่ควรวางสปริงเกอร์")
	}

	// ตำแหน่งถูกต้อง → วางสำเร็จ
	e.Do(p.ID, Action{Type: "place_sprinkler", X: 7.9, Z: -2.4})
	if len(p.Sprinklers) != 1 {
		t.Fatalf("ควรวางสปริงเกอร์ได้ 1 ตัว (ได้ %d)", len(p.Sprinklers))
	}
	if p.SprinklerStock != 0 {
		t.Fatalf("สต็อกควรลดเหลือ 0 (ได้ %d)", p.SprinklerStock)
	}
	if p.Sprinklers[0].ID == "" {
		t.Fatalf("สปริงเกอร์ต้องมี id")
	}
	idBefore := p.Sprinklers[0].ID

	// ชิดตัวเดิมเกินไป (ห่าง 1.4 < 1.6)
	e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "sprinkler"})
	result = e.Do(p.ID, Action{Type: "place_sprinkler", X: 7.9, Z: -1.0})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("วางชิดสปริงเกอร์เดิมควรถูกปฏิเสธ: %+v", result.Events)
	}
	if len(p.Sprinklers) != 1 || p.Sprinklers[0].ID != idBefore {
		t.Fatalf("คำสั่งที่ผิดไม่ควรเปลี่ยนรายการสปริงเกอร์")
	}

	// วางอีกฝั่งได้ (ห่างพอ)
	e.Do(p.ID, Action{Type: "place_sprinkler", X: -7.9, Z: -2.4})
	if len(p.Sprinklers) != 2 {
		t.Fatalf("ควรวางสปริงเกอร์ได้ 2 ตัว (ได้ %d)", len(p.Sprinklers))
	}
	if p.Sprinklers[1].ID == idBefore {
		t.Fatalf("id สปริงเกอร์ต้องไม่ซ้ำ")
	}
}

func TestSprinklerAutoWatersInRadius(t *testing.T) {
	e, p := newTestEngine()
	p.Coins = 100_000
	giveAllPlots(p)

	e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "sprinkler"})
	e.Do(p.ID, Action{Type: "place_sprinkler", X: 7.9, Z: -2.4})
	if len(p.Sprinklers) != 1 {
		t.Fatalf("เตรียมสปริงเกอร์ไม่สำเร็จ")
	}

	// แปลง 5 (x=6, z=-4.8) อยู่ในรัศมี / แปลง 0 (x=-6, z=-4.8) อยู่นอก
	e.Do(p.ID, Action{Type: "plant", Plot: 5, PlantID: "morning_glory"})
	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})

	e.Tick()

	if !p.Plots[5].Watered {
		t.Fatalf("แปลงในรัศมีสปริงเกอร์ควรถูกรดน้ำอัตโนมัติ")
	}
	if p.Plots[5].Progress <= 0 {
		t.Fatalf("แปลงที่ถูกรดควรเริ่มโต (progress = %v)", p.Plots[5].Progress)
	}
	if p.Plots[0].Watered {
		t.Fatalf("แปลงนอกรัศมีไม่ควรถูกรดน้ำ")
	}
	if p.Plots[0].Progress != 0 {
		t.Fatalf("แปลงนอกรัศมีไม่ควรโต (progress = %v)", p.Plots[0].Progress)
	}
}

func TestPickupSprinklerReturnsStock(t *testing.T) {
	e, p := newTestEngine()
	p.Coins = 100_000
	giveAllPlots(p)

	e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "sprinkler"})
	e.Do(p.ID, Action{Type: "place_sprinkler", X: 7.9, Z: -2.4})
	e.Do(p.ID, Action{Type: "plant", Plot: 5, PlantID: "morning_glory"})
	e.Tick()
	if !p.Plots[5].Watered {
		t.Fatalf("ควรถูกรดน้ำก่อนเก็บสปริงเกอร์")
	}

	id := p.Sprinklers[0].ID
	result := e.Do(p.ID, Action{Type: "pickup_sprinkler", SprinklerID: id})
	if len(result.Events) == 0 || result.Events[0].Kind != "success" {
		t.Fatalf("เก็บสปริงเกอร์ควรสำเร็จ: %+v", result.Events)
	}
	if len(p.Sprinklers) != 0 {
		t.Fatalf("ควรไม่มีสปริงเกอร์วางอยู่")
	}
	if p.SprinklerStock != 1 {
		t.Fatalf("สต็อกควรได้คืน 1 (ได้ %d)", p.SprinklerStock)
	}

	// เก็บแล้วต้องไม่รดน้ำอัตโนมัติอีก
	p.Plots[5].Watered = false
	p.Plots[5].Progress = 0
	e.Tick()
	if p.Plots[5].Watered || p.Plots[5].Progress != 0 {
		t.Fatalf("หลังเก็บสปริงเกอร์แล้วไม่ควรมี auto-water")
	}

	// เก็บ id ที่ไม่มีอยู่จริงต้อง fail
	result = e.Do(p.ID, Action{Type: "pickup_sprinkler", SprinklerID: "spr-missing"})
	if len(result.Events) == 0 || result.Events[0].Kind != "error" {
		t.Fatalf("เก็บสปริงเกอร์ที่ไม่มีควร fail: %+v", result.Events)
	}
}

func TestStateCopiesEquipmentAndSprinklers(t *testing.T) {
	e, p := newTestEngine()
	p.Coins = 100_000
	giveAllPlots(p)
	e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "watering_can"})
	e.Do(p.ID, Action{Type: "buy_equipment", Equipment: "sprinkler"})
	e.Do(p.ID, Action{Type: "place_sprinkler", X: 7.9, Z: -2.4})

	state, ok := e.Snapshot(p.ID)
	if !ok {
		t.Fatalf("ต้องได้ state")
	}
	if len(state.Sprinklers) != 1 {
		t.Fatalf("state ควรมีสปริงเกอร์ 1 ตัว (ได้ %d)", len(state.Sprinklers))
	}
	if state.SprinklerMax != SprinklerMax {
		t.Fatalf("sprinklerMax = %d, ต้องการ %d", state.SprinklerMax, SprinklerMax)
	}
	if !state.Equipment["watering_can"] {
		t.Fatalf("state ควรบอกว่ามีบัวรดน้ำ")
	}

	// แก้สำเนาแล้วห้ามกระทบ Player
	state.Equipment["watering_can"] = false
	state.Equipment["sprinkler"] = true
	state.Sprinklers[0].X = 0
	state.Sprinklers = append(state.Sprinklers, Sprinkler{ID: "spr-extra", X: 1, Z: 1})

	if !p.OwnsEquipment("watering_can") {
		t.Fatalf("state ต้องไม่แชร์ map กับ Player")
	}
	if p.Equipment["sprinkler"] {
		t.Fatalf("state ต้องไม่เพิ่ม key ลง map ของ Player")
	}
	if p.Sprinklers[0].X != 7.9 {
		t.Fatalf("state ต้องไม่แชร์ slice กับ Player (x = %v)", p.Sprinklers[0].X)
	}
	if len(p.Sprinklers) != 1 {
		t.Fatalf("state ต้องไม่แชร์ backing array กับ Player")
	}
}

func TestLoadLegacySaveWithoutEquipment(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	raw := []byte(`{
		"id": "` + testPlayerID + `",
		"createdAt": 1699999999,
		"updatedAt": 1700000000,
		"coins": 500,
		"level": 1,
		"plots": [{"index": 0}],
		"market": {},
		"seq": 4
	}`)

	var saved Player
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatalf("save เก่าต้องอ่านได้: %v", err)
	}

	e := New([]*Player{&saved})
	e.now = func() time.Time { return now }
	p := e.players[testPlayerID]

	if p.Equipment == nil {
		t.Fatalf("save เก่าต้องได้ Equipment เป็น map ไม่ใช่ nil")
	}
	if !p.OwnsEquipment("watering_can") {
		t.Fatalf("save เก่าต้องได้บัวรดน้ำฟรีเพื่อกัน softlock")
	}
	if len(p.Equipment) != 1 {
		t.Fatalf("save เก่าควรมีเฉพาะบัวรดน้ำ (ได้ %v)", p.Equipment)
	}
	if p.SprinklerTotal() != 0 {
		t.Fatalf("save เก่าไม่ควรมีสปริงเกอร์")
	}

	state, _ := e.Snapshot(testPlayerID)
	if state.Equipment == nil || !state.Equipment["watering_can"] {
		t.Fatalf("state ต้องมี equipment พร้อมบัวรดน้ำ")
	}
	if state.SprinklerMax != SprinklerMax {
		t.Fatalf("state ต้องส่ง sprinklerMax = %d", SprinklerMax)
	}
}

func TestNormalizeReclaimsInvalidSprinklers(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	p := newPlayer(testPlayerID, now)
	p.Sprinklers = []Sprinkler{
		{ID: "spr-1", X: 100, Z: 0},          // นอกเขตรั้ว → คืนสต็อก
		{ID: "", X: 7.9, Z: -2.4},            // ไม่มี id → เติมให้
		{ID: "", X: -7.9, Z: -2.4},           // ไม่มี id → ต้องไม่ซ้ำกัน
		{ID: "spr-1", X: 7.9, Z: 5.6},        // id ซ้ำ → เติมใหม่
		{ID: "spr-nan", X: math.NaN(), Z: 0}, // NaN → คืนสต็อก
	}
	p.SprinklerStock = -3

	normalize(p)

	if len(p.Sprinklers) != 3 {
		t.Fatalf("ควรเหลือสปริงเกอร์ที่ตำแหน่งใช้ได้ 3 ตัว (ได้ %d)", len(p.Sprinklers))
	}
	if p.SprinklerStock != 2 {
		t.Fatalf("สต็อกควรได้คืน 2 (ได้ %d)", p.SprinklerStock)
	}
	seen := map[string]bool{}
	for _, s := range p.Sprinklers {
		if s.ID == "" {
			t.Fatalf("สปริงเกอร์ต้องมี id")
		}
		if seen[s.ID] {
			t.Fatalf("id สปริงเกอร์ซ้ำ: %s", s.ID)
		}
		seen[s.ID] = true
	}

	// save ที่แก้มือให้มีเกินเพดาน → ต้องถูกตัดให้ไม่เกิน SprinklerMax
	p.Sprinklers = nil
	for i := 0; i < 20; i++ {
		p.Sprinklers = append(p.Sprinklers, Sprinkler{ID: fmt.Sprintf("x-%d", i), X: 7.9, Z: -2.4})
	}
	p.SprinklerStock = 10
	normalize(p)
	if p.SprinklerTotal() > SprinklerMax {
		t.Fatalf("สปริงเกอร์รวมต้องไม่เกิน %d (ได้ %d)", SprinklerMax, p.SprinklerTotal())
	}
	if len(p.Sprinklers) > SprinklerMax {
		t.Fatalf("จำนวนที่วางต้องไม่เกิน %d (ได้ %d)", SprinklerMax, len(p.Sprinklers))
	}
}

// TestTickMarksDirty ตรวจว่า Tick ที่พืชกำลังโต mark dirty เพื่อให้บันทึกความคืบหน้า
// (ก่อนหน้านี้ Flush หลัง Tick ว่างเปล่า ทำให้การโต/ตลาด/ออเดอร์ที่เกิดจาก game loop
// ไม่เคยถูกเขียนลงดิสก์ถ้าผู้เล่นไม่ทำ action)
func TestTickMarksDirty(t *testing.T) {
	e, p := newTestEngine()

	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})
	e.Do(p.ID, Action{Type: "water", Plot: 0})

	// ล้างธง dirty ที่เกิดจาก action จนหมดก่อน — เหลือแต่ผลของ Tick เท่านั้น
	flushAndCommit(e)
	if out := e.Flush(); len(out) != 0 {
		t.Fatalf("ก่อน Tick ต้องไม่มีข้อมูลค้าง (ได้ %d)", len(out))
	}

	e.Tick()

	out := e.Flush()
	if len(out) != 1 || out[0].ID != p.ID {
		t.Fatalf("Tick ที่พืชกำลังโตต้อง mark dirty เพื่อให้ autosave เขียนลงดิสก์")
	}

	var saved Player
	if err := json.Unmarshal(out[0].Raw, &saved); err != nil {
		t.Fatalf("ข้อมูลที่ Flush ต้องเป็น JSON ที่ถูกต้อง: %v", err)
	}
	if saved.Plots[0].Progress <= 0 {
		t.Fatalf("ข้อมูลที่บันทึกต้องมีความคืบหน้าการเติบโต (progress = %v)", saved.Plots[0].Progress)
	}
}

func TestTickCompensatesElapsedTime(t *testing.T) {
	e, p := newTestEngine()
	e.Do(p.ID, Action{Type: "plant", Plot: 0, PlantID: "morning_glory"})
	e.Do(p.ID, Action{Type: "water", Plot: 0})

	base := time.Unix(1_700_000_000, 0)
	e.now = func() time.Time { return base }
	e.lastTick = base

	// game loop มาช้า 3 วินาที → ต้องเดิน 3 step ในครั้งเดียว
	e.now = func() time.Time { return base.Add(3 * time.Second) }
	e.Tick()

	if p.Plots[0].Progress != 3 {
		t.Fatalf("Tick ต้องชดเชย 3 วินาที (progress = %v)", p.Plots[0].Progress)
	}
}

func TestSchemaVersionSet(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)

	// ผู้เล่นใหม่ต้องมีรุ่น schema ตั้งแต่เริ่ม
	p := newPlayer(testPlayerID, now)
	if p.SchemaVersion != CurrentSchemaVersion {
		t.Fatalf("ผู้เล่นใหม่ต้องมี schemaVersion = %d ได้ %d", CurrentSchemaVersion, p.SchemaVersion)
	}

	// save ยุคแรก (ไม่มี schemaVersion) ผ่าน normalize แล้วต้องเป็นรุ่นปัจจุบัน
	legacy := newPlayer(testPlayerID, now)
	legacy.SchemaVersion = 0
	normalize(legacy)
	if legacy.SchemaVersion != CurrentSchemaVersion {
		t.Fatalf("save เก่าหลัง normalize ต้องได้ schemaVersion = %d ได้ %d", CurrentSchemaVersion, legacy.SchemaVersion)
	}

	// save เก่าจากไฟล์ JSON จริงที่ไม่มี field schemaVersion ก็ต้อง normalize ได้
	raw := []byte(`{"id": "` + testPlayerID + `", "coins": 222, "seq": 4}`)
	var decoded Player
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("save เก่าต้องอ่านได้: %v", err)
	}
	normalize(&decoded)
	if decoded.SchemaVersion != CurrentSchemaVersion {
		t.Fatalf("save จาก JSON ที่ไม่มี schemaVersion ต้องถูกเติมเป็น %d ได้ %d", CurrentSchemaVersion, decoded.SchemaVersion)
	}
	if decoded.Coins != 222 {
		t.Fatalf("ข้อมูลเดิมต้องคงอยู่ (coins = %d)", decoded.Coins)
	}
}
