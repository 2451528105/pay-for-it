package model

import (
	"server/internal/config"
	"server/pkg/consts"
)

type SeatInfo struct {
	UID       string            `json:"uid" redis:"uid"`
	SeatID    int32             `json:"seat_id" redis:"seat_id"`
	Nickname  string            `json:"nickname" redis:"nickname"`
	IconURL   string            `json:"icon_url" redis:"icon_url"`
	Ready     bool              `json:"ready" redis:"ready"`
	Online    bool              `json:"online" redis:"online"`
	Status    consts.SeatStatus `json:"status" redis:"status"`
	Bussiness *SeatBussiness    `json:"bussiness" redis:"bussiness"`
}

type SeatBussiness struct {
	Gems    *Gems    `json:"gems" redis:"gems"`
	Cards_L []string `json:"cards_l" redis:"cards_l"`
	Cards_M []string `json:"cards_m" redis:"cards_m"`
	Cards_H []string `json:"cards_h" redis:"cards_h"`
}

func (s *SeatInfo) BussinessInit() {
	s.Bussiness = &SeatBussiness{}
	s.Bussiness.Gems = &Gems{}
	s.Bussiness.Cards_L = []string{}
	s.Bussiness.Cards_M = []string{}
	s.Bussiness.Cards_H = []string{}
}

// 支付宝石
func (s *SeatInfo) PayGems(payList Gems) bool {
	if payList.Health > s.Bussiness.Gems.Health {
		return false
	}
	if payList.Mind > s.Bussiness.Gems.Mind {
		return false
	}
	if payList.Skill > s.Bussiness.Gems.Skill {
		return false
	}
	if payList.Cognition > s.Bussiness.Gems.Cognition {
		return false
	}
	if payList.Social > s.Bussiness.Gems.Social {
		return false
	}
	s.Bussiness.Gems.Health -= payList.Health
	s.Bussiness.Gems.Mind -= payList.Mind
	s.Bussiness.Gems.Skill -= payList.Skill
	s.Bussiness.Gems.Cognition -= payList.Cognition
	s.Bussiness.Gems.Social -= payList.Social
	return true
}

// 添加卡
func (s *SeatInfo) AddCard(level consts.CardLevel, cardCode string) {
	switch level {
	case consts.CardLevel_L:
		s.Bussiness.Cards_L = append(s.Bussiness.Cards_L, cardCode)
	case consts.CardLevel_M:
		s.Bussiness.Cards_M = append(s.Bussiness.Cards_M, cardCode)
	case consts.CardLevel_H:
		s.Bussiness.Cards_H = append(s.Bussiness.Cards_H, cardCode)
	}
}

func (s *SeatInfo) Score() int {
	score := 0
	for _, card := range s.Bussiness.Cards_L {
		cardInfo := config.Cards.Get(string(consts.CardLevel_L), card)
		if cardInfo == nil {
			continue
		}
		score += cardInfo.Point
	}
	for _, card := range s.Bussiness.Cards_M {
		cardInfo := config.Cards.Get(string(consts.CardLevel_M), card)
		if cardInfo == nil {
			continue
		}
		score += cardInfo.Point
	}
	for _, card := range s.Bussiness.Cards_H {
		cardInfo := config.Cards.Get(string(consts.CardLevel_H), card)
		if cardInfo == nil {
			continue
		}
		score += cardInfo.Point
	}
	return score
}
