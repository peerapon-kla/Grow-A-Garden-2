package game

// ค่าคงที่หลักของเกม — จุดปรับสมดุล (balance) ทั้งหมดอยู่ที่นี่
const (
	StartCoins  = 120
	StartPlots  = 8
	MaxPlots    = 30
	MaxLevel    = 30
	OrderSlots  = 3
	QuestSlots  = 3
	OrderTTL    = 180 // วินาที
	MaxTickStep = 1.0 // วินาที

	// เพดานผู้เล่นในหน่วยความจำ — กันการสร้างผู้เล่นใหม่ไม่จำกัดจาก request ที่ไม่มีคุกกี้
	MaxPlayers = 1000
	// จำนวน tick สูงสุดที่ชดเชยได้ในครั้งเดียวเมื่อ game loop มาช้า
	MaxTickSteps = 10
	// เงินสำรองขั้นต่ำไว้ซื้อเมล็ดที่ถูกที่สุด — กันผู้เล่นเหลือ 0 แล้วติดตาย
	MinSeedReserve = 10
	// คูลดาวน์ของปุ่มขอเมล็ดฟรี (วินาที)
	HelpCooldown = 300

	GoldenChance = 0.055 // โอกาสกลายพันธุ์ทองคำ
	GiantChance  = 0.035 // โอกาสกลายพันธุ์ยักษ์

	// รุ่นโครงสร้างของไฟล์ save — เพิ่มเลขเมื่อรูปแบบข้อมูลต้องการ migration
	CurrentSchemaVersion = 2
)

// ค่าคงที่ของระบบอุปกรณ์และผังสวน
// ผังสวนต้องตรงกับ frontend/src/lib/scene/layout.ts (Phase 1) — แหล่งจริงคือค่าชุดนี้
const (
	SprinklerMax    = 6   // จำนวนสปริงเกอร์สูงสุดต่อผู้เล่น (วาง + ในสต็อก)
	SprinklerRadius = 4.2 // รัศมีการรดน้ำของสปริงเกอร์ (เมตร)
	FarmCols        = 6   // จำนวนคอลัมน์ของลานแปลง
	FarmRows        = 5   // จำนวนแถวของลานแปลง
	PlotSpacing     = 2.4 // ระยะห่างระหว่างกลางแปลง (เมตร)
	PlotSize        = 1.7 // ขนาดด้านของแปลง (เมตร)
)

// ชนิดของกลายพันธุ์
const (
	MutationNone   = ""
	MutationGolden = "golden"
	MutationGiant  = "giant"
)

// Stage ของแปลง
const (
	StageEmpty   = 0
	StageSeed    = 1
	StageSprout  = 2
	StageMature  = 3
	PlotLockedID = -1
)

// Plot คือแปลงปลูกหนึ่งช่อง
type Plot struct {
	Index       int     `json:"index"`
	PlantID     string  `json:"plantId"`     // "" = ว่าง
	Stage       int     `json:"stage"`       // 0 ว่าง, 1 เมล็ด, 2 ต้นกล้า, 3 โตเต็มที่
	Progress    float64 `json:"progress"`    // วินาทีที่เติบโตแล้ว (นับเฉพาะตอนรดน้ำ)
	Watered     bool    `json:"watered"`     // รดน้ำแล้วหรือยัง
	Mutation    string  `json:"mutation"`    // "" | golden | giant
	PlantedAt   int64   `json:"plantedAt"`   // unix วินาที
	WeightGrams int     `json:"weightGrams"` // น้ำหนักผลผลิตพร้อมเก็บของรอบนี้
	Regrowing   bool    `json:"regrowing"`   // ต้นเดิมกำลังให้ผลผลิตรอบใหม่
}

// InventoryEntry คือพืชที่เก็บเกี่ยวแล้วหนึ่งชนิดในโกดัง
type InventoryEntry struct {
	PlantID string `json:"plantId"`
	Units   int    `json:"units"`
}

// Sprinkler คือสปริงเกอร์ที่ผู้เล่นวางไว้ในสวน (พิกัดบนระนาบ X/Z)
type Sprinkler struct {
	ID string  `json:"id"`
	X  float64 `json:"x"`
	Z  float64 `json:"z"`
}

// EquipmentDef นิยามอุปกรณ์ที่ซื้อได้จากร้านอุปกรณ์
type EquipmentDef struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Emoji       string  `json:"emoji"`
	Description string  `json:"description"`
	Price       int     `json:"price"`
	Kind        string  `json:"kind"` // tool | deployable
	MaxOwned    int     `json:"maxOwned"`
	Radius      float64 `json:"radius,omitempty"`
}

// FarmLayout คือผังลานแปลงที่ frontend ใช้จัดตำแหน่ง 3D (ต้องตรงกับ layout.ts)
type FarmLayout struct {
	Cols            int     `json:"cols"`
	Rows            int     `json:"rows"`
	Spacing         float64 `json:"spacing"`
	PlotSize        float64 `json:"plotSize"`
	OriginX         float64 `json:"originX"`
	OriginZ         float64 `json:"originZ"`
	SprinklerRadius float64 `json:"sprinklerRadius"`
}

// Order คือคำสั่งซื้อจากลูกค้า — ส่งมอบพืชตามจำนวนเพื่อรับโบนัส
type Order struct {
	ID            string `json:"id"`
	PlantID       string `json:"plantId"`
	Units         int    `json:"units"`
	RewardCoins   int    `json:"rewardCoins"`
	RewardXP      int    `json:"rewardXp"`
	CustomerName  string `json:"customerName"`
	CustomerEmoji string `json:"customerEmoji"`
	CreatedAt     int64  `json:"createdAt"`
	ExpiresAt     int64  `json:"expiresAt"`
}

// Quest คือภารกิจที่รับรางวัลได้เมื่อทำครบ
type Quest struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"` // harvest | earn | orders | plant
	Title       string `json:"title"`
	Target      int    `json:"target"`
	Progress    int    `json:"progress"`
	RewardCoins int    `json:"rewardCoins"`
	RewardXP    int    `json:"rewardXp"`
	Ready       bool   `json:"ready"`
}

// Stats คือสถิติสะสมของผู้เล่น
type Stats struct {
	Harvested   int `json:"harvested"`
	Grown       int `json:"grown"`
	Planted     int `json:"planted"`
	Watered     int `json:"watered"`
	ProduceSold int `json:"produceSold"`
	CoinsEarned int `json:"coinsEarned"`
	OrdersDone  int `json:"ordersDone"`
	Mutations   int `json:"mutations"`
	BestSale    int `json:"bestSale"`
}

// Player คือข้อมูลเกมทั้งหมดของผู้เล่นหนึ่งคน (ถูกบันทึกลงดิสก์)
type Player struct {
	ID        string `json:"id"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
	// รุ่น schema ของ save นี้ (0 หมายถึง save ยุคแรกที่ยังไม่มีเลข — normalize จะเติมให้)
	SchemaVersion int                `json:"schemaVersion"`
	Coins         int                `json:"coins"`
	Level         int                `json:"level"`
	XP            int                `json:"xp"`
	AutoSell      bool               `json:"autoSell"`
	Plots         []Plot             `json:"plots"`
	Inventory     map[string]int     `json:"inventory"` // plantId -> จำนวนหน่วย
	Orders        []Order            `json:"orders"`
	Quests        []Quest            `json:"quests"`
	Upgrades      map[string]int     `json:"upgrades"` // upgradeId -> level
	Market        map[string]float64 `json:"market"`   // plantId -> ตัวคูณราคา
	Stats         Stats              `json:"stats"`
	Seq           int64              `json:"seq"` // ตัวนับสำหรับสร้าง id
	// Revision เพิ่มขึ้นทุกครั้งที่ state เปลี่ยน — client ใช้ตัดสิน state เก่าที่มาช้า
	Revision int64 `json:"revision"`
	// LastHelpAt เวลาที่กดขอเมล็ดฟรีครั้งล่าสุด (unix วินาที)
	LastHelpAt int64 `json:"lastHelpAt,omitempty"`

	Equipment      map[string]bool `json:"equipment"`      // equipmentId -> ครอบครองแล้ว
	SprinklerStock int             `json:"sprinklerStock"` // สปริงเกอร์ที่ยังไม่วาง
	Sprinklers     []Sprinkler     `json:"sprinklers"`     // สปริงเกอร์ที่วางในสวน
}

// State คือ snapshot ที่ส่งให้ frontend (มีค่าคำนวณเพิ่มเติม)
type State struct {
	PlayerID       string             `json:"playerId"`
	Coins          int                `json:"coins"`
	Level          int                `json:"level"`
	XP             int                `json:"xp"`
	XPToNext       int                `json:"xpToNext"`
	LevelCap       int                `json:"levelCap"`
	AutoSell       bool               `json:"autoSell"`
	Plots          []Plot             `json:"plots"`
	UnlockedPlots  int                `json:"unlockedPlots"`
	MaxPlots       int                `json:"maxPlots"`
	PlotCost       int                `json:"plotCost"`
	Inventory      []InventoryEntry   `json:"inventory"`
	InventoryValue int                `json:"inventoryValue"`
	Orders         []Order            `json:"orders"`
	Quests         []Quest            `json:"quests"`
	Market         map[string]float64 `json:"market"`
	Upgrades       map[string]int     `json:"upgrades"`
	UpgradeCosts   map[string]int     `json:"upgradeCosts"`
	GrowthSpeed    float64            `json:"growthSpeed"`
	SellBonus      float64            `json:"sellBonus"`
	SeedDiscount   float64            `json:"seedDiscount"`
	Stats          Stats              `json:"stats"`
	ServerTime     int64              `json:"serverTime"`
	Revision       int64              `json:"revision"`
	HelpReady      bool               `json:"helpReady"`

	Equipment      map[string]bool `json:"equipment"`
	SprinklerStock int             `json:"sprinklerStock"`
	Sprinklers     []Sprinkler     `json:"sprinklers"`
	SprinklerMax   int             `json:"sprinklerMax"`
}

// Event คือข้อความแจ้งผลที่ส่งกลับไปแสดงเป็น toast ฝั่ง client
type Event struct {
	Kind    string `json:"kind"` // success | error | info | reward | level
	Text    string `json:"text"`
	Icon    string `json:"icon"`
	PlantID string `json:"plantId,omitempty"`
}

// Result คือผลลัพธ์ของการกระทำหนึ่งครั้ง
type Result struct {
	Ok     bool    `json:"ok"`
	State  State   `json:"state"`
	Events []Event `json:"events"`
}

// UpgradeDef นิยามสิ่งอัปเกรดถาวรของผู้เล่น
type UpgradeDef struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Emoji       string  `json:"emoji"`
	Description string  `json:"description"`
	MaxLevel    int     `json:"maxLevel"`
	BaseCost    int     `json:"baseCost"`
	Growth      float64 `json:"-"`
}

// Upgrades คือรายการอัปเกรดทั้งหมด
var Upgrades = []UpgradeDef{
	{
		ID:          "fertilizer",
		Name:        "ปุ๋ยเร่งโต",
		Emoji:       "🧪",
		Description: "พืชเติบโตเร็วขึ้น 10% ต่อระดับ",
		MaxLevel:    5,
		BaseCost:    220,
		Growth:      1.8,
	},
	{
		ID:          "market_license",
		Name:        "ใบอนุญาตตลาด",
		Emoji:       "📜",
		Description: "ขายพืชได้ราคา +5% ต่อระดับ",
		MaxLevel:    5,
		BaseCost:    300,
		Growth:      1.8,
	},
	{
		ID:          "seed_discount",
		Name:        "ต่อรองเมล็ดพันธุ์",
		Emoji:       "🤝",
		Description: "ซื้อเมล็ดถูกลง 6% ต่อระดับ",
		MaxLevel:    5,
		BaseCost:    260,
		Growth:      1.8,
	},
}

// UpgradeByID ค้นหานิยามอัปเกรด
func UpgradeByID(id string) (UpgradeDef, bool) {
	for _, u := range Upgrades {
		if u.ID == id {
			return u, true
		}
	}
	return UpgradeDef{}, false
}

// Action คือคำสั่งที่ client ส่งมา
type Action struct {
	Type        string  `json:"type"`
	Plot        int     `json:"plot"`
	PlantID     string  `json:"plantId"`
	Qty         int     `json:"qty"`
	OrderID     string  `json:"orderId"`
	Upgrade     string  `json:"upgrade"`
	QuestID     string  `json:"questId"`
	Value       bool    `json:"value"`
	Equipment   string  `json:"equipment"`
	X           float64 `json:"x"`
	Z           float64 `json:"z"`
	SprinklerID string  `json:"sprinklerId"`
}
