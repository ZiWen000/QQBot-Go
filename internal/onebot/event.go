package onebot

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

type Event struct {
	Time        int64           `json:"time"`
	SelfID      int64           `json:"self_id"`
	PostType    string          `json:"post_type"`
	MessageType string          `json:"message_type"`
	SubType     string          `json:"sub_type"`
	MessageID   int64           `json:"message_id"`
	MessageSeq  int64           `json:"message_seq"`
	GroupID     int64           `json:"group_id"`
	UserID      int64           `json:"user_id"`
	RawMessage  string          `json:"raw_message"`
	Message     json.RawMessage `json:"message"`
	Sender      EventSender     `json:"sender"`
}

type EventSender struct {
	UserID   int64  `json:"user_id"`
	Nickname string `json:"nickname"`
	Card     string `json:"card"`
	Role     string `json:"role"`
}

type MessageSegment struct {
	Type string                     `json:"type"`
	Data map[string]json.RawMessage `json:"data"`
}

func (e Event) IsMessage() bool {
	return e.PostType == "message" || e.PostType == "message_sent"
}

func (e Event) IsAtSelf() bool {
	if e.MessageType != "group" || e.SelfID == 0 {
		return false
	}

	for _, segment := range parseSegments(e.Message) {
		if segment.Type != "at" {
			continue
		}
		if rawQQ, ok := segment.Data["qq"]; ok && rawScalar(rawQQ) == strconv.FormatInt(e.SelfID, 10) {
			return true
		}
	}
	selfID := strconv.FormatInt(e.SelfID, 10)
	return strings.Contains(e.RawMessage, "[CQ:at,qq="+selfID+"]") ||
		strings.Contains(e.RawMessage, "[CQ:at,qq="+selfID+",")
}

func (e Event) PlainText() string {
	segments := parseSegments(e.Message)
	if len(segments) == 0 {
		return e.rawPlainText()
	}

	var builder strings.Builder
	for _, segment := range segments {
		if segment.Type != "text" {
			continue
		}
		rawText, ok := segment.Data["text"]
		if !ok {
			continue
		}
		var text string
		if err := json.Unmarshal(rawText, &text); err == nil {
			builder.WriteString(text)
		}
	}

	text := strings.TrimSpace(builder.String())
	if text == "" {
		return e.rawPlainText()
	}
	return text
}

func (e Event) SenderDisplayName() string {
	if strings.TrimSpace(e.Sender.Card) != "" {
		return strings.TrimSpace(e.Sender.Card)
	}
	return strings.TrimSpace(e.Sender.Nickname)
}

func parseSegments(raw json.RawMessage) []MessageSegment {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	var segments []MessageSegment
	if err := json.Unmarshal(raw, &segments); err != nil {
		return nil
	}
	return segments
}

func rawScalar(raw json.RawMessage) string {
	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		return value
	}
	return strings.TrimSpace(string(raw))
}

func (e Event) rawPlainText() string {
	text := strings.TrimSpace(e.RawMessage)
	if e.SelfID == 0 {
		return text
	}
	selfID := strconv.FormatInt(e.SelfID, 10)
	text = strings.ReplaceAll(text, "[CQ:at,qq="+selfID+"]", "")
	return strings.TrimSpace(text)
}
