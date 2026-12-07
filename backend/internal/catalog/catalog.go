// Package catalog เก็บข้อมูลพืชทั้งหมดของเกม
// เป็นแหล่งข้อมูลจริงเพียงแหล่งเดียว (single source of truth) ทั้งฝั่ง backend
// และถูกส่งให้ frontend ผ่าน GET /api/catalog
package catalog

// ประเภทพืช — ใช้เลือกสีและไอคอนใน UI
const (
	TypeVeg    = "veg"
	TypeFlower = "flower"
	TypeVine   = "vine"
)

// ระดับความหายาก — ใช้แสดงป้ายกำกับและการสุ่มในตลาด
const (
	RarityCommon   = "common"
	RarityUncommon = "uncommon"
	RarityRare     = "rare"
	RarityEpic     = "epic"
)

// Plant คือข้อมูลเมล็ดพันธุ์หนึ่งชนิด
type Plant struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Type  string `json:"type"`
	Group string `json:"group"` // หมวดย่อยสำหรับตัวกรองในร้านค้า
	Emoji string `json:"emoji"`

	Buy  int     `json:"buy"`  // ราคาเมล็ด (ก่อนส่วนลดจากอัปเกรด)
	Sell int     `json:"sell"` // มูลค่ารวมเมื่อเก็บเกี่ยว 1 ครั้ง (ก่อนตัวคูณตลาด)
	Time float64 `json:"time"` // วินาทีที่ต้องรดน้ำจนโตเต็มที่

	Yield       int    `json:"yield"`             // จำนวนหน่วยที่ได้ต่อการเก็บเกี่ยว 1 ครั้ง
	Rarity      string `json:"rarity"`            // common | uncommon | rare | epic
	UnlockLevel int    `json:"unlockLevel"`       // เลเวลขั้นต่ำที่ซื้อได้
	Retired     bool   `json:"retired,omitempty"` // รองรับพืชที่มีอยู่ในเซฟเดิม

	BaseWeightGrams int  `json:"-"`       // น้ำหนักอ้างอิงในเกมต่อการเก็บหนึ่งรอบ
	Regrows         bool `json:"regrows"` // เก็บยอด ใบ ดอก หรือผลแล้วต้นเดิมให้ผลผลิตรอบใหม่ได้
}

// Plants คือรายการพืชในร้านและพืชจากเซฟเดิม
var Plants = []Plant{
	// --- ผักใบ ---
	{ID: "morning_glory", Name: "ผักบุ้ง", Type: TypeVeg, Group: "ผักใบ", Emoji: "🥬", Buy: 10, Sell: 20, Time: 5, Yield: 1, BaseWeightGrams: 1000, Regrows: true, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "lettuce", Name: "ผักกาดหอม", Type: TypeVeg, Group: "ผักใบ", Emoji: "🥬", Buy: 14, Sell: 28, Time: 6, Yield: 1, BaseWeightGrams: 1200, Regrows: true, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "amaranth", Name: "ผักโขม", Type: TypeVeg, Group: "ผักใบ", Emoji: "🍃", Buy: 16, Sell: 34, Time: 7, Yield: 1, BaseWeightGrams: 1000, Regrows: true, Rarity: RarityCommon, UnlockLevel: 2},
	{ID: "bok_choy", Name: "กวางตุ้งฮ่องเต้", Type: TypeVeg, Group: "ผักใบ", Emoji: "🥬", Buy: 18, Sell: 38, Time: 8, Yield: 2, BaseWeightGrams: 1300, Regrows: true, Rarity: RarityCommon, UnlockLevel: 2},
	{ID: "cabbage", Name: "กะหล่ำปลี", Type: TypeVeg, Group: "ผักใบ", Emoji: "🥬", Buy: 20, Sell: 40, Time: 8, Yield: 2, BaseWeightGrams: 2500, Rarity: RarityCommon, UnlockLevel: 2},
	{ID: "chinese_cabbage", Name: "ผักกาดขาว", Type: TypeVeg, Group: "ผักใบ", Emoji: "🥬", Buy: 20, Sell: 40, Time: 8, Yield: 2, BaseWeightGrams: 2200, Rarity: RarityCommon, UnlockLevel: 2},
	{ID: "mustard_greens", Name: "ผักกาดเขียว", Type: TypeVeg, Group: "ผักใบ", Emoji: "🥬", Buy: 22, Sell: 46, Time: 9, Yield: 2, BaseWeightGrams: 1300, Regrows: true, Rarity: RarityCommon, UnlockLevel: 3},
	{ID: "chinese_kale", Name: "คะน้า", Type: TypeVeg, Group: "ผักใบ", Emoji: "🥦", Buy: 25, Sell: 50, Time: 9, Yield: 2, BaseWeightGrams: 1500, Regrows: true, Rarity: RarityCommon, UnlockLevel: 3},

	// --- สมุนไพร ---
	{ID: "spring_onion", Name: "ต้นหอม", Type: TypeVeg, Group: "สมุนไพร", Emoji: "🧅", Buy: 10, Sell: 20, Time: 5, Yield: 1, BaseWeightGrams: 900, Regrows: true, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "holy_basil", Name: "กะเพรา", Type: TypeVeg, Group: "สมุนไพร", Emoji: "🌿", Buy: 12, Sell: 24, Time: 6, Yield: 1, BaseWeightGrams: 900, Regrows: true, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "sweet_basil", Name: "โหระพา", Type: TypeVeg, Group: "สมุนไพร", Emoji: "🌿", Buy: 12, Sell: 24, Time: 6, Yield: 1, BaseWeightGrams: 900, Regrows: true, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "coriander", Name: "ผักชี", Type: TypeVeg, Group: "สมุนไพร", Emoji: "☘️", Buy: 15, Sell: 30, Time: 7, Yield: 1, BaseWeightGrams: 900, Regrows: true, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "lemon_basil", Name: "แมงลัก", Type: TypeVeg, Group: "สมุนไพร", Emoji: "🌿", Buy: 16, Sell: 34, Time: 7, Yield: 1, BaseWeightGrams: 900, Regrows: true, Rarity: RarityCommon, UnlockLevel: 2},
	{ID: "dill", Name: "ผักชีลาว", Type: TypeVeg, Group: "สมุนไพร", Emoji: "🌿", Buy: 20, Sell: 44, Time: 9, Yield: 2, BaseWeightGrams: 900, Regrows: true, Rarity: RarityCommon, UnlockLevel: 2},
	{ID: "culantro", Name: "ผักชีฝรั่ง", Type: TypeVeg, Group: "สมุนไพร", Emoji: "🌿", Buy: 26, Sell: 56, Time: 11, Yield: 2, BaseWeightGrams: 900, Regrows: true, Rarity: RarityCommon, UnlockLevel: 3},
	{ID: "celery", Name: "ขึ้นฉ่าย", Type: TypeVeg, Group: "สมุนไพร", Emoji: "🌿", Buy: 32, Sell: 72, Time: 13, Yield: 2, BaseWeightGrams: 1600, Regrows: true, Rarity: RarityUncommon, UnlockLevel: 5},

	// --- ผักผล ---
	{ID: "tomato", Name: "มะเขือเทศ", Type: TypeVeg, Group: "ผักผล", Emoji: "🍅", Buy: 25, Sell: 55, Time: 10, Yield: 2, BaseWeightGrams: 2000, Regrows: true, Rarity: RarityCommon, UnlockLevel: 3},
	{ID: "chili", Name: "พริก", Type: TypeVeg, Group: "ผักผล", Emoji: "🌶️", Buy: 30, Sell: 65, Time: 12, Yield: 2, BaseWeightGrams: 1000, Regrows: true, Rarity: RarityCommon, UnlockLevel: 4},
	{ID: "eggplant", Name: "มะเขือเปราะ", Type: TypeVeg, Group: "ผักผล", Emoji: "🍆", Buy: 30, Sell: 60, Time: 11, Yield: 2, BaseWeightGrams: 1800, Regrows: true, Rarity: RarityCommon, UnlockLevel: 4},
	{ID: "bell_pepper", Name: "พริกหยวก", Type: TypeVeg, Group: "ผักผล", Emoji: "🫑", Buy: 30, Sell: 65, Time: 12, Yield: 2, BaseWeightGrams: 1600, Regrows: true, Rarity: RarityCommon, UnlockLevel: 4},
	{ID: "corn", Name: "ข้าวโพด", Type: TypeVeg, Group: "ผักผล", Emoji: "🌽", Buy: 35, Sell: 75, Time: 14, Yield: 2, BaseWeightGrams: 2000, Rarity: RarityUncommon, UnlockLevel: 5},
	{ID: "okra", Name: "กระเจี๊ยบเขียว", Type: TypeVeg, Group: "ผักผล", Emoji: "🌿", Buy: 38, Sell: 84, Time: 14, Yield: 3, BaseWeightGrams: 1400, Regrows: true, Rarity: RarityUncommon, UnlockLevel: 5},
	{ID: "long_eggplant", Name: "มะเขือยาว", Type: TypeVeg, Group: "ผักผล", Emoji: "🍆", Buy: 50, Sell: 120, Time: 16, Yield: 3, BaseWeightGrams: 2200, Regrows: true, Rarity: RarityRare, UnlockLevel: 7},
	{ID: "pea_eggplant", Name: "มะเขือพวง", Type: TypeVeg, Group: "ผักผล", Emoji: "🟢", Buy: 64, Sell: 154, Time: 18, Yield: 3, BaseWeightGrams: 1300, Regrows: true, Rarity: RarityRare, UnlockLevel: 8},

	// --- ผักหัว ---
	{ID: "radish", Name: "หัวไชเท้า", Type: TypeVeg, Group: "ผักหัว", Emoji: "🍠", Buy: 20, Sell: 45, Time: 8, Yield: 2, BaseWeightGrams: 2200, Rarity: RarityCommon, UnlockLevel: 2},
	{ID: "carrot", Name: "แครอท", Type: TypeVeg, Group: "ผักหัว", Emoji: "🥕", Buy: 25, Sell: 55, Time: 9, Yield: 2, BaseWeightGrams: 1600, Rarity: RarityCommon, UnlockLevel: 3},
	{ID: "onion", Name: "หอมใหญ่", Type: TypeVeg, Group: "ผักหัว", Emoji: "🧅", Buy: 25, Sell: 55, Time: 10, Yield: 2, BaseWeightGrams: 1600, Rarity: RarityCommon, UnlockLevel: 3},
	{ID: "turnip", Name: "หัวผักกาดเทอร์นิป", Type: TypeVeg, Group: "ผักหัว", Emoji: "🍠", Buy: 32, Sell: 72, Time: 12, Yield: 2, BaseWeightGrams: 2000, Rarity: RarityUncommon, UnlockLevel: 4},
	{ID: "beetroot", Name: "บีตรูต", Type: TypeVeg, Group: "ผักหัว", Emoji: "🫜", Buy: 45, Sell: 105, Time: 15, Yield: 3, BaseWeightGrams: 2000, Rarity: RarityUncommon, UnlockLevel: 6},

	// --- ไม้เลื้อย ---
	{ID: "cucumber", Name: "แตงกวา", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🥒", Buy: 25, Sell: 50, Time: 10, Yield: 2, BaseWeightGrams: 2500, Regrows: true, Rarity: RarityCommon, UnlockLevel: 3},
	{ID: "ivy_gourd", Name: "ตำลึง", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🍃", Buy: 30, Sell: 70, Time: 10, Yield: 2, BaseWeightGrams: 1000, Regrows: true, Rarity: RarityCommon, UnlockLevel: 4},
	{ID: "yardlong_bean", Name: "ถั่วฝักยาว", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🫛", Buy: 32, Sell: 72, Time: 11, Yield: 2, BaseWeightGrams: 1600, Regrows: true, Rarity: RarityCommon, UnlockLevel: 4},
	{ID: "butterfly_pea", Name: "อัญชัน", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "💙", Buy: 35, Sell: 85, Time: 12, Yield: 2, BaseWeightGrams: 900, Regrows: true, Rarity: RarityUncommon, UnlockLevel: 5},
	{ID: "luffa", Name: "บวบ", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🥒", Buy: 40, Sell: 95, Time: 14, Yield: 2, BaseWeightGrams: 2500, Regrows: true, Rarity: RarityUncommon, UnlockLevel: 6},
	{ID: "pumpkin", Name: "ฟักทอง", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🎃", Buy: 40, Sell: 90, Time: 15, Yield: 3, BaseWeightGrams: 6000, Regrows: true, Rarity: RarityUncommon, UnlockLevel: 6},
	{ID: "bitter_gourd", Name: "มะระ", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🥒", Buy: 45, Sell: 110, Time: 15, Yield: 3, BaseWeightGrams: 2300, Regrows: true, Rarity: RarityUncommon, UnlockLevel: 6},
	{ID: "gourd", Name: "น้ำเต้า", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🍐", Buy: 60, Sell: 150, Time: 18, Yield: 3, BaseWeightGrams: 4800, Regrows: true, Rarity: RarityRare, UnlockLevel: 8},
	{ID: "wax_gourd", Name: "ฟักเขียว", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🥒", Buy: 72, Sell: 180, Time: 20, Yield: 3, BaseWeightGrams: 6000, Regrows: true, Rarity: RarityEpic, UnlockLevel: 9},
	{ID: "winged_bean", Name: "ถั่วพู", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🫛", Buy: 78, Sell: 205, Time: 21, Yield: 3, BaseWeightGrams: 1700, Regrows: true, Rarity: RarityEpic, UnlockLevel: 9},
	{ID: "snow_pea", Name: "ถั่วลันเตาฝักแบน", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🫛", Buy: 96, Sell: 280, Time: 24, Yield: 3, BaseWeightGrams: 1500, Regrows: true, Rarity: RarityEpic, UnlockLevel: 10},

	// --- พืชสำหรับแปลง ผลผลิต และออเดอร์จากเซฟเดิม ---
	{ID: "peppermint", Name: "สะระแหน่", Type: TypeVeg, Group: "ผักใบ", Emoji: "🍃", Buy: 15, Sell: 30, Time: 7, Yield: 1, BaseWeightGrams: 900, Regrows: true, Rarity: RarityCommon, UnlockLevel: 1, Retired: true},
	{ID: "lemongrass", Name: "ตะไคร้", Type: TypeVeg, Group: "ผักใบ", Emoji: "🌾", Buy: 20, Sell: 45, Time: 10, Yield: 2, BaseWeightGrams: 1300, Regrows: true, Rarity: RarityCommon, UnlockLevel: 2, Retired: true},
	{ID: "potato", Name: "มันฝรั่ง", Type: TypeVeg, Group: "ผักหัว", Emoji: "🥔", Buy: 30, Sell: 70, Time: 12, Yield: 2, BaseWeightGrams: 2200, Rarity: RarityCommon, UnlockLevel: 4, Retired: true},
	{ID: "garlic", Name: "กระเทียม", Type: TypeVeg, Group: "ผักหัว", Emoji: "🧄", Buy: 35, Sell: 80, Time: 13, Yield: 2, BaseWeightGrams: 1000, Rarity: RarityUncommon, UnlockLevel: 5, Retired: true},
	{ID: "ginger", Name: "ขิง", Type: TypeVeg, Group: "ผักหัว", Emoji: "🫚", Buy: 40, Sell: 90, Time: 14, Yield: 3, BaseWeightGrams: 1600, Rarity: RarityUncommon, UnlockLevel: 6, Retired: true},

	// --- ไม้ดอก ---
	{ID: "jasmine", Name: "มะลิ", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "💮", Buy: 40, Sell: 90, Time: 12, Yield: 2, BaseWeightGrams: 900, Regrows: true, Rarity: RarityUncommon, UnlockLevel: 6, Retired: true},
	{ID: "cosmos", Name: "คอสมอส", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌸", Buy: 40, Sell: 90, Time: 12, Yield: 2, BaseWeightGrams: 900, Regrows: true, Rarity: RarityUncommon, UnlockLevel: 6, Retired: true},
	{ID: "marigold", Name: "ดาวเรือง", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🏵️", Buy: 45, Sell: 100, Time: 13, Yield: 2, BaseWeightGrams: 1100, Regrows: true, Rarity: RarityUncommon, UnlockLevel: 6, Retired: true},
	{ID: "hibiscus", Name: "ชบา", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌺", Buy: 45, Sell: 100, Time: 14, Yield: 2, BaseWeightGrams: 1200, Regrows: true, Rarity: RarityUncommon, UnlockLevel: 6, Retired: true},
	{ID: "sunflower", Name: "ทานตะวัน", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌻", Buy: 50, Sell: 120, Time: 15, Yield: 3, BaseWeightGrams: 1800, Rarity: RarityUncommon, UnlockLevel: 7, Retired: true},
	{ID: "tulip", Name: "ทิวลิป", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌷", Buy: 55, Sell: 130, Time: 16, Yield: 3, BaseWeightGrams: 900, Rarity: RarityRare, UnlockLevel: 7, Retired: true},
	{ID: "rose", Name: "กุหลาบ", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌹", Buy: 60, Sell: 150, Time: 18, Yield: 3, BaseWeightGrams: 1100, Regrows: true, Rarity: RarityRare, UnlockLevel: 8, Retired: true},
	{ID: "lavender", Name: "ลาเวนเดอร์", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🪻", Buy: 65, Sell: 160, Time: 17, Yield: 3, BaseWeightGrams: 900, Regrows: true, Rarity: RarityRare, UnlockLevel: 8, Retired: true},
	{ID: "hydrangea", Name: "ไฮเดรนเยีย", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌸", Buy: 70, Sell: 175, Time: 19, Yield: 3, BaseWeightGrams: 1500, Regrows: true, Rarity: RarityRare, UnlockLevel: 9, Retired: true},
	{ID: "lotus", Name: "บัว", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🪷", Buy: 75, Sell: 185, Time: 20, Yield: 3, BaseWeightGrams: 1200, Regrows: true, Rarity: RarityEpic, UnlockLevel: 9, Retired: true},
	{ID: "orchid", Name: "กล้วยไม้", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🪷", Buy: 80, Sell: 200, Time: 22, Yield: 3, BaseWeightGrams: 900, Regrows: true, Rarity: RarityEpic, UnlockLevel: 9, Retired: true},

	// --- ไม้เลื้อย ---
	{ID: "bougainvillea", Name: "เฟื่องฟ้า", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🌸", Buy: 50, Sell: 125, Time: 15, Yield: 3, BaseWeightGrams: 1200, Regrows: true, Rarity: RarityRare, UnlockLevel: 7, Retired: true},
	{ID: "coral_vine", Name: "พวงชมพู", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🩷", Buy: 55, Sell: 135, Time: 16, Yield: 3, BaseWeightGrams: 1100, Regrows: true, Rarity: RarityRare, UnlockLevel: 7, Retired: true},
	{ID: "rangoon_creeper", Name: "เล็บมือนาง", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🌺", Buy: 65, Sell: 165, Time: 18, Yield: 3, BaseWeightGrams: 1200, Regrows: true, Rarity: RarityRare, UnlockLevel: 8, Retired: true},
	{ID: "princess_vine", Name: "ม่านบาหลี", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🌿", Buy: 70, Sell: 180, Time: 20, Yield: 3, BaseWeightGrams: 1100, Regrows: true, Rarity: RarityEpic, UnlockLevel: 9, Retired: true},
	{ID: "passion_fruit", Name: "เสาวรส", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🟡", Buy: 80, Sell: 210, Time: 22, Yield: 3, BaseWeightGrams: 2500, Regrows: true, Rarity: RarityEpic, UnlockLevel: 9, Retired: true},
	{ID: "grape", Name: "องุ่น", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🍇", Buy: 100, Sell: 300, Time: 25, Yield: 3, BaseWeightGrams: 3000, Regrows: true, Rarity: RarityEpic, UnlockLevel: 10, Retired: true},
}

var byID = func() map[string]Plant {
	m := make(map[string]Plant, len(Plants))
	for _, p := range Plants {
		m[p.ID] = p
	}
	return m
}()

// Get ค้นหาพืชจาก id
func Get(id string) (Plant, bool) {
	p, ok := byID[id]
	return p, ok
}

// All คืนสำเนารายการพืชทั้งหมด
func All() []Plant {
	out := make([]Plant, len(Plants))
	copy(out, Plants)
	return out
}

// Groups คืนรายชื่อหมวดเมล็ดพันธุ์ที่ขายในร้านตามลำดับที่ปรากฏ
func Groups() []string {
	seen := map[string]bool{}
	out := []string{}
	for _, p := range Plants {
		if !p.Retired && !seen[p.Group] {
			seen[p.Group] = true
			out = append(out, p.Group)
		}
	}
	return out
}
