package model

type Parse struct {
	AppId        string `json:"app_id"`
	Query        string `json:"query"`
	Stream       bool   `json:"stream"`
	Conversation string `json:"conversation"`
}
