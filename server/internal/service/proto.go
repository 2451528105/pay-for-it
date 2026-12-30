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

func ConverToPbRoomBusiness(business *model.RoomBusiness) *pb.RoomBusinessInfo {
	if business == nil {
		return nil
	}
	return &pb.RoomBusinessInfo{}
}

func ConverToPbSeatBusiness(business *model.SeatBussiness) *pb.SeatBusinessInfo {
	if business == nil {
		return nil
	}
	return &pb.SeatBusinessInfo{}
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
