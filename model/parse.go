package model

type Parse struct {
	AppId          string `json:"app_id"`
	Query          string `json:"query"`
	Stream         bool   `json:"stream"`
	ConversationId string `json:"conversation_id"`
}
