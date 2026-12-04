package game

import (
	"fmt"
	"math"
	"math/rand/v2"

	"growagarden/internal/catalog"
)

// ลูกค้าที่มาสั่งซื้อ (ชื่อสมมติเพื่อความสนุก)
var customers = []struct {
	Name  string
	Emoji string
}{
	{"ป้าแดง ตลาดสด", "👩‍🦰"},
	{"ลุงสมชาย ขาประจำ", "👨‍🦳"},
	{"ร้านส้มตำป้าเล็ก", "🥗"},
	{"เชฟมิ้นท์ ภัตตาคาร", "👩‍🍳"},
	{"น้องฟ้า ครอบครัวสุขสันต์", "🧑‍🌾"},
	{"โรงแรมบุษบา", "🏨"},
	{"ร้านแกงบ้านคุณแนน", "🍲"},
	{"พ่อค้าคนกลาง", "🧔"},
	{"ตลาดนัดวันพุธ", "🎪"},
	{"คุณยายข้างบ้าน", "👵"},
}

// rollOrder สุ่มออเดอร์ใหม่หนึ่งรายการให้ผู้เล่น
func rollOrder(p *Player, now int64) {
	candidates := make([]catalog.Plant, 0, len(catalog.Plants))
	for _, plant := range catalog.Plants {
		if !plant.Retired && plant.UnlockLevel <= p.Level {
			candidates = append(candidates, plant)
		}
	}
	if len(candidates) == 0 {
		return
	}

	// ให้พืชนาน ๆ โผล่น้อยกว่า แต่รางวัลสูงกว่า
	plant := candidates[rand.IntN(len(candidates))]
	if plant.Time >= 15 && rand.Float64() < 0.45 {
		plant = candidates[rand.IntN(len(candidates))]
	}

	units := 2 + rand.IntN(4)
	if plant.Time >= 15 {
		units = 1 + rand.IntN(3)
	}
	if plant.Yield >= 3 {
		units = 1 + rand.IntN(3)
	}

	market := p.MarketMultiplier(plant.ID)
	perUnit := float64(plant.Sell) / float64(maxInt(plant.Yield, 1))
	reward := int(math.Round(perUnit*float64(units)*1.75*market)) + 20 + p.Level*3
	xp := 10 + int(plant.Time/2) + units

	customer := customers[rand.IntN(len(customers))]

	p.Seq++
	p.Orders = append(p.Orders, Order{
		ID:            fmt.Sprintf("ord-%d-%d", now, p.Seq),
		PlantID:       plant.ID,
		Units:         units,
		RewardCoins:   reward,
		RewardXP:      xp,
		CustomerName:  customer.Name,
		CustomerEmoji: customer.Emoji,
		CreatedAt:     now,
		ExpiresAt:     now + OrderTTL,
	})
}

// advanceOrders ลบออเดอร์ที่หมดอายุ แล้วเติมออเดอร์ใหม่ให้เต็มช่อง
func advanceOrders(p *Player, now int64) {
	alive := p.Orders[:0]
	for _, order := range p.Orders {
		if order.ExpiresAt > now {
			alive = append(alive, order)
		}
	}
	p.Orders = alive
	for len(p.Orders) < OrderSlots {
		rollOrder(p, now)
	}
}

// declineOrder ลบออเดอร์ที่ผู้เล่นปฏิเสธ แล้วสร้างใหม่ทันที
func declineOrder(p *Player, orderID string) bool {
	for i, order := range p.Orders {
		if order.ID == orderID {
			p.Orders = append(p.Orders[:i], p.Orders[i+1:]...)
			advanceOrders(p, p.UpdatedAt)
			return true
		}
	}
	return false
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
