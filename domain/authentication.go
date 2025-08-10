package domain

import (
	"context"

	"github.com/anurpriyanto/authentication-service/dto"
)

type AuthenticationService interface {
	Authentication(ctx context.Context, req dto.AuthenticationRequest) (dto.AuthenticationResponse, error)
	Validate(ctx context.Context, tokenString string) (dto.AccountData, error)
}
