package commands

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/cedaesca/aegis-golang/internals/models"
	"github.com/cedaesca/aegis-golang/internals/repositories"
)

const (
	actionGive   string = "dar"
	actionShow   string = "mostrar"
	actionRemove string = "quitar"
	actionCheck  string = "check"
)

const checkMyselfTarget string = "yo"
const negativeRepArg string = "negativa"
const negativeRepArgAlt string = "negativo"

type ReputationCommand struct {
	BaseCommand
	UserRepository       *repositories.UserRepository
	ReputationRepository *repositories.ReputationRepository
}

func NewReputationCommand(l *log.Logger, uRep *repositories.UserRepository, rRep *repositories.ReputationRepository) *ReputationCommand {
	return &ReputationCommand{
		BaseCommand: BaseCommand{
			Logger:               l,
			trigger:              "rep",
			description:          "Interactúa con la reputación personal o de otro participante",
			groupCooldown:        CommandDefaultGroupCooldown,
			personalCooldown:     CommandDefaultPersonalCooldown,
			enforceGroupCooldown: false,
			isAdminOnly:          false,
			visibility:           CommandVisibilityAll,
		},
		UserRepository:       uRep,
		ReputationRepository: rRep,
	}
}

func (c *ReputationCommand) Execute(ctx context.Context, args []string, exCtx *CommandExecutionContext) (*CommandResponse, error) {
	if len(args) < 2 {
		return nil, ErrInvalidArgs
	}

	action := args[0]

	if action != actionShow && len(args) > 3 {
		return nil, ErrInvalidArgs
	}

	targetArgs := args[1:]
	target := targetArgs[0]

	if action == actionShow {
		target = strings.TrimSpace(strings.Join(targetArgs, " "))
	}

	if action == actionGive {
		var isPositiveRep bool

		if len(args) == 3 {
			if args[2] == negativeRepArg || args[2] == negativeRepArgAlt {
				isPositiveRep = false
			} else {
				isPositiveRep = true
			}
		} else {
			isPositiveRep = true
		}

		return c.giveReputation(ctx, target, isPositiveRep, exCtx)
	}

	if action == actionShow {
		return c.showReputation(ctx, target, exCtx)
	}

	return nil, nil
}

func (c *ReputationCommand) giveReputation(ctx context.Context, target string, isPositive bool, exCtx *CommandExecutionContext) (*CommandResponse, error) {
	if !exCtx.IsGroup {
		return nil, ErrMustUseInPublic
	}

	targetLID, err := FormatLID(target)

	if err != nil {
		return nil, err
	}

	targetUser, err := c.UserRepository.FindByLID(ctx, targetLID)

	if err != nil {
		return nil, err
	}

	_, err = c.ReputationRepository.GiveReputation(ctx, exCtx.Sender, targetUser, isPositive)

	if err != nil {
		c.Logger.Printf("ERROR: Registering reputation: %v", err)
		return nil, err
	}

	return &CommandResponse{
		Private: &Reply{
			Type: ReplyActionTypeReaction,
			Text: string(CommandResponseSuccess),
		},
	}, nil
}

func (c *ReputationCommand) showReputation(ctx context.Context, target string, exCtx *CommandExecutionContext) (*CommandResponse, error) {
	var targetSearchValue string
	var err error

	if exCtx.IsGroup {
		targetSearchValue, err = FormatLID(target)
	} else {
		targetSearchValue, err = FormatWhatsappPhoneNumber(target)
	}

	if err != nil && target != checkMyselfTarget {
		return nil, err
	}

	var targetUser *models.User

	if target == checkMyselfTarget {
		targetUser = exCtx.Sender
		err = nil
	} else if exCtx.IsGroup {
		targetUser, err = c.UserRepository.FindByLID(ctx, targetSearchValue)
	} else {
		targetUser, err = c.UserRepository.FindByPhoneNumber(ctx, targetSearchValue)
	}

	if err != nil {
		return nil, err
	}

	if targetUser == nil {
		return nil, ErrInvalidTarget
	}

	err = c.UserRepository.DB.WithContext(ctx).Model(targetUser).Association("ReceivedReputation").Find(&targetUser.ReceivedReputation)

	if err != nil {
		return nil, err
	}

	cPositiveReputation := 0
	cNegativeReputation := 0

	for _, reputation := range targetUser.ReceivedReputation {
		if reputation.IsPositive {
			cPositiveReputation = cPositiveReputation + 1
		} else {
			cNegativeReputation = cNegativeReputation + 1
		}
	}

	verification := "\n----\n❌ No Verificad@"

	if targetUser.VerifiedAt != nil {
		verification = "\n----\n✅ Verificad@"
	}

	return &CommandResponse{
		Private: &Reply{
			Type: ReplyActionTypeMessage,
			Text: fmt.Sprintf("🔼 %d | 🔽 %d%s", cPositiveReputation, cNegativeReputation, verification),
		},
	}, nil
}

func (c *ReputationCommand) Usage() error {
	return nil
}

func (c *ReputationCommand) Base() *BaseCommand {
	return &c.BaseCommand
}
