package commands

import (
	"context"
	"log"

	"github.com/cedaesca/aegis-golang/internals/models"
	"github.com/cedaesca/aegis-golang/internals/repositories"
)

const (
	verificationActionApprove string = "aprobar"
	verificationActionRemove  string = "quitar"
)

type VerificationCommand struct {
	BaseCommand
	UserRepository *repositories.UserRepository
}

func NewVerificationCommand(l *log.Logger, uRep *repositories.UserRepository, rRep *repositories.ReputationRepository) *VerificationCommand {
	return &VerificationCommand{
		BaseCommand: BaseCommand{
			Logger:               l,
			trigger:              "verificacion",
			description:          "Marca a un participante como verificado",
			groupCooldown:        CommandDefaultGroupCooldown,
			personalCooldown:     CommandDefaultPersonalCooldown,
			enforceGroupCooldown: false,
			isAdminOnly:          true,
			visibility:           CommandVisibilityPrivate,
		},
		UserRepository: uRep,
	}
}

func (c *VerificationCommand) Execute(ctx context.Context, args []string, exCtx *CommandExecutionContext) (*CommandResponse, error) {
	if len(args) < 2 {
		return nil, ErrInvalidArgs
	}

	action := args[0]
	target := args[1]

	formattedTarget, err := FormatWhatsappPhoneNumber(target)

	if err != nil {
		return nil, err
	}

	switch action {
	case verificationActionApprove:
		return c.approveVerification(ctx, formattedTarget, exCtx)
	case verificationActionRemove:
		return c.removeVerification(ctx, formattedTarget)
	default:
		return nil, ErrInvalidArgs
	}
}

func (c *VerificationCommand) Usage() error {
	return nil
}

func (c *VerificationCommand) Base() *BaseCommand {
	return &c.BaseCommand
}

func (c *VerificationCommand) approveVerification(ctx context.Context, formattedTarget string, exCtx *CommandExecutionContext) (*CommandResponse, error) {
	targetUser, err := c.fetchTargetUser(ctx, formattedTarget)

	if err != nil {
		return nil, err
	}

	if err := c.UserRepository.ApproveVerification(ctx, targetUser, exCtx.Sender); err != nil {
		return nil, err
	}

	return &CommandResponse{
		Private: successReactionResponse(),
	}, nil
}

func (c *VerificationCommand) removeVerification(ctx context.Context, formattedTarget string) (*CommandResponse, error) {
	targetUser, err := c.fetchTargetUser(ctx, formattedTarget)

	if err != nil {
		return nil, err
	}

	if err := c.UserRepository.RemoveVerification(ctx, targetUser); err != nil {
		return nil, err
	}

	return &CommandResponse{
		Private: successReactionResponse(),
	}, nil
}

func (c *VerificationCommand) fetchTargetUser(ctx context.Context, formattedTarget string) (*models.User, error) {
	targetUser, err := c.UserRepository.FindByPhoneNumber(ctx, formattedTarget)

	if err != nil {
		return nil, err
	}

	if targetUser == nil {
		return nil, ErrInvalidTarget
	}

	return targetUser, nil
}
