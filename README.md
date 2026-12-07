![Laravel Go Meta Ads](banners/laravel-go-meta-ads.png)

# Laravel Go Meta Ads

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-meta-ads?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-meta-ads/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-meta-ads/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-meta-ads/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-meta-ads?style=flat-square)](LICENSE.md)

Meta (Facebook / Instagram) Marketing API client for [Laravel for Go](https://go.laravel.com): ad accounts, campaigns (list, insights, create, status), ad sets, ads, custom and lookalike audiences.

Go port of [jeffersongoncalves/laravel-meta-ads](https://github.com/jeffersongoncalves/laravel-meta-ads). Graph API failures are a `*metaads.APIError` with the API's `error.message`; a missing ad account is `metaads.ErrMissingAdAccount`.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-meta-ads
```

```go
import metaads "github.com/jeffersongoncalves/laravel-go-meta-ads"

laravel.Options{
	Packages: []laravel.Package{metaads.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `META_ACCESS_TOKEN` | | Graph API token |
| `META_AD_ACCOUNT_ID` | | Default ad account (with or without `act_`) |
| `META_ADS_API_VERSION` | `v18.0` | |

## Usage

Methods that take an ad account id use the configured one for `""`.

```go
meta := metaads.From(r)

accounts, err := meta.Accounts(r)
campaigns, err := meta.Campaigns(r, "")          // campaigns["data"]
insights, err := meta.CampaignInsights(r, "120200", "last_7d")
created, err := meta.CreateCampaign(r, "Black Friday", "OUTCOME_SALES", "", "") // PAUSED
meta.UpdateCampaignStatus(r, "120200", "ACTIVE")

adSets, err := meta.AdSets(r, "")
ads, err := meta.AdsOf(r, "120300")
audiences, err := meta.Audiences(r, "")
lookalike, err := meta.CreateLookalikeAudience(r, "aud1", "BR", "", "")

// Anything else
result, err := meta.Get(r, "/me", url.Values{"fields": {"id,name"}})
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
