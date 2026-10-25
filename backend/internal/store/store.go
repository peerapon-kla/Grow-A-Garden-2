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
	"time"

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

// LoadAll โหลดผู้เล่นทุกคนจากดิสก์ ไฟล์ที่เสียจะถูก "ย้ายกัก" (quarantine)
// เข้าชื่อ <ชื่อเดิม>.corrupt-<unix> เพื่อไม่ให้เสียต้นฉบับและไม่ถูกเขียนทับ
// พร้อมรายงานผ่าน error ที่ส่งคืน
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
		reason := ""
		if err := json.Unmarshal(raw, &player); err != nil {
			reason = "JSON ไม่ถูกต้อง"
		} else if player.ID == "" {
			reason = "ไม่มี player id"
		}
		if reason != "" {
			if moved, qErr := s.quarantine(entry.Name()); qErr != nil {
				problems = append(problems, entry.Name()+": "+reason+" (ย้ายไฟล์เสียไม่ได้: "+qErr.Error()+")")
				continue
			} else {
				problems = append(problems, entry.Name()+": "+reason+" — ย้ายไปเก็บที่ "+moved)
			}
			continue
		}
		players = append(players, &player)
	}
	if len(problems) > 0 {
		return players, fmt.Errorf("ข้ามไฟล์ save ที่เสีย %d ไฟล์: %s", len(problems), strings.Join(problems, ", "))
	}
	return players, nil
}

// quarantine เปลี่ยนชื่อไฟล์ที่อ่านไม่ได้เป็น <ชื่อเดิม>.corrupt-<unix>
// ใช้ os.Rename เท่านั้น — ตัวเนื้อไฟล์เสียถูกคงไว้ครบเพื่อให้กู้คืนได้ภายหลัง
func (s *Store) quarantine(name string) (string, error) {
	newName := fmt.Sprintf("%s.corrupt-%d", name, time.Now().Unix())
	if err := os.Rename(filepath.Join(s.dir, name), filepath.Join(s.dir, newName)); err != nil {
		return "", err
	}
	return newName, nil
}

// Save เขียน state ของผู้เล่นลงไฟล์แบบ atomic (temp + rename)
func (s *Store) Save(p *game.Player) error {
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return s.SaveRaw(p.ID, raw)
}

// SaveRaw เขียนข้อมูล JSON ที่ marshal ไว้แล้วลงไฟล์แบบ atomic (temp → sync → rename)
// ก่อนเขียนจะเก็บรุ่นเดิมไว้เป็น <id>.json.bak ด้วยวิธีเดียวกัน เพื่อให้กู้คืนได้
// ถ้าการเขียนล่าสุดเสียหาย
func (s *Store) SaveRaw(id string, raw []byte) error {
	if !validID(id) {
		return fmt.Errorf("player id ไม่ถูกต้อง: %q", id)
	}

	pretty, err := indentJSON(raw)
	if err != nil {
		return err
	}

	final := filepath.Join(s.dir, id+".json")

	// สำรองรุ่นก่อนหน้าเป็น .bak (atomic เช่นกัน — temp → rename)
	if old, err := os.ReadFile(final); err == nil {
		if err := s.atomicWrite(final+".bak", old); err != nil {
			return fmt.Errorf("สำรองไฟล์ save ก่อนหน้าไม่สำเร็จ: %w", err)
		}
	}

	if err := s.atomicWrite(final, pretty); err != nil {
		return err
	}

	// fsync directory หลัง rename เพื่อให้เนื้อไฟล์และรายชื่อไฟล์จริงบนดิสก์ (best effort —
	// บาง OS/ระบบไฟล์ไม่รองรับ จะข้ามไปโดยไม่ fail การบันทึก)
	if d, err := os.Open(s.dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// atomicWrite เขียนข้อมูลลงไฟล์แบบ atomic: สร้าง temp ไฟล์ในโฟลเดอร์เดียวกัน,
// flush ลงดิสก์ แล้ว rename ให้เห็นไฟล์ใหม่ครั้งเดียวทั้งไฟล์
func (s *Store) atomicWrite(target string, data []byte) error {
	tmp, err := os.CreateTemp(s.dir, filepath.Base(target)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // ถ้า rename สำเร็จไฟล์นี้จะหายไปแล้ว

	if _, err := tmp.Write(data); err != nil {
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
	return os.Rename(tmpName, target)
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
