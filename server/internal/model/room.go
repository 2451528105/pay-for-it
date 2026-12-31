package model

import (
	"math/rand/v2"
	"server/internal/config"
	"server/pkg/consts"
)

type Room struct {
	ID        int64             `gorm:"primaryKey" json:"id" redis:"id"`      // 房间ID
	Name      string            `json:"name" redis:"name"`                    // 房间名称
	OwnerID   string            `json:"owner_id" redis:"owner_id"`            // 房主ID
	RoomType  consts.RoomType   `json:"room_type" redis:"room_type"`          // 房间类型
	GameMode  consts.GameMode   `json:"game_mode" redis:"game_mode"`          // 游戏模式
	Status    consts.RoomStatus `json:"status" redis:"status"`                // 房间状态
	Seats     []*SeatInfo       `gorm:"-" json:"seats" redis:"seats"`         // 座位信息
	Bussiness *RoomBusiness     `gorm:"-" json:"bussiness" redis:"bussiness"` // 房间业务信息
}

type RoomBusiness struct {
	DeckL []string  `json:"deck_l" redis:"deck_l"` // 低级牌库
	DeckM []string  `json:"deck_m" redis:"deck_m"` // 中级牌库
	DeckH []string  `json:"deck_h" redis:"deck_h"` // 高级牌库
	ShowL [5]string `json:"show_l" redis:"show_l"` // 低级展示，固定 5 张
	ShowM [4]string `json:"show_m" redis:"show_m"` // 中级展示，固定 4 张
	ShowH [3]string `json:"show_h" redis:"show_h"` // 高级展示，固定 3 张
	Bank  *Gems     `json:"bank" redis:"bank"`     // 公共宝石
}

type Gems struct {
	Health    int `json:"health" redis:"health"`       // 健康
	Mind      int `json:"mind" redis:"mind"`           // 心态
	Skill     int `json:"skill" redis:"skill"`         // 技能
	Cognition int `json:"cognition" redis:"cognition"` // 认知
	Social    int `json:"social" redis:"social"`       // 人缘
	Gold      int `json:"gold" redis:"gold"`           // 黄金
}

func (g *Gems) GemsFit(cost config.GrowthCardCost) bool {
	goldCount := g.Gold
	if g.Health < cost.Health {
		goldCount -= cost.Health - g.Health
	}
	if g.Mind < cost.Mind {
		goldCount -= cost.Mind - g.Mind
	}
	if g.Skill < cost.Skill {
		goldCount -= cost.Skill - g.Skill
	}
	if g.Cognition < cost.Cognition {
		goldCount -= cost.Cognition - g.Cognition
	}
	if g.Social < cost.Social {
		goldCount -= cost.Social - g.Social
	}
	if g.Health > cost.Health || g.Mind > cost.Mind || g.Skill > cost.Skill || g.Cognition > cost.Cognition || g.Social > cost.Social {
		return false
	}
	if goldCount < 0 {
		return false
	}
	return true
}

func (r *Room) GetSeatByUID(uid string) *SeatInfo {
	for _, s := range r.Seats {
		if s.UID == uid {
			return s
		}
	}
	return nil
}

func (r *Room) GetUserCount() int {
	count := 0
	for _, s := range r.Seats {
		if s.UID != "" {
			count++
		}
	}
	return count
}

func (r *Room) GetUids(except string) []string {
	uids := make([]string, 0)
	for _, s := range r.Seats {
		if s.UID == "" || s.UID == except {
			continue
		}
		uids = append(uids, s.UID)
	}
	return uids
}

func (r *Room) TotalReady() bool {
	if r.Seats == nil || len(r.Seats) != 4 || r.Status != consts.RoomStatus_Waiting {
		return false
	}
	for _, seatInfo := range r.Seats {
		if seatInfo.UID == "" || seatInfo.Ready != true {
			return false
		}
	}
	return true
}

// 游戏开始
func (r *Room) GameStart() {
	r.Status = consts.RoomStatus_Playing
	r.businessInit()
	for _, seat := range r.Seats {
		seat.BussinessInit()
	}
}

// 初始化业务区
func (r *Room) businessInit() {
	r.Bussiness = &RoomBusiness{}
	r.Bussiness.DeckL = config.Cards.Codes(string(consts.CardLevel_L))
	r.Bussiness.DeckM = config.Cards.Codes(string(consts.CardLevel_M))
	r.Bussiness.DeckH = config.Cards.Codes(string(consts.CardLevel_H))
	r.shuffle(consts.CardLevel_L)
	r.shuffle(consts.CardLevel_M)
	r.shuffle(consts.CardLevel_H)

	r.Bussiness.Bank = &Gems{
		Health:    consts.GemCount,
		Mind:      consts.GemCount,
		Skill:     consts.GemCount,
		Cognition: consts.GemCount,
		Social:    consts.GemCount,
		Gold:      consts.GemCount,
	}
	r.InitShowRegion()
}

// 根据等级获取牌堆
func (r *Room) getDeckByLevel(level consts.CardLevel) []string {
	var cards []string
	switch level {
	case consts.CardLevel_L:
		cards = r.Bussiness.DeckL
	case consts.CardLevel_M:
		cards = r.Bussiness.DeckM
	case consts.CardLevel_H:
		cards = r.Bussiness.DeckH
	}
	return cards
}

// 根据等级获取展示区
func (r *Room) getShowRegionByLevel(level consts.CardLevel) []string {
	var cards []string
	switch level {
	case consts.CardLevel_L:
		cards = r.Bussiness.ShowL[:]
	case consts.CardLevel_M:
		cards = r.Bussiness.ShowM[:]
	case consts.CardLevel_H:
		cards = r.Bussiness.ShowH[:]
	}
	return cards
}

// 根据等级洗牌
func (r *Room) shuffle(level consts.CardLevel) {
	cards := r.getDeckByLevel(level)
	rand.Shuffle(len(cards), func(i, j int) {
		cards[i], cards[j] = cards[j], cards[i]
	})
}

// 处理玩家选中的卡
func (r *Room) DealCards(level consts.CardLevel, seatId int, cardIdx int, payGems Gems) {
	showRegion := r.getShowRegionByLevel(level)
	deck := r.getDeckByLevel(level)
	le := len(showRegion)
	if le <= cardIdx || showRegion[cardIdx] == "" {
		return
	}

	//计算价值是否足够 这里默认用宝石，不够再从黄金凑
	cardInfo := config.Cards.Get(string(level), showRegion[cardIdx])
	if cardInfo == nil {
		return
	}
	//支付宝石是否匹配
	if !payGems.GemsFit(cardInfo.Cost) {
		return
	}
	// 座位宝石数量是否足够
	seatInfo := r.Seats[seatId]
	if !seatInfo.PayGems(payGems) {
		return
	}
	seatInfo.AddCard(level, showRegion[cardIdx])
	nextCardCode := ""
	if len(deck) > 0 {
		nextCardCode = deck[len(deck)-1]
		deck = deck[:len(deck)-1]
	}
	showRegion[cardIdx] = nextCardCode
}

// 初始化展示区
func (r *Room) InitShowRegion() {
	if len(r.Bussiness.DeckL) < len(r.Bussiness.ShowL) ||
		len(r.Bussiness.DeckM) < len(r.Bussiness.ShowM) ||
		len(r.Bussiness.DeckH) < len(r.Bussiness.ShowH) {
		return
	}
	for i := range r.Bussiness.ShowL {
		cardCode := r.Bussiness.DeckL[len(r.Bussiness.DeckL)-1]
		r.Bussiness.DeckL = r.Bussiness.DeckL[:len(r.Bussiness.DeckL)-1]
		r.Bussiness.ShowL[i] = cardCode
	}
	for i := range r.Bussiness.ShowM {
		cardCode := r.Bussiness.DeckM[len(r.Bussiness.DeckM)-1]
		r.Bussiness.DeckM = r.Bussiness.DeckM[:len(r.Bussiness.DeckM)-1]
		r.Bussiness.ShowM[i] = cardCode
	}
	for i := range r.Bussiness.ShowH {
		cardCode := r.Bussiness.DeckH[len(r.Bussiness.DeckH)-1]
		r.Bussiness.DeckH = r.Bussiness.DeckH[:len(r.Bussiness.DeckH)-1]
		r.Bussiness.ShowH[i] = cardCode
	}
}

func (r *Room) CheckWin() bool {
	for _, seat := range r.Seats {
		if seat.Score() >= consts.TargetScore {
			return true
		}
	}
	return false
}
