package common

import "encoding/json"

type Message struct {
	AppId   string          `json:"appId"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}
