package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"growagarden/internal/game"
)

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	st, err := New(dir)
	if err != nil {
		t.Fatalf("สร้าง store ไม่สำเร็จ: %v", err)
	}

	player := &game.Player{
		ID:        "abcdef0123456789abcdef0123456789",
		CreatedAt: time.Now().Unix(),
		UpdatedAt: time.Now().Unix(),
		Coins:     777,
		Level:     4,
		Inventory: map[string]int{"tomato": 3},
		Plots:     []game.Plot{{Index: 0, PlantID: "tomato", Stage: 2, Progress: 4, Watered: true}},
	}
	if err := st.Save(player); err != nil {
		t.Fatalf("บันทึกไม่สำเร็จ: %v", err)
	}

	loaded, err := st.LoadAll()
	if err != nil {
		t.Fatalf("โหลดไม่สำเร็จ: %v", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("โหลดได้ %d ผู้เล่น ต้องการ 1", len(loaded))
	}
	got := loaded[0]
	if got.Coins != 777 || got.Level != 4 {
		t.Fatalf("ข้อมูลไม่ตรง: coins=%d level=%d", got.Coins, got.Level)
	}
	if got.Inventory["tomato"] != 3 {
		t.Fatalf("โกดังไม่ตรง: %v", got.Inventory)
	}
	if got.Plots[0].PlantID != "tomato" {
		t.Fatalf("แปลงไม่ตรง: %+v", got.Plots[0])
	}
}

func TestSaveRejectsInvalidID(t *testing.T) {
	st, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Save(&game.Player{ID: "../evil"}); err == nil {
		t.Fatalf("ควรปฏิเสธ id ที่ไม่ปลอดภัย")
	}
}

func TestSaveCreatesBackup(t *testing.T) {
	dir := t.TempDir()
	st, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}

	first := &game.Player{ID: "abcdef0123456789abcdef0123456789", Coins: 100}
	if err := st.Save(first); err != nil {
		t.Fatalf("บันทึกครั้งแรกไม่ควรมีข้อผิดพลาด: %v", err)
	}

	// ครั้งแรกไม่ควรมี .bak เพราะยังไม่มีไฟล์เดิม
	if _, err := os.Stat(filepath.Join(dir, first.ID+".json.bak")); !os.IsNotExist(err) {
		t.Fatalf("บันทึกครั้งแรกไม่ควรมีไฟล์ .bak")
	}

	first.Coins = 250
	if err := st.Save(first); err != nil {
		t.Fatalf("บันทึกครั้งที่สองไม่ควรมีข้อผิดพลาด: %v", err)
	}

	// .bak ต้องเก็บสำเนารุ่นก่อนหน้าเอาไว้
	rawBak, err := os.ReadFile(filepath.Join(dir, first.ID+".json.bak"))
	if err != nil {
		t.Fatalf("ควรมีไฟล์ .bak หลังเขียนทับ: %v", err)
	}
	var prev game.Player
	if err := json.Unmarshal(rawBak, &prev); err != nil {
		t.Fatalf("ไฟล์ .bak ต้องเป็น JSON ที่อ่านได้: %v", err)
	}
	if prev.Coins != 100 {
		t.Fatalf(".bak ควรเก็บค่ารุ่นก่อนหน้า (coins=100) ได้ %d", prev.Coins)
	}

	// ไฟล์จริงต้องเป็นรุ่นล่าสุด
	raw, err := os.ReadFile(filepath.Join(dir, first.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var latest game.Player
	if err := json.Unmarshal(raw, &latest); err != nil {
		t.Fatal(err)
	}
	if latest.Coins != 250 {
		t.Fatalf("ไฟล์จริงควรเป็นรุ่นล่าสุด (coins=250) ได้ %d", latest.Coins)
	}
}

// TestSaveAtomicTempLeftBehind ตรวจว่าการบันทึกไม่ทิ้งไฟล์ .tmp ค้าง
func TestSaveAtomicTempLeftBehind(t *testing.T) {
	dir := t.TempDir()
	st, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	player := &game.Player{ID: "abcdef0123456789abcdef0123456789", Coins: 1}
	if err := st.Save(player); err != nil {
		t.Fatal(err)
	}
	if err := st.Save(player); err != nil {
		t.Fatal(err)
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if len(matches) != 0 {
		t.Fatalf("การบันทึกไม่ควรทิ้งไฟล์ .tmp เด็ดขาด (ได้ %v)", matches)
	}
}

func TestLoadSkipsBrokenFile(t *testing.T) {
	dir := t.TempDir()
	st, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	players, err := st.LoadAll()
	if err == nil {
		t.Fatalf("ควรคืน error เมื่อมีไฟล์เสีย")
	}
	if len(players) != 0 {
		t.Fatalf("ไม่ควรได้ผู้เล่นจากไฟล์เสีย")
	}

	// ไฟล์เสียต้องถูกย้ายกักไว้และไม่ถูกเขียนทับ/ลบ
	matches, mErr := filepath.Glob(filepath.Join(dir, "broken.json.corrupt-*"))
	if mErr != nil || len(matches) != 1 {
		t.Fatalf("ไฟล์เสียควรถูกย้ายไปไฟล์ .corrupt-<unix> หนึ่งไฟล์ (ได้ %v, err=%v)", matches, mErr)
	}
	kept, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	if string(kept) != "{not json" {
		t.Fatalf("เนื้อไฟล์เสียต้องคงเดิม ได้ %q", string(kept))
	}
	if _, err := os.Stat(filepath.Join(dir, "broken.json")); !os.IsNotExist(err) {
		t.Fatalf("ไฟล์ .json เดิมไม่ควรอยู่หลัง quarantine")
	}

	// โหลดซ้ำต้องไม่ error เรื่องไฟล์เสียอีก (ไฟล์เสียถูกย้ายออกชื่อ .json แล้ว)
	if _, err := st.LoadAll(); err != nil {
		t.Fatalf("โหลดซ้ำหลัง quarantine ไม่ควร error ไฟล์เสีย: %v", err)
	}
}
