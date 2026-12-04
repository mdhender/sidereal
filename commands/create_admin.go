package commands

import (
	"context"
	"flag"
	"strings"

	"go.laravel.com/console"

	"app/models"
)

type CreateAdmin struct {
	name     string
	email    string
	password string
}

func (*CreateAdmin) Name() string        { return "user:create-admin" }
func (*CreateAdmin) Description() string { return "Create an administrator user account" }

func (cmd *CreateAdmin) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.name, "name", "", "Administrator's full name")
	flags.StringVar(&cmd.email, "email", "", "Administrator's email address")
	flags.StringVar(&cmd.password, "password", "", "Administrator's password (minimum 8 characters)")
}

func (cmd *CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	name, err := promptText(ctx, c, cmd.name, "Name")
	if err != nil {
		return err
	}

	email, err := promptText(ctx, c, cmd.email, "Email")
	if err != nil {
		return err
	}
	email = strings.ToLower(email)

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
		Role:     models.RoleAdmin,
	})
}
