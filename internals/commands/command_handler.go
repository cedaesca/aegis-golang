package commands

import (
	"context"
	"errors"
	"strings"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

type CommandVisibility string
type ReplyActionType string
type CommandResponseEmoji string

const (
	CommandVisibilityPublic  CommandVisibility = "PUBLIC"
	CommandVisibilityPrivate CommandVisibility = "PRIVATE"
)

const (
	ReplyActionTypeMessage  ReplyActionType = "message"
	ReplyActionTypeReaction ReplyActionType = "reaction"
)

const (
	CommandResponseNotFound         CommandResponseEmoji = "❓"
	CommandResponseInvalidArguments CommandResponseEmoji = "❌"
	CommandResponseSuccess          CommandResponseEmoji = "✅"
)

var ErrInvalidArgs = errors.New("invalid_args")
var ErrNoPerms = errors.New("no_permissions")
var ErrCooldown = errors.New("cooldown")

type Command interface {
	Execute(args []string) (*CommandResponse, error)
	Usage() error
	Trigger() string
	Description() string
	GroupCooldown() int
	EnforceGroupCooldown() bool
	IsAdminOnly() bool
	Visibility() CommandVisibility
}

type Reply struct {
	Type ReplyActionType
	Text string
}

type CommandResponse struct {
	Private *Reply
	Public  *Reply
}

type CommandHandler struct {
	commands map[string]Command
}

func NewCommandHandler() *CommandHandler {
	return &CommandHandler{
		commands: make(map[string]Command),
	}
}

func (h *CommandHandler) register(name string, cmd Command) {
	h.commands[name] = cmd
}

func (h *CommandHandler) Register(cmds []Command) {
	for _, cmd := range cmds {
		h.register(cmd.Trigger(), cmd)
	}
}

func (h *CommandHandler) Handle(wc *whatsmeow.Client, em *events.Message) {
	input := em.Message.GetConversation()

	if len(input) == 0 || input[0] != '/' {
		return
	}

	parts := strings.Fields(input[1:])

	if len(parts) == 0 {
		return
	}

	cmdName := parts[0]
	args := parts[1:]

	cmd, exists := h.commands[cmdName]
	isGroup := em.Info.IsGroup

	if !exists {
		replyWithReaction(wc, em, string(CommandResponseNotFound))
		return
	}

	response, _ := cmd.Execute(args)
	sendingResponse := response.Private

	if isGroup && response.Public != nil {
		sendingResponse = response.Public
	}

	if sendingResponse.Type == ReplyActionTypeMessage {
		replyWithTextMessage(wc, em, sendingResponse.Text)
	} else {
		replyWithReaction(wc, em, sendingResponse.Text)
	}
}

func replyWithTextMessage(wc *whatsmeow.Client, em *events.Message, textMessage string) (whatsmeow.SendResponse, error) {
	return wc.SendMessage(context.Background(), em.Info.Chat, &waE2E.Message{
		ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text: proto.String(textMessage),
			ContextInfo: &waE2E.ContextInfo{
				StanzaID:      proto.String(em.Info.ID),
				QuotedMessage: em.Message,
				Participant:   proto.String(em.Info.Sender.String()),
			},
		},
	})
}

func replyWithReaction(wc *whatsmeow.Client, em *events.Message, emoji string) (whatsmeow.SendResponse, error) {
	reaction := wc.BuildReaction(em.Info.Chat, em.Info.Sender, em.Info.ID, emoji)

	return wc.SendMessage(context.Background(), em.Info.Chat, reaction)
}
