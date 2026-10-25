// Package store บันทึก/โหลด state ของผู้เล่นลงไฟล์ JSON
// ใช้เฉพาะ standard library เพื่อให้โปรเจกต์ไม่ต้องพึ่ง dependency ภายนอก
package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"growagarden/internal/game"
)

// Store จัดการโฟลเดอร์ที่เก็บไฟล์ save
type Store struct {
	dir string
}

// New สร้าง store และเตรียมโฟลเดอร์ให้พร้อมใช้งาน
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("สร้างโฟลเดอร์ save ไม่สำเร็จ: %w", err)
	}
	return &Store{dir: dir}, nil
}

// Dir คืนพาธโฟลเดอร์ที่ใช้เก็บ save
func (s *Store) Dir() string {
	return s.dir
}

// LoadAll โหลดผู้เล่นทุกคนจากดิสก์ ไฟล์ที่เสียจะถูกข้ามและรายงานผ่าน error ที่ส่งคืน
func (s *Store) LoadAll() ([]*game.Player, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}

	players := make([]*game.Player, 0, len(entries))
	var problems []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(s.dir, entry.Name())
		raw, err := os.ReadFile(path)
		if err != nil {
			problems = append(problems, entry.Name()+": อ่านไฟล์ไม่ได้")
			continue
		}
		var player game.Player
		if err := json.Unmarshal(raw, &player); err != nil {
			problems = append(problems, entry.Name()+": JSON ไม่ถูกต้อง")
			continue
		}
		if player.ID == "" {
			problems = append(problems, entry.Name()+": ไม่มี player id")
			continue
		}
		players = append(players, &player)
	}
	if len(problems) > 0 {
		return players, fmt.Errorf("ข้ามไฟล์ save ที่เสีย %d ไฟล์: %s", len(problems), strings.Join(problems, ", "))
	}
	return players, nil
}

// Save เขียน state ของผู้เล่นลงไฟล์แบบ atomic (temp + rename)
func (s *Store) Save(p *game.Player) error {
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return s.SaveRaw(p.ID, raw)
}

// SaveRaw เขียนข้อมูล JSON ที่ marshal ไว้แล้วลงไฟล์แบบ atomic
func (s *Store) SaveRaw(id string, raw []byte) error {
	if !validID(id) {
		return fmt.Errorf("player id ไม่ถูกต้อง: %q", id)
	}

	pretty, err := indentJSON(raw)
	if err != nil {
		return err
	}

	final := filepath.Join(s.dir, id+".json")
	tmp, err := os.CreateTemp(s.dir, id+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // ถ้า rename สำเร็จไฟล์นี้จะหายไปแล้ว

	if _, err := tmp.Write(pretty); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, final)
}

func indentJSON(raw []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, raw, "", "  "); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Delete ลบไฟล์ save ของผู้เล่น
func (s *Store) Delete(id string) error {
	if !validID(id) {
		return fmt.Errorf("player id ไม่ถูกต้อง")
	}
	err := os.Remove(filepath.Join(s.dir, id+".json"))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// validID กัน path traversal — id ที่ระบบสร้างเป็น hex 32 ตัว
func validID(id string) bool {
	if len(id) < 8 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}
