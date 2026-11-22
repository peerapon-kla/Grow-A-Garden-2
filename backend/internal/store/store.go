// Package store บันทึก/โหลด state ของผู้เล่นลงไฟล์ JSON
// ใช้เฉพาะ standard library เพื่อให้โปรเจกต์ไม่ต้องพึ่ง dependency ภายนอก
package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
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

// LoadAll โหลดผู้เล่นทุกคนจากดิสก์
//
// ไฟล์หลักที่เสียจะลองโหลด <id>.json.bak ก่อน ถ้าสำรองใช้ได้จะย้ายไฟล์หลักที่เสีย
// ไปเก็บเป็น .corrupt-<unix> แล้วคืนผู้เล่นจากสำรอง (autosave รอบถัดไปจะเขียนไฟล์หลักใหม่)
// ถ้าทั้งคู่เสียจะ quarantine ไฟล์หลักและรายงานผ่าน error ที่ส่งคืน
func (s *Store) LoadAll() ([]*game.Player, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}

	players := make([]*game.Player, 0, len(entries))
	seen := make(map[string]string, len(entries))
	var problems []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		if !validID(id) {
			problems = append(problems, name+": ชื่อไฟล์ไม่ใช่ player id ที่ถูกต้อง")
			continue
		}

		path := filepath.Join(s.dir, name)
		raw, readErr := os.ReadFile(path)
		player, reason := decodePlayer(raw, id)
		if readErr != nil {
			reason = "อ่านไฟล์ไม่ได้"
		}

		usedBackup := false
		if reason != "" {
			if bakRaw, bakErr := os.ReadFile(path + ".bak"); bakErr == nil {
				if bakPlayer, bakReason := decodePlayer(bakRaw, id); bakReason == "" {
					player = bakPlayer
					usedBackup = true
				} else {
					problems = append(problems, fmt.Sprintf("%s: %s; ไฟล์สำรองก็เสีย (%s)", name, reason, bakReason))
				}
			} else if !os.IsNotExist(bakErr) {
				problems = append(problems, fmt.Sprintf("%s: %s; อ่านไฟล์สำรองไม่ได้", name, reason))
			}
		}

		if player == nil {
			if moved, qErr := s.quarantine(name); qErr != nil {
				problems = append(problems, fmt.Sprintf("%s: %s (ย้ายไฟล์เสียไม่ได้: %v)", name, reason, qErr))
			} else {
				problems = append(problems, fmt.Sprintf("%s: %s — ย้ายไปเก็บที่ %s", name, reason, moved))
			}
			continue
		}

		if prev, duplicate := seen[player.ID]; duplicate {
			problems = append(problems, fmt.Sprintf("%s: player id ซ้ำกับ %s — ข้ามไฟล์นี้", name, prev))
			continue
		}
		seen[player.ID] = name

		if usedBackup {
			if moved, qErr := s.quarantine(name); qErr != nil {
				problems = append(problems, fmt.Sprintf("%s: กู้คืนจากไฟล์สำรองแล้ว แต่ย้ายไฟล์หลักที่เสียไม่ได้: %v", name, qErr))
			} else {
				problems = append(problems, fmt.Sprintf("%s: ไฟล์หลักเสีย — กู้คืนจาก .bak และย้ายไฟล์เสียไปที่ %s", name, moved))
			}
		}

		players = append(players, player)
	}
	if len(problems) > 0 {
		return players, fmt.Errorf("มีปัญหาไฟล์ save %d รายการ: %s", len(problems), strings.Join(problems, ", "))
	}
	return players, nil
}

// decodePlayer แปลง JSON เป็น Player และตรวจว่า id ตรงกับชื่อไฟล์
// คืน reason เป็นข้อความภาษาไทยเมื่อใช้ไม่ได้
func decodePlayer(raw []byte, id string) (*game.Player, string) {
	if len(raw) == 0 {
		return nil, "ไฟล์ว่างเปล่า"
	}
	var player game.Player
	if err := json.Unmarshal(raw, &player); err != nil {
		return nil, "JSON ไม่ถูกต้อง"
	}
	if player.ID == "" {
		return nil, "ไม่มี player id"
	}
	if player.ID != id {
		return nil, fmt.Sprintf("player id ในไฟล์ (%s) ไม่ตรงกับชื่อไฟล์", player.ID)
	}
	return &player, ""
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
// เขียนไฟล์หลักก่อนเสมอ แล้วค่อยเก็บรุ่นก่อนหน้าเป็น <id>.json.bak แบบ best-effort
// (ถ้าสำรองไม่สำเร็จก็ยังถือว่าการบันทึกหลักสำเร็จ — ผู้เล่นไม่ควรเสียความคืบหน้าเพราะ backup)
func (s *Store) SaveRaw(id string, raw []byte) error {
	if !validID(id) {
		return fmt.Errorf("player id ไม่ถูกต้อง: %q", id)
	}

	pretty, err := indentJSON(raw)
	if err != nil {
		return err
	}

	final := filepath.Join(s.dir, id+".json")
	old, oldErr := os.ReadFile(final)

	if err := s.atomicWrite(final, pretty); err != nil {
		return err
	}

	// สำรองรุ่นก่อนหน้าเป็น .bak หลังไฟล์หลักเขียนสำเร็จแล้ว
	// (atomic เช่นกัน — temp → rename) — ล้มเหลวได้โดยไม่ทำให้ save หลักเสีย
	if oldErr == nil {
		if !json.Valid(old) {
			// ไฟล์เดิมเสียอยู่แล้ว — อย่าเขียนทับ .bak ที่อาจยังกู้คืนได้
			slog.Warn("ไฟล์ save เดิมเสีย — ข้ามการสำรองทับ .bak", "player", id)
		} else if err := s.atomicWrite(final+".bak", old); err != nil {
			slog.Warn("สำรองไฟล์ save ก่อนหน้าไม่สำเร็จ", "player", id, "error", err)
		}
	} else if !os.IsNotExist(oldErr) {
		slog.Warn("อ่านไฟล์ save เดิมเพื่อสำรองไม่สำเร็จ", "player", id, "error", oldErr)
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

// Delete ลบไฟล์ save ของผู้เล่น (รวมไฟล์สำรอง)
func (s *Store) Delete(id string) error {
	if !validID(id) {
		return fmt.Errorf("player id ไม่ถูกต้อง")
	}
	for _, name := range []string{id + ".json", id + ".json.bak"} {
		err := os.Remove(filepath.Join(s.dir, name))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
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
