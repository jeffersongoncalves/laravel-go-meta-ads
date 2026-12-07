package metaads_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	metaads "github.com/jeffersongoncalves/laravel-go-meta-ads"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{metaads.New()}}, laraveltest.Env(map[string]string{
		"META_ACCESS_TOKEN":  "tok",
		"META_AD_ACCOUNT_ID": "123",
	}))
	return client, httpclienttest.New(client)
}

func TestCallsTheGraphAPI(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"data": []any{}}))
	ctx := client.Context()
	meta := metaads.From(ctx)
	if _, err := meta.Campaigns(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := meta.CreateLookalikeAudience(ctx, "aud1", "BR", "", "act_999"); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	if !strings.HasPrefix(sent[0].URL, "https://graph.facebook.com/v18.0/act_123/campaigns?fields=") ||
		sent[0].Header.Get("Authorization") != "Bearer tok" {
		t.Errorf("campaigns request = %s %v", sent[0].URL, sent[0].Header)
	}
	var body map[string]any
	if !strings.HasSuffix(sent[1].URL, "/act_999/customaudiences") || json.Unmarshal(sent[1].Body, &body) != nil ||
		body["subtype"] != "LOOKALIKE" || body["lookalike_spec"] != `{"type":"similarity","country":"BR"}` {
		t.Errorf("lookalike = %s %s", sent[1].URL, sent[1].Body)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"error": map[string]any{"message": "Invalid OAuth access token."}}).WithStatus(400))
	ctx := client.Context()
	var api *metaads.APIError
	if _, err := metaads.From(ctx).Accounts(ctx); !errors.As(err, &api) || api.Message != "Invalid OAuth access token." || api.Status != 400 {
		t.Errorf("Accounts = %v", err)
	}
	if _, err := metaads.WithConfig(metaads.DefaultConfig()).Campaigns(ctx, ""); !errors.Is(err, metaads.ErrMissingAdAccount) {
		t.Errorf("no account = %v", err)
	}
}
