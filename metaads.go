// Package metaads is a Meta (Facebook / Instagram) Marketing API client for Laravel for Go: ad
// accounts, campaigns (list, insights, create, status), ad sets, ads, custom and lookalike
// audiences.
package metaads

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// ErrMissingAdAccount is returned when no ad account id is passed or configured.
var ErrMissingAdAccount = errors.New("metaads: ad account id required (pass it or set META_AD_ACCOUNT_ID)")

// APIError is a Graph API error (error.message).
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("metaads: Meta API error (%d): %s", e.Status, e.Message)
}

// Result is a Graph API answer, such as {"data": [...], "paging": {...}} or {"id": "..."}.
type Result = map[string]any

// Config holds the package settings.
type Config struct {
	AccessToken string // META_ACCESS_TOKEN
	// AdAccountID is META_AD_ACCOUNT_ID, the default ad account (with or without act_).
	AdAccountID string
	// APIVersion is META_ADS_API_VERSION, default v18.0.
	APIVersion string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{APIVersion: "v18.0"} }

// Ads is the Meta Marketing API client.
type Ads struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Ads {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Ads{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Ads { return &Ads{config: cfg} }

// Register reads META_*.
func (a *Ads) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.AccessToken = env.String("META_ACCESS_TOKEN", "")
	cfg.AdAccountID = env.String("META_AD_ACCOUNT_ID", "")
	cfg.APIVersion = env.String("META_ADS_API_VERSION", cfg.APIVersion)
	for _, c := range a.configure {
		c(&cfg)
	}
	a.config = cfg
	app.Services(a)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Ads { return laravel.ServicesOf[*Ads](ctx) }

func (a *Ads) http() *httpclient.Client {
	return httpclient.BaseURL("https://graph.facebook.com/" + a.config.APIVersion).Token(a.config.AccessToken).AcceptJSON()
}

func (a *Ads) account(adAccountID string) (string, error) {
	if adAccountID == "" {
		adAccountID = a.config.AdAccountID
	}
	if adAccountID == "" {
		return "", ErrMissingAdAccount
	}
	return "/act_" + strings.TrimPrefix(adAccountID, "act_"), nil
}

func decode(res *httpclient.Response, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	var body struct {
		Error struct{ Message string } `json:"error"`
	}
	if res.Failed() {
		message := string(res.Body)
		if json.Unmarshal(res.Body, &body) == nil && body.Error.Message != "" {
			message = body.Error.Message
		}
		return nil, &APIError{Status: res.Status, Message: message}
	}
	var result Result
	return result, json.Unmarshal(res.Body, &result)
}

// Get reads a Graph API path with these fields.
func (a *Ads) Get(ctx context.Context, path string, query url.Values) (Result, error) {
	return decode(a.http().Query(query).Get(ctx, path))
}

// Post writes to a Graph API path.
func (a *Ads) Post(ctx context.Context, path string, data any) (Result, error) {
	return decode(a.http().JSON(data).Post(ctx, path))
}

func fields(list string) url.Values { return url.Values{"fields": {list}} }

// Accounts lists the token's ad accounts.
func (a *Ads) Accounts(ctx context.Context) (Result, error) {
	return a.Get(ctx, "/me/adaccounts", fields("id,name,account_status"))
}

// Campaigns lists an ad account's campaigns ("" = the configured one).
func (a *Ads) Campaigns(ctx context.Context, adAccountID string) (Result, error) {
	account, err := a.account(adAccountID)
	if err != nil {
		return nil, err
	}
	return a.Get(ctx, account+"/campaigns", fields("id,name,status,objective,daily_budget"))
}

// CampaignInsights returns impressions, clicks, spend and actions; datePreset such as last_7d,
// this_month ("" = last_30d).
func (a *Ads) CampaignInsights(ctx context.Context, campaignID, datePreset string) (Result, error) {
	if datePreset == "" {
		datePreset = "last_30d"
	}
	return a.Get(ctx, "/"+campaignID+"/insights", url.Values{
		"fields":      {"impressions,clicks,spend,actions,cost_per_action_type"},
		"date_preset": {datePreset},
	})
}

// CreateCampaign creates a campaign (status "" = PAUSED).
func (a *Ads) CreateCampaign(ctx context.Context, name, objective, status, adAccountID string) (Result, error) {
	account, err := a.account(adAccountID)
	if err != nil {
		return nil, err
	}
	if status == "" {
		status = "PAUSED"
	}
	return a.Post(ctx, account+"/campaigns", map[string]any{"name": name, "objective": objective, "status": status,
		"special_ad_categories": []string{}})
}

// UpdateCampaignStatus sets a campaign's status (ACTIVE, PAUSED...).
func (a *Ads) UpdateCampaignStatus(ctx context.Context, campaignID, status string) (Result, error) {
	return a.Post(ctx, "/"+campaignID, map[string]string{"status": status})
}

// AdSets lists an ad account's ad sets.
func (a *Ads) AdSets(ctx context.Context, adAccountID string) (Result, error) {
	account, err := a.account(adAccountID)
	if err != nil {
		return nil, err
	}
	return a.Get(ctx, account+"/adsets", fields("id,name,status,targeting,daily_budget,bid_amount"))
}

// AdsOf lists an ad set's ads.
func (a *Ads) AdsOf(ctx context.Context, adSetID string) (Result, error) {
	return a.Get(ctx, "/"+adSetID+"/ads", fields("id,name,status,creative"))
}

// Audiences lists an ad account's custom audiences.
func (a *Ads) Audiences(ctx context.Context, adAccountID string) (Result, error) {
	account, err := a.account(adAccountID)
	if err != nil {
		return nil, err
	}
	return a.Get(ctx, account+"/customaudiences", fields("id,name,approximate_count"))
}

// CreateLookalikeAudience creates a lookalike of a source audience in one country (ISO code);
// name "" = Lookalike Audience.
func (a *Ads) CreateLookalikeAudience(ctx context.Context, sourceID, country, name, adAccountID string) (Result, error) {
	account, err := a.account(adAccountID)
	if err != nil {
		return nil, err
	}
	if name == "" {
		name = "Lookalike Audience"
	}
	spec, _ := json.Marshal(struct {
		Type    string `json:"type"`
		Country string `json:"country"`
	}{"similarity", country})
	return a.Post(ctx, account+"/customaudiences", map[string]any{"name": name, "subtype": "LOOKALIKE",
		"origin_audience_id": sourceID, "lookalike_spec": string(spec)})
}
