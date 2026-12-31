package service

import (
	"server/internal/model"
	"server/internal/pb"
)

func ConverToPbRoom(room *model.Room) *pb.RoomInfo {
	if room == nil {
		return nil
	}
	pbRoom := &pb.RoomInfo{
		RoomId:    room.ID,
		OwnerId:   room.OwnerID,
		Name:      room.Name,
		RoomType:  string(room.RoomType),
		GameMode:  string(room.GameMode),
		State:     string(room.Status),
		Bussiness: ConverToPbRoomBusiness(room.Bussiness),
	}
	pbRoom.SeatsInfo = make([]*pb.SeatInfo, 0)
	for _, seat := range room.Seats {
		pbRoom.SeatsInfo = append(pbRoom.SeatsInfo, ConverToPbSeat(seat))
	}
	return pbRoom
}

func ConverToPbSeat(seat *model.SeatInfo) *pb.SeatInfo {
	if seat == nil {
		return nil
	}
	return &pb.SeatInfo{
		Uid:       seat.UID,
		SeatId:    seat.SeatID,
		Nickname:  seat.Nickname,
		IconUrl:   seat.IconURL,
		Ready:     seat.Ready,
		Status:    string(seat.Status),
		Online:    seat.Online,
		Bussiness: ConverToPbSeatBusiness(seat.Bussiness),
	}
}

func ConverToPbGems(gems *model.Gems) *pb.GemsInfo {
	if gems == nil {
		return nil
	}
	return &pb.GemsInfo{
		Health:    int32(gems.Health),
		Mind:      int32(gems.Mind),
		Skill:     int32(gems.Skill),
		Cognition: int32(gems.Cognition),
		Social:    int32(gems.Social),
		Gold:      int32(gems.Gold),
	}
}

func ConverToPbRoomBusiness(business *model.RoomBusiness) *pb.RoomBusinessInfo {
	if business == nil {
		return nil
	}
	return &pb.RoomBusinessInfo{
		DeckLCount: int32(len(business.DeckL)),
		DeckMCount: int32(len(business.DeckM)),
		DeckHCount: int32(len(business.DeckH)),
		ShowL:      append([]string{}, business.ShowL[:]...),
		ShowM:      append([]string{}, business.ShowM[:]...),
		ShowH:      append([]string{}, business.ShowH[:]...),
		Bank:       ConverToPbGems(business.Bank),
	}
}

func ConverToPbSeatBusiness(business *model.SeatBussiness) *pb.SeatBusinessInfo {
	if business == nil {
		return nil
	}
	return &pb.SeatBusinessInfo{
		Gems:   ConverToPbGems(business.Gems),
		CardsL: append([]string{}, business.Cards_L...),
		CardsM: append([]string{}, business.Cards_M...),
		CardsH: append([]string{}, business.Cards_H...),
	}
}

func ConverToPbUser(user *model.User) *pb.UserInfo {
	if user == nil {
		return nil
	}
	return &pb.UserInfo{
		Uid:      user.UID,
		Nickname: user.Nickname,
		Sex:      user.Sex,
		Email:    user.Email,
		IconUrl:  user.IconURL,
	}
}
