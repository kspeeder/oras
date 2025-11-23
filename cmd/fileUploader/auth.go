package main

import (
	"context"

	"oras.land/oras-go/v2/registry/remote/auth"
)

func authClient(username, password string) *auth.Client {
	client := *auth.DefaultClient
	client.Credential = func(ctx context.Context, reg string) (auth.Credential, error) {
		if username != "" || password != "" {
			return auth.Credential{
				Username: username,
				Password: password,
			}, nil
		}
		return auth.DefaultClient.Credential(ctx, reg)
	}
	return &client
}
