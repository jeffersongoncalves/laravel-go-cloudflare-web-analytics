![Laravel Go Cloudflare Web Analytics](banners/laravel-go-cloudflare-web-analytics.png)

# Laravel Go Cloudflare Web Analytics

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-cloudflare-web-analytics?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-cloudflare-web-analytics/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-cloudflare-web-analytics/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-cloudflare-web-analytics/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-cloudflare-web-analytics?style=flat-square)](LICENSE.md)

[Cloudflare Web Analytics beacon](https://www.cloudflare.com/web-analytics/) for [Laravel for Go](https://go.laravel.com), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-cloudflare-web-analytics](https://github.com/jeffersongoncalves/laravel-cloudflare-web-analytics). The settings live in the same `settings` rows (group `cloudflare_web_analytics`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-cloudflare-web-analytics
```

Register the settings package (it creates the `settings` table):

```go
import (
	settings "github.com/jeffersongoncalves/laravel-go-settings"
	cloudflarewebanalytics "github.com/jeffersongoncalves/laravel-go-cloudflare-web-analytics"
)

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
err := settings.Save(r, cloudflarewebanalytics.Settings{
	Token: new("0123456789abcdef0123456789abcdef"),
})

// in your layout's <head>; "" without a valid token
beacon, err := cloudflarewebanalytics.Render(r)
```

`Render` returns a `template.HTML` and adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `cloudflarewebanalytics.Script(settings, nonce)` renders from given settings (`nonce` `""` for none).

## Settings

`Settings`, json names = row names:

| Setting | Default | Meaning |
|---|---|---|
| `token` | `nil` | Web Analytics token (32 hex characters). Anything else renders nothing. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

The PHP package renders nothing when the settings can't be read; `Render` returns the `error` instead.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
