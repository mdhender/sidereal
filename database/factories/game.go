package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Invitation = factory.New(func(fake *factory.Faker) models.Invitation {
	_, hash, _ := models.GenerateInvitationToken()

	return models.Invitation{
		Email:     fake.Unique().Email(),
		Role:      models.RolePlayer,
		TokenHash: hash,
		ExpiresAt: fake.Now().Add(7 * 24 * time.Hour),
	}
})

var Game = factory.New(func(fake *factory.Faker) models.Game {
	desc := fake.Sentence()

	return models.Game{
		Name:        fake.Words(3),
		Description: &desc,
		Status:      models.GameActive,
	}
})
