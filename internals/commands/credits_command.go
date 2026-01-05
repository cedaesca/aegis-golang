package commands

import (
	"context"
	"log"
)

type CreditsCommand struct {
	BaseCommand
}

func NewCreditsCommand(l *log.Logger) *CreditsCommand {
	return &CreditsCommand{
		BaseCommand: BaseCommand{
			Logger:               l,
			trigger:              "creditos",
			description:          "Muestra información sobre el desarrollador",
			groupCooldown:        CommandDefaultGroupCooldown,
			personalCooldown:     CommandDefaultPersonalCooldown,
			enforceGroupCooldown: true,
			isAdminOnly:          false,
			visibility:           CommandVisibilityAll,
		},
	}
}

func (c *CreditsCommand) Execute(ctx context.Context, args []string, exCtx *CommandExecutionContext) (*CommandResponse, error) {
	return &CommandResponse{
		Private: &Reply{
			Text: "*Aegis*\n\nDesarollado por: César Escudero\n\nGitHub: https://github.com/cedaesca",
			Type: ReplyActionTypeMessage,
		},
	}, nil
}

func (c *CreditsCommand) Usage() error {
	return nil
}

func (c *CreditsCommand) Base() *BaseCommand {
	return &c.BaseCommand
}
