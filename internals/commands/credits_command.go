package commands

import (
	"log"

	"github.com/cedaesca/aegis-golang/internals/models"
)

type CreditsCommand struct {
	Logger               *log.Logger
	trigger              string
	description          string
	groupCooldown        int
	personalCooldown     int
	enforceGroupCooldown bool
	isAdminOnly          bool
	visibility           CommandVisibility
}

func NewCreditsCommand(l *log.Logger) *CreditsCommand {
	return &CreditsCommand{
		Logger:               l,
		trigger:              "creditos",
		description:          "Muestra información sobre el desarrollador",
		groupCooldown:        CommandDefaultGroupCooldown,
		personalCooldown:     CommandDefaultPersonalCooldown,
		enforceGroupCooldown: true,
		isAdminOnly:          false,
		visibility:           CommandVisibilityAll,
	}
}

func (c *CreditsCommand) Execute(sender *models.User, args []string) (*CommandResponse, error) {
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

func (c *CreditsCommand) Trigger() string {
	return c.trigger
}

func (c *CreditsCommand) Description() string {
	return c.description
}

func (c *CreditsCommand) GroupCooldown() int {
	return c.groupCooldown
}

func (c *CreditsCommand) EnforceGroupCooldown() bool {
	return c.enforceGroupCooldown
}

func (c *CreditsCommand) IsAdminOnly() bool {
	return c.isAdminOnly
}

func (c *CreditsCommand) Visibility() CommandVisibility {
	return c.visibility
}

func (c *CreditsCommand) PersonalCooldown() int {
	return c.personalCooldown
}
