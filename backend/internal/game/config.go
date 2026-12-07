package game

import (
	"math"

	"growagarden/internal/catalog"
)

// XPForNext คือ XP ที่ต้องใช้เพื่อขึ้นเลเวลถัดไป
func XPForNext(level int) int {
	return 80 + (level-1)*55
}

// PlotCost คือราคาเปิดแปลงถัดไป เมื่อมีแปลงที่ปลดล็อกอยู่ n แปลง
func PlotCost(unlocked int) int {
	if unlocked < StartPlots {
		unlocked = StartPlots
	}
	return int(math.Round(120 * math.Pow(1.55, float64(unlocked-StartPlots))))
}

// UpgradeCost คือราคาอัปเกรดระดับถัดไป
func UpgradeCost(def UpgradeDef, currentLevel int) int {
	if currentLevel >= def.MaxLevel {
		return 0
	}
	return int(math.Round(float64(def.BaseCost) * math.Pow(def.Growth, float64(currentLevel))))
}

// GrowthSpeed ตัวคูณความเร็วการเติบโตจากปุ๋ย
func (p *Player) GrowthSpeed() float64 {
	return 1 + 0.10*float64(p.Upgrades["fertilizer"])
}

// SellBonus ตัวคูณราคาขายจากใบอนุญาตตลาด
func (p *Player) SellBonus() float64 {
	return 1 + 0.05*float64(p.Upgrades["market_license"])
}

// SeedDiscount ส่วนลดราคาเมล็ด (0.70 - 1.00)
func (p *Player) SeedDiscount() float64 {
	d := 1 - 0.06*float64(p.Upgrades["seed_discount"])
	if d < 0.70 {
		d = 0.70
	}
	return d
}

// BuyPrice ราคาเมล็ดจริงหลังหักส่วนลด
func (p *Player) BuyPrice(plant catalog.Plant) int {
	return int(math.Round(float64(plant.Buy) * p.SeedDiscount()))
}

// MarketMultiplier ตัวคูณราคาตลาดของพืชนั้น (ค่าเริ่มต้น 1)
func (p *Player) MarketMultiplier(plantID string) float64 {
	m, ok := p.Market[plantID]
	if !ok || m <= 0 {
		return 1
	}
	return m
}

// UnitValue ราคาต่อหน่วยปัจจุบันของพืชนั้น
func (p *Player) UnitValue(plant catalog.Plant) float64 {
	yield := plant.Yield
	if yield < 1 {
		yield = 1
	}
	perUnit := float64(plant.Sell) / float64(yield)
	return perUnit * p.MarketMultiplier(plant.ID) * p.SellBonus()
}

// HarvestValue มูลค่ารวมของการเก็บเกี่ยวครั้งนี้ (รวมกลายพันธุ์)
func (p *Player) HarvestValue(plant catalog.Plant, mutation string) int {
	value := float64(plant.Sell) * p.MarketMultiplier(plant.ID) * p.SellBonus() * mutationMultiplier(mutation)
	return int(math.Round(value))
}

// HarvestUnits จำนวนหน่วยที่ได้ (กลายพันธุ์ยักษ์ให้เพิ่มเป็นสองเท่า)
func HarvestUnits(plant catalog.Plant, mutation string) int {
	units := plant.Yield
	if units < 1 {
		units = 1
	}
	if mutation == MutationGiant {
		units *= 2
	}
	return units
}

func weightWithMutation(grams int, mutation string) int {
	if mutation == MutationGiant {
		return grams * 2
	}
	return grams
}

func mutationMultiplier(mutation string) float64 {
	switch mutation {
	case MutationGolden:
		return 3.0
	case MutationGiant:
		return 2.0
	default:
		return 1.0
	}
}

// MutationLabel ชื่อที่แสดงของกลายพันธุ์
func MutationLabel(mutation string) string {
	switch mutation {
	case MutationGolden:
		return "ทองคำ"
	case MutationGiant:
		return "ยักษ์"
	default:
		return ""
	}
}
