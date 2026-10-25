package game

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// ชนิดของภารกิจ
const (
	QuestHarvest = "harvest"
	QuestEarn    = "earn"
	QuestOrders  = "orders"
	QuestPlant   = "plant"
)

// rollQuest สุ่มภารกิจใหม่หนึ่งรายการ
func rollQuest(p *Player, now int64) {
	kinds := []string{QuestHarvest, QuestEarn, QuestOrders, QuestPlant}
	kind := kinds[rand.IntN(len(kinds))]

	quest := Quest{Kind: kind}
	switch kind {
	case QuestHarvest:
		quest.Target = 6 + rand.IntN(8)
		quest.Title = fmt.Sprintf("เก็บเกี่ยวพืช %d ครั้ง", quest.Target)
		quest.RewardCoins = 60 + quest.Target*18
		quest.RewardXP = 15 + quest.Target*2
	case QuestEarn:
		quest.Target = (2 + rand.IntN(8)) * 100
		quest.Title = fmt.Sprintf("ขายพืชให้ได้ %d เหรียญ", quest.Target)
		quest.RewardCoins = int(math.Round(float64(quest.Target) * 0.35))
		quest.RewardXP = 25 + quest.Target/60
	case QuestOrders:
		quest.Target = 2 + rand.IntN(3)
		quest.Title = fmt.Sprintf("ส่งออเดอร์ให้ลูกค้า %d ราย", quest.Target)
		quest.RewardCoins = 100 + quest.Target*70
		quest.RewardXP = 20 + quest.Target*10
	case QuestPlant:
		quest.Target = 6 + rand.IntN(7)
		quest.Title = fmt.Sprintf("ปลูกเมล็ดพันธุ์ %d ต้น", quest.Target)
		quest.RewardCoins = 50 + quest.Target*12
		quest.RewardXP = 10 + quest.Target
	}

	p.Seq++
	quest.ID = fmt.Sprintf("q-%d-%d", now, p.Seq)
	quest.Ready = false
	p.Quests = append(p.Quests, quest)
	if len(p.Quests) > QuestSlots {
		p.Quests = p.Quests[len(p.Quests)-QuestSlots:]
	}
}

// bumpQuest เพิ่มความคืบหน้าให้ภารกิจที่ตรงชนิด
func bumpQuest(p *Player, kind string, amount int) {
	if amount <= 0 {
		return
	}
	for i := range p.Quests {
		if p.Quests[i].Kind == kind && p.Quests[i].Progress < p.Quests[i].Target {
			p.Quests[i].Progress += amount
			if p.Quests[i].Progress > p.Quests[i].Target {
				p.Quests[i].Progress = p.Quests[i].Target
			}
		}
	}
}

// resetReady อัปเดตธง Ready ให้ตรงกับความคืบหน้า
func (p *Player) resetReady() {
	for i := range p.Quests {
		p.Quests[i].Ready = p.Quests[i].Progress >= p.Quests[i].Target
	}
}
