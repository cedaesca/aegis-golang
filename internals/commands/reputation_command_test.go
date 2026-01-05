package commands

import (
	"context"
	"fmt"
	"io"
	"log"
	"testing"

	"github.com/cedaesca/aegis-golang/internals/models"
	"github.com/cedaesca/aegis-golang/internals/repositories"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupReputationCommand(t *testing.T) (*ReputationCommand, *gorm.DB) {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Reputation{}); err != nil {
		t.Fatalf("failed to migrate models: %v", err)
	}

	userRepo := repositories.NewUserRepository(db)
	repRepo := repositories.NewReputationRepository(db)
	logger := log.New(io.Discard, "", 0)

	return NewReputationCommand(logger, userRepo, repRepo), db
}

func TestReputationCommandExecuteInvalidArgs(t *testing.T) {
	cmd, _ := setupReputationCommand(t)
	ctx := context.Background()
	exCtx := &CommandExecutionContext{IsGroup: true, Sender: &models.User{}}

	if _, err := cmd.Execute(ctx, []string{"dar"}, exCtx); err != ErrInvalidArgs {
		t.Fatalf("expected ErrInvalidArgs for missing target, got %v", err)
	}

	args := []string{"dar", "123@lid", "extra", "too-many"}
	if _, err := cmd.Execute(ctx, args, exCtx); err != ErrInvalidArgs {
		t.Fatalf("expected ErrInvalidArgs for surplus args, got %v", err)
	}
}

func TestReputationCommandExecuteGiveReputation(t *testing.T) {
	cmd, db := setupReputationCommand(t)
	ctx := context.Background()

	sender := &models.User{JID: "sender@jid", LID: "111@lid", PhoneNumber: "111"}
	target := &models.User{JID: "target@jid", LID: "222@lid", PhoneNumber: "222"}

	if err := db.Create(sender).Error; err != nil {
		t.Fatalf("failed to create sender: %v", err)
	}

	if err := db.Create(target).Error; err != nil {
		t.Fatalf("failed to create target: %v", err)
	}

	exCtx := &CommandExecutionContext{IsGroup: true, Sender: sender}
	resp, err := cmd.Execute(ctx, []string{"dar", target.LID, negativeRepArg}, exCtx)

	if err != nil {
		t.Fatalf("unexpected error executing give action: %v", err)
	}

	if resp == nil || resp.Private == nil || resp.Private.Text != string(CommandResponseSuccess) {
		t.Fatalf("expected success reaction, got %+v", resp)
	}

	var stored models.Reputation
	if err := db.Where("receiver_id = ? AND giver_id = ?", target.ID, sender.ID).First(&stored).Error; err != nil {
		t.Fatalf("failed to fetch stored reputation: %v", err)
	}

	if stored.IsPositive {
		t.Fatalf("expected negative reputation to be stored")
	}
}

func TestReputationCommandExecuteShowMultiWordTarget(t *testing.T) {
	cmd, db := setupReputationCommand(t)
	ctx := context.Background()

	sender := &models.User{JID: "sender@jid", LID: "111@lid", PhoneNumber: "111"}
	target := &models.User{JID: "target@jid", LID: "5491112345678@s.whatsapp.net", PhoneNumber: "5491112345678@s.whatsapp.net"}
	giver := &models.User{JID: "giver@jid", LID: "333@lid", PhoneNumber: "333"}

	if err := db.Create(sender).Error; err != nil {
		t.Fatalf("failed to create sender: %v", err)
	}

	if err := db.Create(target).Error; err != nil {
		t.Fatalf("failed to create target: %v", err)
	}

	if err := db.Create(giver).Error; err != nil {
		t.Fatalf("failed to create giver: %v", err)
	}

	if err := db.Create(&models.Reputation{ReceiverId: &target.ID, GiverId: &giver.ID, IsPositive: true}).Error; err != nil {
		t.Fatalf("failed to insert positive reputation: %v", err)
	}

	if err := db.Create(&models.Reputation{ReceiverId: &target.ID, GiverId: &sender.ID, IsPositive: false}).Error; err != nil {
		t.Fatalf("failed to insert negative reputation: %v", err)
	}

	args := []string{"mostrar", "   +54", "9-11", "1234-5678   "}
	exCtx := &CommandExecutionContext{IsGroup: false, Sender: sender}

	resp, err := cmd.Execute(ctx, args, exCtx)
	if err != nil {
		t.Fatalf("unexpected error executing show action: %v", err)
	}

	if resp == nil || resp.Private == nil {
		t.Fatalf("expected private response, got %+v", resp)
	}

	expectedText := "🔼 1 | 🔽 1"
	if resp.Private.Text != expectedText {
		t.Fatalf("expected message %q, got %q", expectedText, resp.Private.Text)
	}
}
