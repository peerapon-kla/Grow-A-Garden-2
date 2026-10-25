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

	Yield       int    `json:"yield"`       // จำนวนหน่วยที่ได้ต่อการเก็บเกี่ยว 1 ครั้ง
	Rarity      string `json:"rarity"`      // common | uncommon | rare | epic
	UnlockLevel int    `json:"unlockLevel"` // เลเวลขั้นต่ำที่ซื้อได้
}

// Plants คือรายการพืชทั้งหมด เรียงตามกลุ่มและราคา
var Plants = []Plant{
	// --- ผักสวนครัว (ใบ/สมุนไพร) ---
	{ID: "morning_glory", Name: "ผักบุ้ง", Type: TypeVeg, Group: "ผักใบ", Emoji: "🥬", Buy: 10, Sell: 20, Time: 5, Yield: 1, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "holy_basil", Name: "กะเพรา", Type: TypeVeg, Group: "ผักใบ", Emoji: "🌿", Buy: 12, Sell: 24, Time: 6, Yield: 1, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "sweet_basil", Name: "โหระพา", Type: TypeVeg, Group: "ผักใบ", Emoji: "🌿", Buy: 12, Sell: 24, Time: 6, Yield: 1, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "spring_onion", Name: "ต้นหอม", Type: TypeVeg, Group: "ผักใบ", Emoji: "🧅", Buy: 10, Sell: 20, Time: 5, Yield: 1, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "coriander", Name: "ผักชี", Type: TypeVeg, Group: "ผักใบ", Emoji: "☘️", Buy: 15, Sell: 30, Time: 7, Yield: 1, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "peppermint", Name: "สะระแหน่", Type: TypeVeg, Group: "ผักใบ", Emoji: "🍃", Buy: 15, Sell: 30, Time: 7, Yield: 1, Rarity: RarityCommon, UnlockLevel: 1},
	{ID: "cabbage", Name: "กะหล่ำปลี", Type: TypeVeg, Group: "ผักใบ", Emoji: "🥬", Buy: 20, Sell: 40, Time: 8, Yield: 2, Rarity: RarityCommon, UnlockLevel: 2},
	{ID: "chinese_cabbage", Name: "ผักกาดขาว", Type: TypeVeg, Group: "ผักใบ", Emoji: "🥬", Buy: 20, Sell: 40, Time: 8, Yield: 2, Rarity: RarityCommon, UnlockLevel: 2},
	{ID: "lemongrass", Name: "ตะไคร้", Type: TypeVeg, Group: "ผักใบ", Emoji: "🌾", Buy: 20, Sell: 45, Time: 10, Yield: 2, Rarity: RarityCommon, UnlockLevel: 2},
	{ID: "chinese_kale", Name: "คะน้า", Type: TypeVeg, Group: "ผักใบ", Emoji: "🥦", Buy: 25, Sell: 50, Time: 9, Yield: 2, Rarity: RarityCommon, UnlockLevel: 3},

	// --- ผักสวนครัว (ผล) ---
	{ID: "tomato", Name: "มะเขือเทศ", Type: TypeVeg, Group: "ผักผล", Emoji: "🍅", Buy: 25, Sell: 55, Time: 10, Yield: 2, Rarity: RarityCommon, UnlockLevel: 3},
	{ID: "cucumber", Name: "แตงกวา", Type: TypeVeg, Group: "ผักผล", Emoji: "🥒", Buy: 25, Sell: 50, Time: 10, Yield: 2, Rarity: RarityCommon, UnlockLevel: 3},
	{ID: "chili", Name: "พริก", Type: TypeVeg, Group: "ผักผล", Emoji: "🌶️", Buy: 30, Sell: 65, Time: 12, Yield: 2, Rarity: RarityCommon, UnlockLevel: 4},
	{ID: "eggplant", Name: "มะเขือเปราะ", Type: TypeVeg, Group: "ผักผล", Emoji: "🍆", Buy: 30, Sell: 60, Time: 11, Yield: 2, Rarity: RarityCommon, UnlockLevel: 4},
	{ID: "bell_pepper", Name: "พริกหยวก", Type: TypeVeg, Group: "ผักผล", Emoji: "🫑", Buy: 30, Sell: 65, Time: 12, Yield: 2, Rarity: RarityCommon, UnlockLevel: 4},
	{ID: "corn", Name: "ข้าวโพด", Type: TypeVeg, Group: "ผักผล", Emoji: "🌽", Buy: 35, Sell: 75, Time: 14, Yield: 2, Rarity: RarityUncommon, UnlockLevel: 5},
	{ID: "pumpkin", Name: "ฟักทอง", Type: TypeVeg, Group: "ผักผล", Emoji: "🎃", Buy: 40, Sell: 90, Time: 15, Yield: 3, Rarity: RarityUncommon, UnlockLevel: 6},

	// --- ผักสวนครัว (หัว) ---
	{ID: "radish", Name: "หัวไชเท้า", Type: TypeVeg, Group: "ผักหัว", Emoji: "🍠", Buy: 20, Sell: 45, Time: 8, Yield: 2, Rarity: RarityCommon, UnlockLevel: 2},
	{ID: "carrot", Name: "แครอท", Type: TypeVeg, Group: "ผักหัว", Emoji: "🥕", Buy: 25, Sell: 55, Time: 9, Yield: 2, Rarity: RarityCommon, UnlockLevel: 3},
	{ID: "onion", Name: "หอมใหญ่", Type: TypeVeg, Group: "ผักหัว", Emoji: "🧅", Buy: 25, Sell: 55, Time: 10, Yield: 2, Rarity: RarityCommon, UnlockLevel: 3},
	{ID: "potato", Name: "มันฝรั่ง", Type: TypeVeg, Group: "ผักหัว", Emoji: "🥔", Buy: 30, Sell: 70, Time: 12, Yield: 2, Rarity: RarityCommon, UnlockLevel: 4},
	{ID: "garlic", Name: "กระเทียม", Type: TypeVeg, Group: "ผักหัว", Emoji: "🧄", Buy: 35, Sell: 80, Time: 13, Yield: 2, Rarity: RarityUncommon, UnlockLevel: 5},
	{ID: "ginger", Name: "ขิง", Type: TypeVeg, Group: "ผักหัว", Emoji: "🫚", Buy: 40, Sell: 90, Time: 14, Yield: 3, Rarity: RarityUncommon, UnlockLevel: 6},

	// --- ไม้ดอก ---
	{ID: "jasmine", Name: "มะลิ", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "💮", Buy: 40, Sell: 90, Time: 12, Yield: 2, Rarity: RarityUncommon, UnlockLevel: 6},
	{ID: "cosmos", Name: "คอสมอส", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌸", Buy: 40, Sell: 90, Time: 12, Yield: 2, Rarity: RarityUncommon, UnlockLevel: 6},
	{ID: "marigold", Name: "ดาวเรือง", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🏵️", Buy: 45, Sell: 100, Time: 13, Yield: 2, Rarity: RarityUncommon, UnlockLevel: 6},
	{ID: "hibiscus", Name: "ชบา", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌺", Buy: 45, Sell: 100, Time: 14, Yield: 2, Rarity: RarityUncommon, UnlockLevel: 6},
	{ID: "sunflower", Name: "ทานตะวัน", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌻", Buy: 50, Sell: 120, Time: 15, Yield: 3, Rarity: RarityUncommon, UnlockLevel: 7},
	{ID: "tulip", Name: "ทิวลิป", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌷", Buy: 55, Sell: 130, Time: 16, Yield: 3, Rarity: RarityRare, UnlockLevel: 7},
	{ID: "rose", Name: "กุหลาบ", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌹", Buy: 60, Sell: 150, Time: 18, Yield: 3, Rarity: RarityRare, UnlockLevel: 8},
	{ID: "lavender", Name: "ลาเวนเดอร์", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🪻", Buy: 65, Sell: 160, Time: 17, Yield: 3, Rarity: RarityRare, UnlockLevel: 8},
	{ID: "hydrangea", Name: "ไฮเดรนเยีย", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🌸", Buy: 70, Sell: 175, Time: 19, Yield: 3, Rarity: RarityRare, UnlockLevel: 9},
	{ID: "lotus", Name: "บัว", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🪷", Buy: 75, Sell: 185, Time: 20, Yield: 3, Rarity: RarityEpic, UnlockLevel: 9},
	{ID: "orchid", Name: "กล้วยไม้", Type: TypeFlower, Group: "ไม้ดอก", Emoji: "🪷", Buy: 80, Sell: 200, Time: 22, Yield: 3, Rarity: RarityEpic, UnlockLevel: 9},

	// --- ไม้เลื้อย ---
	{ID: "ivy_gourd", Name: "ตำลึง", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🍃", Buy: 30, Sell: 70, Time: 10, Yield: 2, Rarity: RarityCommon, UnlockLevel: 4},
	{ID: "butterfly_pea", Name: "อัญชัน", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "💙", Buy: 35, Sell: 85, Time: 12, Yield: 2, Rarity: RarityUncommon, UnlockLevel: 5},
	{ID: "luffa", Name: "บวบ", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🥒", Buy: 40, Sell: 95, Time: 14, Yield: 2, Rarity: RarityUncommon, UnlockLevel: 6},
	{ID: "bitter_gourd", Name: "มะระ", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🥒", Buy: 45, Sell: 110, Time: 15, Yield: 3, Rarity: RarityUncommon, UnlockLevel: 6},
	{ID: "bougainvillea", Name: "เฟื่องฟ้า", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🌸", Buy: 50, Sell: 125, Time: 15, Yield: 3, Rarity: RarityRare, UnlockLevel: 7},
	{ID: "coral_vine", Name: "พวงชมพู", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🩷", Buy: 55, Sell: 135, Time: 16, Yield: 3, Rarity: RarityRare, UnlockLevel: 7},
	{ID: "gourd", Name: "น้ำเต้า", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🍐", Buy: 60, Sell: 150, Time: 18, Yield: 3, Rarity: RarityRare, UnlockLevel: 8},
	{ID: "rangoon_creeper", Name: "เล็บมือนาง", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🌺", Buy: 65, Sell: 165, Time: 18, Yield: 3, Rarity: RarityRare, UnlockLevel: 8},
	{ID: "princess_vine", Name: "ม่านบาหลี", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🌿", Buy: 70, Sell: 180, Time: 20, Yield: 3, Rarity: RarityEpic, UnlockLevel: 9},
	{ID: "passion_fruit", Name: "เสาวรส", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🟡", Buy: 80, Sell: 210, Time: 22, Yield: 3, Rarity: RarityEpic, UnlockLevel: 9},
	{ID: "grape", Name: "องุ่น", Type: TypeVine, Group: "ไม้เลื้อย", Emoji: "🍇", Buy: 100, Sell: 300, Time: 25, Yield: 3, Rarity: RarityEpic, UnlockLevel: 10},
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

// Groups คืนรายชื่อหมวดย่อยทั้งหมดตามลำดับที่ปรากฏ
func Groups() []string {
	seen := map[string]bool{}
	out := []string{}
	for _, p := range Plants {
		if !seen[p.Group] {
			seen[p.Group] = true
			out = append(out, p.Group)
		}
	}
	return out
}
