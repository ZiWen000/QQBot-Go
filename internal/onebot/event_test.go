package onebot

import (
	"encoding/json"
	"testing"
)

func TestEventGroupMentionAndPlainText(t *testing.T) {
	event := Event{
		SelfID:      123456,
		MessageType: "group",
		RawMessage:  "[CQ:at,qq=123456] 你好",
		Message: json.RawMessage(`[
			{"type":"at","data":{"qq":"123456"}},
			{"type":"text","data":{"text":" 你好 "}}
		]`),
	}

	if !event.IsAtSelf() {
		t.Fatal("expected event to mention self")
	}
	if got := event.PlainText(); got != "你好" {
		t.Fatalf("expected plain text 你好, got %q", got)
	}
}

func TestEventDoesNotMatchOtherMention(t *testing.T) {
	event := Event{
		SelfID:      123456,
		MessageType: "group",
		Message:     json.RawMessage(`[{"type":"at","data":{"qq":654321}}]`),
	}

	if event.IsAtSelf() {
		t.Fatal("did not expect event to mention self")
	}
}

func TestEventPlainTextFallsBackToRawMessage(t *testing.T) {
	event := Event{
		MessageType: "private",
		RawMessage:  " fallback message ",
		Message:     json.RawMessage(`"fallback message"`),
	}

	if got := event.PlainText(); got != "fallback message" {
		t.Fatalf("expected raw message fallback, got %q", got)
	}
}

func TestEventSupportsCQCodeMention(t *testing.T) {
	event := Event{
		SelfID:      123456,
		MessageType: "group",
		RawMessage:  "[CQ:at,qq=123456] CQ文本模式问题",
		Message:     json.RawMessage(`"[CQ:at,qq=123456] CQ文本模式问题"`),
	}

	if !event.IsAtSelf() {
		t.Fatal("expected CQ code to mention self")
	}
	if got := event.PlainText(); got != "CQ文本模式问题" {
		t.Fatalf("unexpected plain text %q", got)
	}
}
