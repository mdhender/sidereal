package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Role string

const (
	RoleAdmin      Role = "admin"
	RoleGameMaster Role = "game_master"
	RolePlayer     Role = "player"
)

func (r Role) IsValid() bool {
	switch r {
	case RoleAdmin, RoleGameMaster, RolePlayer:
		return true
	default:
		return false
	}
}

type User struct {
	model.Model

	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Role            Role       `json:"role" db:",default"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) IsAdmin() bool {
	return u != nil && u.Role == RoleAdmin
}

func (u *User) CanCreateGames() bool {
	return u != nil && (u.Role == RoleAdmin || u.Role == RoleGameMaster)
}

func ManageApp() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}

func ManageUsers() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}

func UpdateUserRole(target *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsAdmin() {
			return auth.Deny("Only administrators can update user roles.")
		}
		if user.ID == target.ID {
			return auth.Deny("You cannot change your own role.")
		}

		return nil
	}
}

func ImpersonateUser(target *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsAdmin() {
			return auth.Deny("Only administrators can impersonate users.")
		}
		if user.ID == target.ID {
			return auth.Deny("You cannot impersonate yourself.")
		}
		if target.IsAdmin() {
			return auth.Deny("Administrators cannot impersonate other administrators.")
		}

		return nil
	}
}
