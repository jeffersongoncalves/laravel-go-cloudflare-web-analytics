package cloudflarewebanalytics_test

import (
	"html/template"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	cloudflarewebanalytics "github.com/jeffersongoncalves/laravel-go-cloudflare-web-analytics"
)

func equal(t *testing.T, got template.HTML, want string) {
	t.Helper()
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func withToken(token string) cloudflarewebanalytics.Settings {
	return cloudflarewebanalytics.Settings{Token: new(token)}
}

func TestRendersTheBeaconForAValidToken(t *testing.T) {
	token := "0123456789abcdef0123456789ABCDEF"
	equal(t, cloudflarewebanalytics.Script(withToken(token), "n"), `<script nonce="n" defer src="https://static.cloudflareinsights.com/beacon.min.js" data-cf-beacon='{"token":"`+token+`"}'></script>`)
}

func TestRendersNothingWithoutAValidToken(t *testing.T) {
	equal(t, cloudflarewebanalytics.Script(cloudflarewebanalytics.Settings{}, ""), "")
	equal(t, cloudflarewebanalytics.Script(withToken("abc"), ""), "")
	equal(t, cloudflarewebanalytics.Script(withToken("0123456789abcdef0123456789abcdeg"), ""), "")
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := cloudflarewebanalytics.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, "")

	configured := withToken("0123456789abcdef0123456789abcdef")
	if err := settings.Save(ctx, configured); err != nil {
		t.Fatal(err)
	}
	html, err = cloudflarewebanalytics.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, string(cloudflarewebanalytics.Script(configured, "n")))
	if html == "" {
		t.Fatal("nothing rendered")
	}
}
