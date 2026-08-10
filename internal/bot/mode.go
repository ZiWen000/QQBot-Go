package bot

import (
	"fmt"
	"strings"
)

type ReplyMode string

const (
	ReplyModeOff     ReplyMode = "off"
	ReplyModePrivate ReplyMode = "private"
	ReplyModeGroupAt ReplyMode = "group_at"
	ReplyModeAll     ReplyMode = "all"
)

func ParseReplyMode(value string) (ReplyMode, error) {
	mode := ReplyMode(strings.ToLower(strings.TrimSpace(value)))
	switch mode {
	case ReplyModeOff, ReplyModePrivate, ReplyModeGroupAt, ReplyModeAll:
		return mode, nil
	default:
		return "", fmt.Errorf("invalid reply mode %q, allowed: off, private, group_at, all", value)
	}
}

func (m ReplyMode) AllowsPrivate() bool {
	return m == ReplyModePrivate || m == ReplyModeAll
}

func (m ReplyMode) AllowsGroupAt() bool {
	return m == ReplyModeGroupAt || m == ReplyModeAll
}
