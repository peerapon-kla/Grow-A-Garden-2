package game

import "math"

// ประเภทของอุปกรณ์
const (
	EquipmentKindTool       = "tool"       // ซื้อครั้งเดียว ใช้ได้ตลอด
	EquipmentKindDeployable = "deployable" // ซื้อแล้ววางในสวนได้หลายชิ้น
)

// ขอบเขตวางสปริงเกอร์ — รั้วจริงอยู่ที่ x ∈ [-9.6, 9.6], z ∈ [-8.2, 8.2]
// เผื่อขอบไว้ 0.5 เมตรเพื่อไม่ให้สปริงเกอร์ชิดรั้วจนดูเหมือนทะลุออกนอกสวน
const (
	minSprinklerX = -9.1
	maxSprinklerX = 9.1
	minSprinklerZ = -7.7
	maxSprinklerZ = 7.7
)

const (
	// ระยะห่างขั้นต่ำจากกลางแปลง = ครึ่งขนาดแปลง + ระยะกันชน 0.2 ม.
	minSprinklerPlotDistance = PlotSize/2 + 0.2
	// ระยะห่างขั้นต่ำระหว่างสปริงเกอร์สองตัว
	minSprinklerGap = 1.6
)

// Equipment คือรายการอุปกรณ์ทั้งหมดที่ขายในร้านอุปกรณ์
var Equipment = []EquipmentDef{
	{
		ID:          "watering_can",
		Name:        "บัวรดน้ำ",
		Emoji:       "🚿",
		Description: "มีติดตัวตั้งแต่เริ่มสวน ใช้รดน้ำแปลงผักได้ทันที",
		Price:       0,
		Kind:        EquipmentKindTool,
		MaxOwned:    1,
	},
	{
		ID:          "sprinkler",
		Name:        "สปริงเกอร์",
		Emoji:       "💦",
		Description: "รดน้ำแปลงอัตโนมัติในรัศมี วางได้ในสวน",
		Price:       320,
		Kind:        EquipmentKindDeployable,
		MaxOwned:    SprinklerMax,
		Radius:      SprinklerRadius,
	},
}

// EquipmentByID ค้นหานิยามอุปกรณ์จาก id
func EquipmentByID(id string) (EquipmentDef, bool) {
	for _, def := range Equipment {
		if def.ID == id {
			return def, true
		}
	}
	return EquipmentDef{}, false
}

// OwnsEquipment ตรวจว่าผู้เล่นครอบครองอุปกรณ์ชนิดนี้อยู่หรือไม่
func (p *Player) OwnsEquipment(id string) bool {
	if p.Equipment == nil {
		return false
	}
	return p.Equipment[id]
}

// SprinklerTotal จำนวนสปริงเกอร์ทั้งหมดที่ครอบครอง (วางแล้ว + ในสต็อก)
func (p *Player) SprinklerTotal() int {
	return len(p.Sprinklers) + p.SprinklerStock
}

// finite ตรวจว่าค่าเป็นจำนวนจริงที่ใช้งานได้ (ไม่ใช่ NaN/Inf)
func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// plotCenter คำนวณตำแหน่งกลางแปลงจาก index (เรียงซ้าย→ขวา, หลัง→หน้า)
// ต้องตรงกับ plotPosition() ใน frontend/src/lib/scene/layout.ts
func plotCenter(index int) (x, z float64) {
	col := index % FarmCols
	row := index / FarmCols
	x = (float64(col) - float64(FarmCols-1)/2) * PlotSpacing
	z = (float64(row) - float64(FarmRows-1)/2) * PlotSpacing
	return x, z
}

// insideSprinklerBounds ตรวจว่าพิกัดอยู่ในเขตรั้วสวน (เผื่อขอบ)
func insideSprinklerBounds(x, z float64) bool {
	if !finite(x) || !finite(z) {
		return false
	}
	return x >= minSprinklerX && x <= maxSprinklerX && z >= minSprinklerZ && z <= maxSprinklerZ
}

// sprinklerCoversPlot ตรวจว่าแปลงที่ index อยู่ในรัศมีของสปริงเกอร์หรือไม่
func (s Sprinkler) coversPlot(index int) bool {
	x, z := plotCenter(index)
	return math.Hypot(s.X-x, s.Z-z) <= SprinklerRadius
}
