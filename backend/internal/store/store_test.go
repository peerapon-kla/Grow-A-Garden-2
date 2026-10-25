package store

import (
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
}
