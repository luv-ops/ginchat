package service

import (
	"GinChat/mapper"
	"GinChat/models"
)

type ConversationService struct {
	conversationMapper *mapper.ConversationMapper
}

func NewConversationService(cM *mapper.ConversationMapper) *ConversationService {
	return &ConversationService{
		conversationMapper: cM,
	}
}
func (s *ConversationService) ConversationList(userId string) ([]models.ConversationInfo, error) {
	var list []models.ConversationInfo
	err := s.conversationMapper.ConversationList(userId, &list)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (s *ConversationService) ClearUnreadCount(userId string, peerId string) error {
	return s.conversationMapper.ClearUnreadCount(userId, peerId)
}
