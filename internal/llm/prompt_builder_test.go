package llm

import (
	"strings"
	"testing"

	"qqbot/internal/entity"
)

func TestPromptBuilderBuildGroupTargetsTriggerUser(t *testing.T) {
	builder := NewPromptBuilder("system")
	messages := []entity.MessageDO{
		{UserID: "10001", SenderNickname: "Alice", MessageText: "前文"},
		{UserID: "10002", SenderNickname: "Bob", MessageText: "问题"},
	}

	prompt := builder.BuildGroup(messages, "10002")
	if len(prompt) != 4 {
		t.Fatalf("expected 4 prompt messages, got %d", len(prompt))
	}
	if !strings.Contains(prompt[2].Content, "Bob(QQ:10002)") {
		t.Fatalf("expected group participant identity, got %q", prompt[2].Content)
	}
	if !strings.Contains(prompt[3].Content, "10002") {
		t.Fatalf("expected target user in final instruction, got %q", prompt[3].Content)
	}
}
