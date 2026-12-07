package game

import (
	"fmt"
	"math"

	"growagarden/internal/catalog"
)

// apply ตรวจสอบและดำเนินการตามคำสั่งของผู้เล่น
// ข้อผิดพลาดเชิงกติกา (เหรียญไม่พอ, แปลงไม่ว่าง) จะไม่ทำให้ HTTP error
// แต่ส่งกลับเป็น event ชนิด error เพื่อให้ UI แสดง toast
func (e *Engine) apply(p *Player, a Action, events *[]Event) {
	switch a.Type {
	case "plant":
		e.doPlant(p, a, events)
	case "water":
		e.doWater(p, a, events)
	case "water_all":
		e.doWaterAll(p, events)
	case "harvest":
		e.doHarvest(p, a, events)
	case "clear":
		e.doClear(p, a, events)
	case "sell":
		e.doSell(p, a, events)
	case "sell_all":
		e.doSellAll(p, events)
	case "fulfill_order":
		e.doFulfillOrder(p, a, events)
	case "decline_order":
		e.doDeclineOrder(p, a, events)
	case "buy_upgrade":
		e.doBuyUpgrade(p, a, events)
	case "unlock_plot":
		e.doUnlockPlot(p, a, events)
	case "claim_quest":
		e.doClaimQuest(p, a, events)
	case "claim_help":
		e.doClaimHelp(p, events)
	case "buy_equipment":
		e.doBuyEquipment(p, a, events)
	case "place_sprinkler":
		e.doPlaceSprinkler(p, a, events)
	case "pickup_sprinkler":
		e.doPickupSprinkler(p, a, events)
	case "set_auto_sell":
		p.AutoSell = a.Value
		if a.Value {
			info(events, "เปิดขายอัตโนมัติ: เก็บเกี่ยวแล้วขายทันที", "💰")
		} else {
			info(events, "ปิดขายอัตโนมัติ: พืชจะเข้าโกดังเพื่อส่งออเดอร์", "📦")
		}
	default:
		fail(events, "คำสั่งไม่ถูกต้อง", "❓")
	}
}

func (e *Engine) doPlant(p *Player, a Action, events *[]Event) {
	if a.Plot < 0 || a.Plot >= len(p.Plots) {
		fail(events, "แปลงนี้ยังไม่ปลดล็อก", "🔒")
		return
	}
	plot := &p.Plots[a.Plot]
	if plot.PlantID != "" {
		fail(events, "มีพืชปลูกอยู่แล้วนะ!", "🌱")
		return
	}
	plant, ok := catalog.Get(a.PlantID)
	if !ok {
		fail(events, "ไม่พบเมล็ดพันธุ์นี้", "❓")
		return
	}
	if plant.Retired {
		fail(events, fmt.Sprintf("ร้านเมล็ดพันธุ์เลิกขาย %s แล้ว", plant.Name), "🌱")
		return
	}
	if p.Level < plant.UnlockLevel {
		fail(events, fmt.Sprintf("ต้องถึงเลเวล %d จึงจะปลูก %s ได้", plant.UnlockLevel, plant.Name), "🔒")
		return
	}
	price := p.BuyPrice(plant)
	if p.Coins < price {
		fail(events, fmt.Sprintf("เหรียญไม่พอ! ต้องใช้ %d เหรียญ", price), "💸")
		return
	}

	p.Coins -= price
	*plot = Plot{Index: plot.Index, PlantID: plant.ID, Stage: StageSeed, PlantedAt: p.UpdatedAt}
	p.Stats.Planted++
	bumpQuest(p, QuestPlant, 1)

	*events = append(*events, Event{
		Kind: "success", Text: fmt.Sprintf("ปลูก %s แล้ว -%d 💰", plant.Name, price),
		Icon: "🌱", PlantID: plant.ID,
	})
}

func (e *Engine) doWater(p *Player, a Action, events *[]Event) {
	if !p.OwnsEquipment("watering_can") {
		fail(events, "ต้องซื้อบัวรดน้ำที่ร้านอุปกรณ์ก่อนนะ", "🚿")
		return
	}
	if a.Plot < 0 || a.Plot >= len(p.Plots) {
		fail(events, "แปลงนี้ยังไม่ปลดล็อก", "🔒")
		return
	}
	plot := &p.Plots[a.Plot]
	if plot.PlantID == "" {
		info(events, "แปลงว่าง ปลูกเมล็ดพันธุ์ก่อนนะ", "🕳️")
		return
	}
	if plot.Stage >= StageMature {
		info(events, "พืชโตเต็มที่แล้ว กดเก็บเกี่ยวได้เลย", "🧺")
		return
	}
	if plot.Watered {
		info(events, "แปลงนี้รดน้ำแล้ว", "💧")
		return
	}
	plant, _ := catalog.Get(plot.PlantID)
	plot.Watered = true
	p.Stats.Watered++
	success(events, fmt.Sprintf("รดน้ำ %s แล้ว", plant.Name), "💧")
}

func (e *Engine) doWaterAll(p *Player, events *[]Event) {
	if !p.OwnsEquipment("watering_can") {
		fail(events, "ต้องซื้อบัวรดน้ำที่ร้านอุปกรณ์ก่อนนะ", "🚿")
		return
	}
	count := 0
	for i := range p.Plots {
		plot := &p.Plots[i]
		if plot.PlantID == "" || plot.Stage >= StageMature || plot.Watered {
			continue
		}
		plot.Watered = true
		count++
	}
	if count == 0 {
		info(events, "ไม่มีแปลงที่ต้องรดน้ำตอนนี้", "💧")
		return
	}
	p.Stats.Watered += count
	success(events, fmt.Sprintf("รดน้ำทั้งสวน %d แปลง", count), "💦")
}

func (e *Engine) doHarvest(p *Player, a Action, events *[]Event) {
	if a.Plot < 0 || a.Plot >= len(p.Plots) {
		fail(events, "แปลงนี้ยังไม่ปลดล็อก", "🔒")
		return
	}
	plot := &p.Plots[a.Plot]
	if plot.PlantID == "" {
		info(events, "แปลงว่าง ไม่มีอะไรให้เก็บเกี่ยว", "🕳️")
		return
	}
	plant, ok := catalog.Get(plot.PlantID)
	if !ok {
		return
	}
	if plot.Stage < StageMature {
		fail(events, "พืชยังโตไม่เต็มที่นะ!", "⏳")
		return
	}

	value := p.HarvestValue(plant, plot.Mutation)
	units := HarvestUnits(plant, plot.Mutation)
	mutation := plot.Mutation
	label := ""
	if mutation != MutationNone {
		label = "✨" + MutationLabel(mutation) + " "
	}
	harvested := fmt.Sprintf("%s%s (%.2f กก.)", label, plant.Name, float64(plot.WeightGrams)/1000)
	next := ""
	if plant.Regrows {
		next = " · รดน้ำให้โตอีกรอบได้"
	}

	if p.AutoSell {
		p.Coins += value
		p.Stats.CoinsEarned += value
		applyMarketPressure(p, plant.ID, units)
		bumpQuest(p, QuestEarn, value)
		if value > p.Stats.BestSale {
			p.Stats.BestSale = value
		}
		success(events, fmt.Sprintf("ขาย %s +%d 💰%s", harvested, value, next), "💰")
	} else {
		if p.Inventory == nil {
			p.Inventory = map[string]int{}
		}
		p.Inventory[plant.ID] += units

		// โบนัสกลายพันธุ์ต้องไม่หายเมื่อปิดขายอัตโนมัติ:
		// - ยักษ์ได้ผลผลิต ×2 อยู่แล้ว จึงไม่จ่ายโบนัสซ้ำ
		// - กลายพันธุ์อื่น (ทองคำ) จ่ายส่วนต่างเป็นเหรียญทันที
		bonus := 0
		if mutation != MutationNone && mutation != MutationGiant {
			baseValue := p.HarvestValue(plant, MutationNone)
			bonus = value - baseValue
			if bonus > 0 {
				p.Coins += bonus
				p.Stats.CoinsEarned += bonus
				bumpQuest(p, QuestEarn, bonus)
				success(events, fmt.Sprintf("✨ %s! โบนัส +%d 💰", MutationLabel(mutation), bonus), "✨")
			}
		}

		success(events, fmt.Sprintf("เก็บ %s %d หน่วยเข้าโกดัง%s", harvested, units, next), "📦")
	}

	p.Stats.Harvested++
	bumpQuest(p, QuestHarvest, 1)
	e.addXP(p, 2+int(plant.Time/4), events)

	if plant.Regrows {
		plot.Stage = StageSprout
		plot.Progress = plant.Time / 2
		plot.Watered = false
		plot.Mutation = MutationNone
		plot.WeightGrams = 0
		plot.Regrowing = true
		return
	}
	*plot = Plot{Index: plot.Index}
}

func (e *Engine) doClear(p *Player, a Action, events *[]Event) {
	if a.Plot < 0 || a.Plot >= len(p.Plots) {
		fail(events, "แปลงนี้ยังไม่ปลดล็อก", "🔒")
		return
	}
	plot := &p.Plots[a.Plot]
	if plot.PlantID == "" {
		info(events, "แปลงนี้ว่างอยู่แล้ว", "🕳️")
		return
	}
	plant, _ := catalog.Get(plot.PlantID)
	*plot = Plot{Index: plot.Index}
	info(events, fmt.Sprintf("ขุด %s ทิ้งแล้ว", plant.Name), "⛏️")
}

func (e *Engine) doSell(p *Player, a Action, events *[]Event) {
	plant, ok := catalog.Get(a.PlantID)
	if !ok {
		fail(events, "ไม่พบพืชชนิดนี้", "❓")
		return
	}
	have := p.Inventory[plant.ID]
	if have <= 0 {
		info(events, "ไม่มี "+plant.Name+" ในโกดัง", "📦")
		return
	}
	qty := a.Qty
	if qty <= 0 || qty > have {
		qty = have
	}
	payout := int(math.Round(p.UnitValue(plant) * float64(qty)))
	p.Inventory[plant.ID] = have - qty
	if p.Inventory[plant.ID] <= 0 {
		delete(p.Inventory, plant.ID)
	}
	p.Stats.ProduceSold += qty
	p.Coins += payout
	p.Stats.CoinsEarned += payout
	if payout > p.Stats.BestSale {
		p.Stats.BestSale = payout
	}
	applyMarketPressure(p, plant.ID, qty)
	bumpQuest(p, QuestEarn, payout)

	success(events, fmt.Sprintf("ขาย %s %d หน่วย +%d 💰", plant.Name, qty, payout), "💰")
}

func (e *Engine) doSellAll(p *Player, events *[]Event) {
	total := 0
	unitsSold := 0
	sold := make([]string, 0, len(p.Inventory))
	for plantID, units := range p.Inventory {
		if units <= 0 {
			continue
		}
		plant, ok := catalog.Get(plantID)
		if !ok {
			continue
		}
		total += int(math.Round(p.UnitValue(plant) * float64(units)))
		unitsSold += units
		sold = append(sold, plantID)
		applyMarketPressure(p, plantID, units)
	}
	if unitsSold == 0 {
		info(events, "โกดังว่างเปล่า ยังไม่มีอะไรให้ขาย", "📦")
		return
	}
	// ลบเฉพาะชนิดที่ขายจริง — ไม่ล้างทั้ง map จนข้อมูลพืชอื่นหาย
	for _, plantID := range sold {
		delete(p.Inventory, plantID)
	}
	p.Stats.ProduceSold += unitsSold
	p.Coins += total
	p.Stats.CoinsEarned += total
	if total > p.Stats.BestSale {
		p.Stats.BestSale = total
	}
	bumpQuest(p, QuestEarn, total)

	success(events, fmt.Sprintf("ขายทั้งโกดัง %d หน่วย +%d 💰", unitsSold, total), "💰")
}

func (e *Engine) doFulfillOrder(p *Player, a Action, events *[]Event) {
	for i, order := range p.Orders {
		if order.ID != a.OrderID {
			continue
		}
		plant, ok := catalog.Get(order.PlantID)
		if !ok {
			return
		}
		have := p.Inventory[plant.ID]
		if have < order.Units {
			fail(events, fmt.Sprintf("วัตถุดิบไม่พอ! ต้องมี %s %d หน่วย (มี %d)", plant.Name, order.Units, have), "📦")
			return
		}

		p.Inventory[plant.ID] = have - order.Units
		if p.Inventory[plant.ID] <= 0 {
			delete(p.Inventory, plant.ID)
		}
		p.Coins += order.RewardCoins
		p.Stats.CoinsEarned += order.RewardCoins
		p.Stats.OrdersDone++
		if order.RewardCoins > p.Stats.BestSale {
			p.Stats.BestSale = order.RewardCoins
		}
		applyMarketPressure(p, plant.ID, order.Units)
		bumpQuest(p, QuestOrders, 1)
		bumpQuest(p, QuestEarn, order.RewardCoins)

		p.Orders = append(p.Orders[:i], p.Orders[i+1:]...)
		advanceOrders(p, p.UpdatedAt)

		success(events, fmt.Sprintf("%s พึงพอใจ! ส่ง %s %d หน่วย +%d 💰", order.CustomerName, plant.Name, order.Units, order.RewardCoins), order.CustomerEmoji)
		e.addXP(p, order.RewardXP, events)
		return
	}
	fail(events, "ไม่พบออเดอร์นี้ (อาจหมดอายุแล้ว)", "⌛")
}

func (e *Engine) doDeclineOrder(p *Player, a Action, events *[]Event) {
	if declineOrder(p, a.OrderID) {
		info(events, "ปฏิเสธออเดอร์แล้ว รอลูกค้ารายถัดไป", "🙅")
		return
	}
	fail(events, "ไม่พบออเดอร์นี้", "⌛")
}

func (e *Engine) doBuyUpgrade(p *Player, a Action, events *[]Event) {
	def, ok := UpgradeByID(a.Upgrade)
	if !ok {
		fail(events, "ไม่พบสิ่งอัปเกรดนี้", "❓")
		return
	}
	current := p.Upgrades[def.ID]
	if current >= def.MaxLevel {
		info(events, def.Name+" อัปเกรดเต็มระดับแล้ว", "✅")
		return
	}
	cost := UpgradeCost(def, current)
	if p.Coins < cost {
		fail(events, fmt.Sprintf("เหรียญไม่พอ! ต้องใช้ %d เหรียญ", cost), "💸")
		return
	}
	if !p.canSpendWithReserve(cost) {
		fail(events, fmt.Sprintf("ต้องเหลือเงินอย่างน้อย %d 💰 ไว้ซื้อเมล็ด — เก็บเกี่ยวหรือขายผลผลิตก่อนนะ", MinSeedReserve), "🌱")
		return
	}
	p.Coins -= cost
	p.Upgrades[def.ID] = current + 1
	success(events, fmt.Sprintf("อัปเกรด %s เป็นระดับ %d", def.Name, current+1), def.Emoji)
}

// doBuyEquipment ซื้ออุปกรณ์จากร้านอุปกรณ์
func (e *Engine) doBuyEquipment(p *Player, a Action, events *[]Event) {
	def, ok := EquipmentByID(a.Equipment)
	if !ok {
		fail(events, "ไม่พบอุปกรณ์นี้", "❓")
		return
	}

	switch def.Kind {
	case EquipmentKindTool:
		// อุปกรณ์ประเภทเครื่องมือมีได้ชิ้นเดียว — ซื้อซ้ำไม่เสียเหรียญ
		if p.OwnsEquipment(def.ID) {
			info(events, fmt.Sprintf("มี%sอยู่แล้ว", def.Name), def.Emoji)
			return
		}
	case EquipmentKindDeployable:
		if p.SprinklerTotal() >= def.MaxOwned {
			info(events, fmt.Sprintf("มี%sครบแล้ว (%d/%d)", def.Name, def.MaxOwned, def.MaxOwned), def.Emoji)
			return
		}
	default:
		fail(events, "อุปกรณ์นี้ยังใช้งานไม่ได้", "❓")
		return
	}

	if p.Coins < def.Price {
		fail(events, fmt.Sprintf("เหรียญไม่พอ! ต้องใช้ %d เหรียญ", def.Price), "💸")
		return
	}
	if !p.canSpendWithReserve(def.Price) {
		fail(events, fmt.Sprintf("ต้องเหลือเงินอย่างน้อย %d 💰 ไว้ซื้อเมล็ด — เก็บเกี่ยวหรือขายผลผลิตก่อนนะ", MinSeedReserve), "🌱")
		return
	}

	p.Coins -= def.Price
	if def.Kind == EquipmentKindTool {
		if p.Equipment == nil {
			p.Equipment = map[string]bool{}
		}
		p.Equipment[def.ID] = true
	} else {
		p.SprinklerStock++
	}

	success(events, fmt.Sprintf("ซื้อ %s แล้ว -%d 💰", def.Name, def.Price), def.Emoji)
}

// doPlaceSprinkler วางสปริงเกอร์จากสต็อกลงในสวน
func (e *Engine) doPlaceSprinkler(p *Player, a Action, events *[]Event) {
	if p.SprinklerStock <= 0 {
		fail(events, "ไม่มีสปริงเกอร์ในสต็อก ซื้อที่ร้านอุปกรณ์ก่อนนะ", "💦")
		return
	}
	if !finite(a.X) || !finite(a.Z) {
		fail(events, "ตำแหน่งที่วางไม่ถูกต้อง", "❓")
		return
	}

	// ปัดพิกัดเป็นเซนติเมตร แล้วตรวจจากค่าที่จะบันทึกจริง
	x := math.Round(a.X*100) / 100
	z := math.Round(a.Z*100) / 100
	if !insideSprinklerBounds(x, z) {
		fail(events, "วางสปริงเกอร์ได้เฉพาะในสวน", "🚧")
		return
	}

	// กันที่ทับแปลงทุกช่องของผัง (รวมแปลงที่ยังล็อกอยู่) เพื่อไม่ให้ขวางการปลดล็อกในอนาคต
	for i := 0; i < FarmCols*FarmRows; i++ {
		px, pz := plotCenter(i)
		if math.Hypot(x-px, z-pz) < minSprinklerPlotDistance {
			fail(events, "วางทับแปลงผักไม่ได้", "🟫")
			return
		}
	}

	for _, s := range p.Sprinklers {
		if math.Hypot(x-s.X, z-s.Z) < minSprinklerGap {
			fail(events, "สปริงเกอร์ชิดกันเกินไป", "📏")
			return
		}
	}

	p.SprinklerStock--
	p.Sprinklers = append(p.Sprinklers, Sprinkler{ID: nextSprinklerID(p), X: x, Z: z})
	success(events, fmt.Sprintf("วางสปริงเกอร์แล้ว (%d/%d) รดน้ำแปลงรอบข้างอัตโนมัติ", p.SprinklerTotal(), SprinklerMax), "💦")
}

// doPickupSprinkler เก็บสปริงเกอร์กลับเข้าสต็อก
func (e *Engine) doPickupSprinkler(p *Player, a Action, events *[]Event) {
	for i, s := range p.Sprinklers {
		if s.ID != a.SprinklerID {
			continue
		}
		p.Sprinklers = append(p.Sprinklers[:i], p.Sprinklers[i+1:]...)
		p.SprinklerStock++
		success(events, "เก็บสปริงเกอร์คืนสต็อกแล้ว", "🧺")
		return
	}
	fail(events, "ไม่พบสปริงเกอร์ตัวนี้", "❓")
}

// nextSprinklerID สร้าง id ที่ไม่ซ้ำสำหรับสปริงเกอร์ตัวใหม่
func nextSprinklerID(p *Player) string {
	used := make(map[string]bool, len(p.Sprinklers))
	for _, s := range p.Sprinklers {
		used[s.ID] = true
	}
	for {
		p.Seq++
		id := fmt.Sprintf("spr-%d", p.Seq)
		if !used[id] {
			return id
		}
	}
}

func (e *Engine) doUnlockPlot(p *Player, a Action, events *[]Event) {
	if len(p.Plots) >= MaxPlots {
		info(events, "ปลดล็อกแปลงครบทั้งหมดแล้ว", "✅")
		return
	}
	if a.Plot != len(p.Plots) {
		fail(events, fmt.Sprintf("แปลงนี้ยังไม่ถึงคิว — แปลงถัดไปคือแปลงที่ %d", len(p.Plots)+1), "🔒")
		return
	}
	cost := PlotCost(len(p.Plots))
	if p.Coins < cost {
		fail(events, fmt.Sprintf("เหรียญไม่พอ! ต้องใช้ %d เหรียญ", cost), "💸")
		return
	}
	if !p.canSpendWithReserve(cost) {
		fail(events, fmt.Sprintf("ต้องเหลือเงินอย่างน้อย %d 💰 ไว้ซื้อเมล็ด — เก็บเกี่ยวหรือขายผลผลิตก่อนนะ", MinSeedReserve), "🌱")
		return
	}
	p.Coins -= cost
	p.Plots = append(p.Plots, Plot{Index: len(p.Plots)})
	success(events, fmt.Sprintf("เปิดแปลงใหม่แล้ว (%d/%d) -%d 💰", len(p.Plots), MaxPlots, cost), "🟫")
}

// doClaimHelp ให้เมล็ดฟรีเมื่อผู้เล่นเหลือเงินน้อยมากและไม่มีทางทำเงินต่อ
// เป็น safety net กันเกมติดตาย ไม่ใช่ช่องทางทำเงินปกติ
func (e *Engine) doClaimHelp(p *Player, events *[]Event) {
	now := p.UpdatedAt
	if p.hasRecoverableValue() {
		fail(events, "ยังมีพืชหรือผลผลิตอยู่ในสวน — เก็บเกี่ยวหรือขายก่อนนะ", "🌱")
		return
	}
	if p.Coins >= MinSeedReserve {
		info(events, fmt.Sprintf("ยังมีเงินอยู่ %d 💰 — ซื้อเมล็ดแล้วเริ่มปลูกได้เลย", p.Coins), "💰")
		return
	}
	if remaining := HelpCooldown - (now - p.LastHelpAt); remaining > 0 {
		fail(events, fmt.Sprintf("ขอเมล็ดฟรีได้อีกครั้งใน %d วินาที", remaining), "⏳")
		return
	}
	p.Coins += MinSeedReserve
	p.LastHelpAt = now
	success(events, fmt.Sprintf("ได้รับเมล็ดฟรี %d 💰 — ปลูกแล้วเริ่มต้นใหม่ได้เลย", MinSeedReserve), "🌱")
}

func (e *Engine) doClaimQuest(p *Player, a Action, events *[]Event) {
	for i, quest := range p.Quests {
		if quest.ID != a.QuestID {
			continue
		}
		if quest.Progress < quest.Target {
			fail(events, "ภารกิจนี้ยังทำไม่ครบ", "⏳")
			return
		}
		p.Coins += quest.RewardCoins
		p.Stats.CoinsEarned += quest.RewardCoins

		// ลบภารกิจที่รับแล้ว แล้วสุ่มใหม่แทนจนเต็มช่อง
		p.Quests = append(p.Quests[:i], p.Quests[i+1:]...)
		for len(p.Quests) < QuestSlots {
			rollQuest(p, p.UpdatedAt)
		}
		p.resetReady()

		success(events, fmt.Sprintf("รับรางวัลภารกิจ +%d 💰 +%d ค่าประสบการณ์", quest.RewardCoins, quest.RewardXP), "🏆")
		e.addXP(p, quest.RewardXP, events)
		return
	}
	fail(events, "ไม่พบภารกิจนี้", "❓")
}

// addXP เพิ่มค่าประสบการณ์และจัดการเลเวลอัป (อาจอัปหลายระดับในครั้งเดียว)
func (e *Engine) addXP(p *Player, amount int, events *[]Event) {
	if amount <= 0 || p.Level >= MaxLevel {
		return
	}
	p.XP += amount
	for p.Level < MaxLevel {
		need := XPForNext(p.Level)
		if p.XP < need {
			break
		}
		p.XP -= need
		p.Level++
		level(events, fmt.Sprintf("เลเวลอัป! ตอนนี้เลเวล %d", p.Level))
		for _, plant := range catalog.Plants {
			if !plant.Retired && plant.UnlockLevel == p.Level {
				*events = append(*events, Event{
					Kind: "info", Text: fmt.Sprintf("ปลดล็อกเมล็ดพันธุ์ %s", plant.Name),
					Icon: "🔓", PlantID: plant.ID,
				})
			}
		}
	}
	if p.Level >= MaxLevel {
		p.XP = 0
	}
}

func success(events *[]Event, text, icon string) {
	*events = append(*events, Event{Kind: "success", Text: text, Icon: icon})
}

func info(events *[]Event, text, icon string) {
	*events = append(*events, Event{Kind: "info", Text: text, Icon: icon})
}

func fail(events *[]Event, text, icon string) {
	*events = append(*events, Event{Kind: "error", Text: text, Icon: icon})
}

func level(events *[]Event, text string) {
	*events = append(*events, Event{Kind: "level", Text: text, Icon: "🎉"})
}
