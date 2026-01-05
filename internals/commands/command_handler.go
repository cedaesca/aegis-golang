package commands

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/cedaesca/aegis-golang/internals/models"
	"github.com/cedaesca/aegis-golang/internals/repositories"
	"github.com/redis/go-redis/v9"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

type CommandVisibility string
type ReplyActionType string
type CommandResponseEmoji string

const (
	CommandVisibilityPublic  CommandVisibility = "public"
	CommandVisibilityPrivate CommandVisibility = "private"
	CommandVisibilityAll     CommandVisibility = "all"
)

const (
	ReplyActionTypeMessage  ReplyActionType = "message"
	ReplyActionTypeReaction ReplyActionType = "reaction"
)

const (
	CommandResponseNotFound         CommandResponseEmoji = "❓"
	CommandResponseInvalidArguments CommandResponseEmoji = "❌"
	CommandResponseSuccess          CommandResponseEmoji = "✅"
	CommandResponseCooldown         CommandResponseEmoji = "⏳"
	CommandResponseForbidden        CommandResponseEmoji = "🚫"
)

const (
	CommandDefaultPersonalCooldown int = 10
	CommandDefaultGroupCooldown    int = 60
)

const (
	CommandNotFoundMessage      = "No se encontró ningún comando con ese nombre. Utilice /ayuda para ver los comandos disponibles."
	CommandPublicOnlyMessage    = "Éste comando solo puede utilizarse en el grupo."
	CommandInvalidTargetMessage = "El target del comando no es válido. Si es un número de teléfono asegúrese de incluir el código de país\n\nEjemplo: *+58*4145556667.\n\n*Nota*: No incluya el cero de la telefónica: ~0414~ -> *414*"
)

var ErrInvalidArgs = errors.New("invalid_args")
var ErrNoPerms = errors.New("no_permissions")
var ErrCooldown = errors.New("cooldown")
var ErrMustUseInPublic = errors.New("must_use_in_public")
var ErrInvalidTarget = errors.New("invalid_target")

type BaseCommand struct {
	Logger               *log.Logger
	trigger              string
	description          string
	groupCooldown        int
	personalCooldown     int
	enforceGroupCooldown bool
	isAdminOnly          bool
	visibility           CommandVisibility
}

type Command interface {
	Execute(ctx context.Context, args []string, exCtx *CommandExecutionContext) (*CommandResponse, error)
	Usage() error
	Base() *BaseCommand
}

type Reply struct {
	Type ReplyActionType
	Text string
}

type CommandResponse struct {
	Private *Reply
	Public  *Reply
}

type CommandExecutionContext struct {
	Sender           *models.User
	IsGroup          bool
	AegisPhoneNumber string
}

type CommandHandler struct {
	Logger         *log.Logger
	RedisClient    *redis.Client
	UserRepository *repositories.UserRepository
	commands       map[string]Command
}

func NewCommandHandler(l *log.Logger, urp *repositories.UserRepository, rc *redis.Client) *CommandHandler {
	return &CommandHandler{
		Logger:         l,
		UserRepository: urp,
		RedisClient:    rc,
		commands:       make(map[string]Command),
	}
}

func (h *CommandHandler) register(cmd Command) {
	base := cmd.Base()
	h.commands[base.trigger] = cmd
}

func (h *CommandHandler) Register(cmds []Command) {
	for _, cmd := range cmds {
		h.register(cmd)
	}
}

func (h *CommandHandler) Handle(wc *whatsmeow.Client, em *events.Message) {
	var input string

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if em.Message.GetExtendedTextMessage() != nil && em.Message.GetExtendedTextMessage().Text != nil && *em.Message.GetExtendedTextMessage().Text != "" {
		input = *em.Message.GetExtendedTextMessage().Text
	} else {
		input = em.Message.GetConversation()
	}

	if len(input) == 0 || input[0] != '/' {
		return
	}

	parts := strings.Fields(input[1:])

	if len(parts) == 0 {
		return
	}

	var sender *models.User

	isGroup := em.Info.IsGroup

	originalSenderJID := em.Info.Sender.String()

	sender, _ = h.UserRepository.FindByLID(ctx, originalSenderJID)

	if sender == nil {
		sender, _ = h.UserRepository.FindByPhoneNumber(ctx, originalSenderJID)
	}

	if sender == nil {
		jidWithoutDevice := stripDeviceResource(originalSenderJID)

		if jidWithoutDevice != originalSenderJID {
			sender, _ = h.UserRepository.FindByPhoneNumber(ctx, jidWithoutDevice)
		}
	}

	if sender == nil {
		h.Logger.Printf("ERROR: Non group participant interaction: %s", em.Info.Sender.String())
		return
	}

	cmdName := parts[0]
	args := parts[1:]

	cmd, exists := h.commands[cmdName]

	if !exists {
		h.Logger.Printf("ERROR: Unexistent command execution attempt - %s", sender.PhoneNumber)
		replyWithReaction(ctx, wc, em, string(CommandResponseNotFound))
		return
	}

	base := cmd.Base()

	if base.isAdminOnly && !sender.IsAdmin {
		h.Logger.Printf("ERROR: Unauthorized admin command execution attempt - %s", sender.PhoneNumber)
		replyWithReaction(ctx, wc, em, string(CommandResponseForbidden))
		return
	}

	hasCd, _ := h.isCommandOnCooldown(ctx, cmdName, em.Info.Chat.String(), isGroup)

	if hasCd {
		h.Logger.Printf("ERROR: Command execution attempt during cooldown - %s", sender.PhoneNumber)
		replyWithReaction(ctx, wc, em, string(CommandResponseCooldown))
		return
	}

	if !isGroup && base.visibility == CommandVisibilityPublic {
		h.Logger.Printf("ERROR: Command execution attempt in wrong visibility - %s", sender.PhoneNumber)
		replyWithTextMessage(ctx, wc, em, CommandPublicOnlyMessage)
		return
	}

	aegisJID := wc.Store.ID.String()
	re := regexp.MustCompile(`^(\d+)(:\d+)?(@s\.whatsapp\.net)$`)
	matches := re.FindStringSubmatch(aegisJID)
	var aegisPhoneNumber string

	if len(matches) == 4 {
		aegisPhoneNumber = matches[1] + matches[3]
	} else {
		aegisPhoneNumber = aegisJID
	}

	exCtx := &CommandExecutionContext{
		IsGroup:          isGroup,
		Sender:           sender,
		AegisPhoneNumber: aegisPhoneNumber,
	}

	response, err := cmd.Execute(ctx, args, exCtx)

	if err == ErrMustUseInPublic {
		h.Logger.Printf("ERROR: Command execution attempt in wrong visibility - %s", sender.PhoneNumber)

		replyWithTextMessage(ctx, wc, em, CommandPublicOnlyMessage)

		return
	}

	if err == ErrInvalidTarget {
		h.Logger.Printf("ERROR: Invalid target argument for command %s - %s", cmdName, sender.PhoneNumber)
	}

	if err == ErrInvalidTarget && exCtx.IsGroup {
		replyWithReaction(ctx, wc, em, string(CommandResponseInvalidArguments))
		return
	}

	if err == ErrInvalidTarget && !exCtx.IsGroup {
		replyWithTextMessage(ctx, wc, em, CommandInvalidTargetMessage)
		return
	}

	if err == ErrInvalidArgs || response == nil {
		h.Logger.Printf("ERROR: Invalid arguments for command %s - %s", cmdName, sender.PhoneNumber)

		replyWithReaction(ctx, wc, em, string(CommandResponseInvalidArguments))

		return
	}

	sendingResponse := response.Private

	if err != nil {
		h.Logger.Printf("ERROR: Executing command: %s - %v", base.trigger, err)
		return
	}

	if isGroup && response.Public != nil {
		sendingResponse = response.Public
	}

	h.setCooldown(ctx, cmd, em, isGroup)

	if sendingResponse.Type == ReplyActionTypeMessage {
		replyWithTextMessage(ctx, wc, em, sendingResponse.Text)
	} else {
		replyWithReaction(ctx, wc, em, sendingResponse.Text)
	}
}

func replyWithTextMessage(ctx context.Context, wc *whatsmeow.Client, em *events.Message, textMessage string) (whatsmeow.SendResponse, error) {
	return wc.SendMessage(ctx, em.Info.Chat, &waE2E.Message{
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

func replyWithReaction(ctx context.Context, wc *whatsmeow.Client, em *events.Message, emoji string) (whatsmeow.SendResponse, error) {
	reaction := wc.BuildReaction(em.Info.Chat, em.Info.Sender, em.Info.ID, emoji)

	return wc.SendMessage(ctx, em.Info.Chat, reaction)
}

func getRedisCooldownKey(commandTrigger string, chatJid string) string {
	return fmt.Sprintf("cooldown:%s:%s", commandTrigger, chatJid)
}

func (h *CommandHandler) setCooldown(ctx context.Context, cmd Command, em *events.Message, isGroup bool) error {
	var cdKey string

	var cd int

	base := cmd.Base()

	if isGroup && base.enforceGroupCooldown {
		cdKey = getRedisCooldownKey(base.trigger, em.Info.Chat.String())
		cd = base.groupCooldown
	} else {
		cdKey = getRedisCooldownKey(base.trigger, em.Info.Sender.String())
		cd = base.personalCooldown
	}

	_, err := h.RedisClient.Set(ctx, cdKey, "", time.Duration(cd)*time.Second).Result()

	return err
}

func (h *CommandHandler) isCommandOnCooldown(ctx context.Context, cn string, chatJid string, isGroup bool) (bool, error) {
	cdKey := getRedisCooldownKey(cn, chatJid)

	exists, err := h.RedisClient.Exists(ctx, cdKey).Result()

	if err != nil {
		return false, err
	}

	if exists == 1 {
		return true, nil
	}

	return false, nil
}

// stripDeviceResource removes the optional :device suffix from WhatsApp JIDs.
func stripDeviceResource(jid string) string {
	atIndex := strings.Index(jid, "@")
	if atIndex == -1 {
		return jid
	}

	user := jid[:atIndex]
	domain := jid[atIndex:]

	if colonIndex := strings.Index(user, ":"); colonIndex != -1 {
		return user[:colonIndex] + domain
	}

	return jid
}

func FormatLID(unformattedLID string) (string, error) {
	var formattedPattern = regexp.MustCompile(`^\d+@lid$`)

	if formattedPattern.MatchString(unformattedLID) {
		return unformattedLID, nil
	}

	var unformattedPattern = regexp.MustCompile(`^@\d+$`)

	if unformattedPattern.MatchString(unformattedLID) {
		return strings.TrimPrefix(unformattedLID, "@") + "@lid", nil
	}

	return "", ErrInvalidArgs
}

func FormatWhatsappPhoneNumber(unformattedPhoneNumber string) (string, error) {
	var digitsBuilder strings.Builder

	for _, char := range unformattedPhoneNumber {
		if char >= '0' && char <= '9' {
			digitsBuilder.WriteRune(char)
		}
	}

	normalized := digitsBuilder.String()

	if len(normalized) < 5 {
		return "", ErrInvalidTarget
	}

	return normalized + "@s.whatsapp.net", nil
}

func successReactionResponse() *Reply {
	return &Reply{
		Type: ReplyActionTypeReaction,
		Text: string(CommandResponseSuccess),
	}
}
