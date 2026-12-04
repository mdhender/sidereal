package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type CreateUser struct {
	name     string
	email    string
	password string
	role     string
}

func (*CreateUser) Name() string        { return "user:create" }
func (*CreateUser) Description() string { return "Create a user account" }

func (cmd *CreateUser) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.name, "name", "", "User's full name")
	flags.StringVar(&cmd.email, "email", "", "User's email address")
	flags.StringVar(&cmd.password, "password", "", "User's password (minimum 8 characters)")
	flags.StringVar(&cmd.role, "role", "", "User role (admin, game_master, player)")
}

type createUserInput struct {
	Name     string      `json:"name"`
	Email    string      `json:"email"`
	Password string      `json:"password"`
	Role     models.Role `json:"role"`
}

func (f *createUserInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleGameMaster, models.RolePlayer)),
	)
}

func (cmd *CreateUser) Run(ctx context.Context, c *console.Console) error {
	name, err := promptText(ctx, c, cmd.name, "Name")
	if err != nil {
		return err
	}

	email, err := promptText(ctx, c, cmd.email, "Email")
	if err != nil {
		return err
	}
	email = strings.ToLower(email)

	roleValue := strings.TrimSpace(cmd.role)
	if roleValue == "" {
		roleValue, err = c.Choice(ctx, "Role", []string{
			string(models.RolePlayer),
			string(models.RoleGameMaster),
			string(models.RoleAdmin),
		}, console.Default(string(models.RolePlayer)))
		if err != nil {
			return err
		}
	}

	password := cmd.password
	if password == "" {
		password, err = c.Secret(ctx, "Password", console.Required())
		if err != nil {
			return err
		}
	}

	return createUserAccount(ctx, c, createUserInput{
		Name:     name,
		Email:    email,
		Password: password,
		Role:     normalizeRole(roleValue),
	})
}

func promptText(ctx context.Context, c *console.Console, value, question string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed != "" {
		return trimmed, nil
	}

	answer, err := c.Ask(ctx, question, console.Required())
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(answer), nil
}

func normalizeRole(raw string) models.Role {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	if normalized == "gamemaster" {
		return models.RoleGameMaster
	}

	return models.Role(normalized)
}

func roleLabel(role models.Role) string {
	switch role {
	case models.RoleAdmin:
		return "administrator"
	case models.RoleGameMaster:
		return "game master"
	default:
		return "player"
	}
}

func createUserAccount(ctx context.Context, c *console.Console, input createUserInput) error {
	failed, err := validation.Validate(ctx, &input)
	if err != nil {
		return fmt.Errorf("validate user input: %w", err)
	}
	if len(failed) > 0 {
		for _, fieldErr := range failed {
			for _, message := range fieldErr.Messages {
				c.Errorf("%s: %s", fieldErr.Field, message)
			}
		}

		return console.Exit(1)
	}

	hashed, err := hash.Make(ctx, input.Password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	now := date.Now(ctx)
	user := models.User{
		Name:            input.Name,
		Email:           input.Email,
		Role:            input.Role,
		EmailVerifiedAt: &now,
		Password:        hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		return fmt.Errorf("create %s: %w", roleLabel(input.Role), err)
	}

	c.Successf("Created %s %s (%s).", roleLabel(user.Role), user.Name, user.Email)

	return nil
}
