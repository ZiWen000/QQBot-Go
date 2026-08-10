package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"qqbot/internal/entity"
	"qqbot/internal/llm"
	"qqbot/internal/onebot"
	"qqbot/internal/repository"
)

type DispatchResult struct {
	Status  string
	Replied bool
}

type Dispatcher struct {
	modeStore     *ReplyModeStore
	policy        *Policy
	rateLimiter   *RateLimiter
	messageRepo   *repository.MessageRepository
	auditRepo     *repository.AuditRepository
	llmClient     llm.Client
	promptBuilder *llm.PromptBuilder
	onebotClient  *onebot.Client
	contextCount  int
	maxReplyRunes int
}

func NewDispatcher(
	modeStore *ReplyModeStore,
	policy *Policy,
	rateLimiter *RateLimiter,
	messageRepo *repository.MessageRepository,
	auditRepo *repository.AuditRepository,
	llmClient llm.Client,
	promptBuilder *llm.PromptBuilder,
	onebotClient *onebot.Client,
	contextCount int,
	maxReplyRunes int,
) *Dispatcher {
	fmt.Println("[BotDispatcher] initialized, contextCount =", contextCount, "maxReplyRunes =", maxReplyRunes)
	return &Dispatcher{
		modeStore:     modeStore,
		policy:        policy,
		rateLimiter:   rateLimiter,
		messageRepo:   messageRepo,
		auditRepo:     auditRepo,
		llmClient:     llmClient,
		promptBuilder: promptBuilder,
		onebotClient:  onebotClient,
		contextCount:  contextCount,
		maxReplyRunes: maxReplyRunes,
	}
}

func (d *Dispatcher) Handle(ctx context.Context, event onebot.Event) (*DispatchResult, error) {
	if event.PostType == "message_sent" || event.UserID == event.SelfID {
		return &DispatchResult{Status: "self_message"}, nil
	}

	mode, err := d.modeStore.Get(ctx)
	if err != nil {
		return nil, err
	}
	if mode == ReplyModeOff {
		return &DispatchResult{Status: "mode_off"}, nil
	}

	userID := strconv.FormatInt(event.UserID, 10)
	groupID := ""
	if event.GroupID != 0 {
		groupID = strconv.FormatInt(event.GroupID, 10)
	}
	text := strings.TrimSpace(event.PlainText())
	if text == "" {
		return &DispatchResult{Status: "empty_text"}, nil
	}

	switch event.MessageType {
	case "private":
		if !mode.AllowsPrivate() {
			return &DispatchResult{Status: "mode_ignored"}, nil
		}
		if !d.policy.AllowsPrivate(userID) {
			return &DispatchResult{Status: "private_not_allowed"}, nil
		}
	case "group":
		if !mode.AllowsGroupAt() || !event.IsAtSelf() {
			return &DispatchResult{Status: "group_not_triggered"}, nil
		}
		if !d.policy.AllowsGroup(groupID) {
			return &DispatchResult{Status: "group_not_allowed"}, nil
		}
	default:
		return &DispatchResult{Status: "unsupported_message_type"}, nil
	}

	allowed, err := d.allow(ctx, event.MessageType, userID, groupID)
	if err != nil {
		d.writeReplyLog(ctx, event, mode, "failed", text, "", err, 0)
		return nil, err
	}
	if !allowed {
		rateErr := fmt.Errorf("rate limit exceeded")
		d.writeReplyLog(ctx, event, mode, "rate_limited", text, "", rateErr, 0)
		return &DispatchResult{Status: "rate_limited"}, nil
	}

	selfID := strconv.FormatInt(event.SelfID, 10)
	history, err := d.messageRepo.ListRecentContext(
		ctx,
		selfID,
		event.MessageType,
		userID,
		groupID,
		d.contextCount,
	)
	if err != nil {
		d.writeReplyLog(ctx, event, mode, "failed", text, "", err, 0)
		return nil, fmt.Errorf("load conversation context: %w", err)
	}

	var prompt []llm.Message
	if event.MessageType == "group" {
		prompt = d.promptBuilder.BuildGroup(history, userID)
	} else {
		prompt = d.promptBuilder.BuildPrivate(history, userID)
	}

	startedAt := time.Now()
	chatResult, chatErr := d.llmClient.Chat(ctx, prompt)
	duration := time.Since(startedAt)
	llmAuditErr := d.writeLLMCallLog(ctx, event, len(history), chatResult, chatErr, duration)
	if chatErr != nil {
		d.writeReplyLog(ctx, event, mode, "failed", text, "", chatErr, duration)
		return nil, chatErr
	}
	if llmAuditErr != nil {
		err := fmt.Errorf("write LLM call audit log: %w", llmAuditErr)
		d.writeReplyLog(ctx, event, mode, "failed", text, "", err, duration)
		return nil, err
	}

	replyText := truncateRunes(strings.TrimSpace(chatResult.Content), d.maxReplyRunes)
	if replyText == "" {
		err := fmt.Errorf("AI reply is empty after filtering")
		d.writeReplyLog(ctx, event, mode, "failed", text, "", err, duration)
		return nil, err
	}

	replyLog := d.newReplyLog(event, mode, "pending", text, replyText, nil, duration)
	if err := d.auditRepo.InsertBotReply(ctx, replyLog); err != nil {
		return nil, fmt.Errorf("write pending bot reply audit log: %w", err)
	}

	if event.MessageType == "group" {
		_, err = d.onebotClient.SendGroupMentionMessage(ctx, groupID, userID, replyText)
	} else {
		_, err = d.onebotClient.SendPrivateMessage(ctx, userID, replyText)
	}
	if err != nil {
		updateErr := d.auditRepo.UpdateBotReplyResult(
			ctx,
			replyLog.ID,
			"failed",
			truncateRunes(err.Error(), 2000),
			time.Since(startedAt).Milliseconds(),
		)
		if updateErr != nil {
			fmt.Println("[BotDispatcher] update failed reply audit log failed, err =", updateErr)
		}
		return nil, fmt.Errorf("send OneBot reply: %w", err)
	}

	if err := d.auditRepo.UpdateBotReplyResult(
		ctx,
		replyLog.ID,
		"success",
		"",
		time.Since(startedAt).Milliseconds(),
	); err != nil {
		fmt.Println("[BotDispatcher] update successful reply audit log failed, id =", replyLog.ID, "err =", err)
	}
	fmt.Println("[BotDispatcher] reply sent, messageType =", event.MessageType, "userID =", userID)
	return &DispatchResult{Status: "replied", Replied: true}, nil
}

func (d *Dispatcher) allow(ctx context.Context, messageType string, userID string, groupID string) (bool, error) {
	if messageType == "group" {
		return d.rateLimiter.AllowGroup(ctx, userID, groupID)
	}
	return d.rateLimiter.AllowPrivate(ctx, userID)
}

func (d *Dispatcher) writeLLMCallLog(
	ctx context.Context,
	event onebot.Event,
	contextCount int,
	result *llm.ChatResult,
	callErr error,
	duration time.Duration,
) error {
	status := "success"
	errorMessage := ""
	promptTokens := 0
	completionTokens := 0
	if result != nil {
		promptTokens = result.PromptTokens
		completionTokens = result.CompletionTokens
	}
	if callErr != nil {
		status = "failed"
		errorMessage = callErr.Error()
	}

	log := &entity.LLMCallLogDO{
		SelfID:           strconv.FormatInt(event.SelfID, 10),
		TriggerMessageID: strconv.FormatInt(event.MessageID, 10),
		MessageType:      event.MessageType,
		GroupID:          formatOptionalID(event.GroupID),
		UserID:           strconv.FormatInt(event.UserID, 10),
		Model:            d.llmClient.Model(),
		ContextCount:     contextCount,
		Status:           status,
		PromptTokens:     promptTokens,
		CompletionTokens: completionTokens,
		DurationMS:       duration.Milliseconds(),
		ErrorMessage:     truncateRunes(errorMessage, 2000),
	}
	return d.auditRepo.InsertLLMCall(ctx, log)
}

func (d *Dispatcher) writeReplyLog(
	ctx context.Context,
	event onebot.Event,
	mode ReplyMode,
	status string,
	requestText string,
	replyText string,
	replyErr error,
	duration time.Duration,
) {
	log := d.newReplyLog(event, mode, status, requestText, replyText, replyErr, duration)
	if err := d.auditRepo.InsertBotReply(ctx, log); err != nil {
		fmt.Println("[BotDispatcher] write bot reply log failed, err =", err)
	}
}

func (d *Dispatcher) newReplyLog(
	event onebot.Event,
	mode ReplyMode,
	status string,
	requestText string,
	replyText string,
	replyErr error,
	duration time.Duration,
) *entity.BotReplyLogDO {
	errorMessage := ""
	if replyErr != nil {
		errorMessage = replyErr.Error()
	}
	return &entity.BotReplyLogDO{
		SelfID:           strconv.FormatInt(event.SelfID, 10),
		TriggerMessageID: strconv.FormatInt(event.MessageID, 10),
		MessageType:      event.MessageType,
		GroupID:          formatOptionalID(event.GroupID),
		UserID:           strconv.FormatInt(event.UserID, 10),
		ReplyMode:        string(mode),
		Status:           status,
		RequestText:      truncateRunes(requestText, 4000),
		ReplyText:        truncateRunes(replyText, 4000),
		ErrorMessage:     truncateRunes(errorMessage, 2000),
		DurationMS:       duration.Milliseconds(),
	}
}

func truncateRunes(value string, limit int) string {
	if limit <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func formatOptionalID(value int64) string {
	if value == 0 {
		return ""
	}
	return strconv.FormatInt(value, 10)
}
