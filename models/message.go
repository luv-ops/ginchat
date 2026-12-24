package models

import (
	"time"
)

type Message struct {
	ID       uint      `json:"id"`
	MsgId    string    `json:"msg_id"` //用于kafka溯源id
	FromId   string    `json:"fromId"`
	TargetId string    `json:"targetId"`
	Type     string    `json:"type"`  //单聊，群聊 ,好友请求 chat ,groupMessage,friendRequest
	Media    int       `json:"media"` //图片，文本，音频
	Content  string    `json:"content"`
	MsgType  int       `json:"msgType"` // 0 文本 1 图片  (后续可以扩展为2 音频)
	CreateAt time.Time `json:"createAt" gorm:"precision:0;autoCreateTime"`
}
type MessageVO struct {
	Message
	FromName   string `json:"name"`
	FromAvatar string `json:"avatar"`
}
type FriendReqMsg struct {
	FriendId string    `json:"friendId"`
	TargetId string    `json:"targetId"`
	Type     string    `json:"type"` //单聊，群聊 upload group,friendRequest
	CreateAt time.Time `json:"createAt" gorm:"precision:0;autoCreateTime"`
	Name     string    `json:"name"`
	Avatar   string    `json:"avatar"`
	Status   uint      `json:"status"`
}

type MessageReq struct {
	PeerId string `form:"peerId" json:"peerId"`
	Page   int    `form:"page" json:"page"`
	Size   int    `form:"size" json:"size"`
	Type   string `form:"type" json:"type"` //chat单聊 groupMessage群聊
}
