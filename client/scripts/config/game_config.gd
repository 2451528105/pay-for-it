class_name GameConfig
extends RefCounted

# 房间类型
const room_type_custom := "CUSTOM" #自定义房间
const room_type_match := "CUSTOM" #匹配房间
const room_type_rank := "CUSTOM" #排位赛房间

# 房间状态
const room_type_waiting := "WAITING" #等待阶段
const room_type_playing := "PLAYING" #游戏阶段
const room_type_settle := "SETTLE" #结算阶段
const room_type_dismissed := "DISMISSED" #已经解散

# 游戏模式
const game_mode_battle := "BATTLE" #单挑模式
const game_mode_three := "THREE" #三人模式
const game_mode_four := "FOUR" #四人模式

# 座位状态
const seat_status_empty := "EMPTY" #在座位上
const seat_status_on := "ON" #在座位上
const seat_status_exit := "EXIT" #退出座位
const seat_status_escape := "ESCAPE" #逃跑
