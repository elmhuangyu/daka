package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func envFrom(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func writeYAML(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "daka.yaml")
	require.NoError(t, os.WriteFile(p, []byte(body), 0o600))
	return p
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		env     map[string]string
		check   func(t *testing.T, c *Config)
		wantErr string
	}{
		{
			name: "defaults without file",
			check: func(t *testing.T, c *Config) {
				require.Equal(t, "127.0.0.1:8080", c.Server.Listen)
				require.Equal(t, DriverSQLite, c.DB.Driver)
				require.Equal(t, "daka.db", c.DB.DSN.Reveal())
				require.True(t, c.Auth.SecureCookie)
				require.False(t, c.Auth.AllowInsecurePublic)
				require.Empty(t, c.Auth.Issuer)
			},
		},
		{
			name: "yaml values",
			yaml: `
server:
  listen: 0.0.0.0:9000
db:
  driver: postgres
  dsn: postgres://u@h/db
auth:
  issuer: https://idp.example.com
  allow_insecure_public: true
  shared_secret: pw
  secure_cookie: false
`,
			check: func(t *testing.T, c *Config) {
				require.Equal(t, "0.0.0.0:9000", c.Server.Listen)
				require.Equal(t, DriverPostgres, c.DB.Driver)
				require.Equal(t, "postgres://u@h/db", c.DB.DSN.Reveal())
				require.Equal(t, "https://idp.example.com", c.Auth.Issuer)
				require.True(t, c.Auth.AllowInsecurePublic)
				require.Equal(t, "pw", c.Auth.SharedSecret.Reveal())
				require.False(t, c.Auth.SecureCookie)
			},
		},
		{
			name: "env overrides yaml",
			yaml: "server:\n  listen: 0.0.0.0:9000\nauth:\n  secure_cookie: true\n",
			env: map[string]string{
				"DAKA_LISTEN":                     "127.0.0.1:1234",
				"DAKA_DB_DRIVER":                  "postgres",
				"DAKA_DB_DSN":                     "host=x",
				"DAKA_AUTH_ISSUER":                "https://i",
				"DAKA_AUTH_ALLOW_INSECURE_PUBLIC": "true",
				"DAKA_AUTH_SHARED_SECRET":         "s3",
				"DAKA_AUTH_SECURE_COOKIE":         "false",
				"DAKA_ALLOWED_HOSTS":              "a.example, b.example",
				"DAKA_AUTH_CLIENT_ID":             "cid",
				"DAKA_AUTH_CLIENT_SECRET":         "csec",
				"DAKA_AUTH_REDIRECT_URL":          "https://x/api/auth/oidc/callback",
				"DAKA_AUTH_SCOPES":                "openid,email groups",
			},
			check: func(t *testing.T, c *Config) {
				require.Equal(t, "127.0.0.1:1234", c.Server.Listen)
				require.Equal(t, DriverPostgres, c.DB.Driver)
				require.Equal(t, "host=x", c.DB.DSN.Reveal())
				require.Equal(t, "https://i", c.Auth.Issuer)
				require.True(t, c.Auth.AllowInsecurePublic)
				require.Equal(t, "s3", c.Auth.SharedSecret.Reveal())
				require.False(t, c.Auth.SecureCookie)
				require.Equal(t, []string{"a.example", "b.example"}, c.Server.AllowedHosts)
				require.Equal(t, "cid", c.Auth.ClientID)
				require.Equal(t, "csec", c.Auth.ClientSecret.Reveal())
				require.Equal(t, "https://x/api/auth/oidc/callback", c.Auth.RedirectURL)
				require.Equal(t, []string{"openid", "email", "groups"}, c.Auth.Scopes)
			},
		},
		{
			name: "secrets only from env",
			env:  map[string]string{"DAKA_SECRET_KEY": "k"},
			check: func(t *testing.T, c *Config) {
				require.Equal(t, "k", c.Secrets.SecretKey.Reveal())
			},
		},
		{name: "secret key in yaml rejected", yaml: "secret_key: oops\n", wantErr: "secret_key"},
		{name: "telegram token in yaml rejected", yaml: "telegram_bot_token: x\n", wantErr: "telegram_bot_token"},
		{name: "unknown yaml key rejected", yaml: "bogus: 1\n", wantErr: "bogus"},
		{name: "bad driver", yaml: "db:\n  driver: mysql\n", wantErr: "db.driver"},
		{name: "bad bool env", env: map[string]string{"DAKA_AUTH_SECURE_COOKIE": "maybe"}, wantErr: "DAKA_AUTH_SECURE_COOKIE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := ""
			if tt.yaml != "" {
				path = writeYAML(t, tt.yaml)
			}
			c, err := Load(path, envFrom(tt.env))
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			tt.check(t, c)
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "nope.yaml"), envFrom(nil))
	require.Error(t, err)
}

func TestSecretsNeverRendered(t *testing.T) {
	c, err := Load("", envFrom(map[string]string{
		"DAKA_SECRET_KEY":         "KEY-VALUE",
		"DAKA_AUTH_SHARED_SECRET": "PW-VALUE",
		"DAKA_AUTH_CLIENT_SECRET": "CS-VALUE",
		"DAKA_DB_DSN":             "postgres://user:DSNPASS@h/db",
	}))
	require.NoError(t, err)
	js, err := json.Marshal(c)
	require.NoError(t, err)
	outs := []string{
		c.String(), fmt.Sprintf("%v", c), fmt.Sprintf("%+v", c), fmt.Sprintf("%#v", c),
		fmt.Sprintf("%v", *c), fmt.Sprintf("%+v", c.Secrets), string(js),
		fmt.Sprint(c.Secrets.SecretKey), fmt.Sprint(c.Auth.SharedSecret), fmt.Sprint(c.Auth.ClientSecret),
	}
	for _, o := range outs {
		for _, s := range []string{"KEY-VALUE", "PW-VALUE", "CS-VALUE", "DSNPASS"} {
			require.False(t, strings.Contains(o, s), "leaked %s in %q", s, o)
		}
	}
}

func TestExampleConfigLoads(t *testing.T) {
	c, err := Load("../../../example/config.example.yaml", envFrom(nil))
	require.NoError(t, err)
	d := Default()
	require.Equal(t, d.Server.Listen, c.Server.Listen)
	require.Equal(t, d.DB.Driver, c.DB.Driver)
	require.True(t, c.Auth.SecureCookie)
}

func TestLoadSecretFiles(t *testing.T) {
	dir := t.TempDir()
	writeSecret := func(name, content string) string {
		p := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
		return p
	}

	dsnFile := writeSecret("dsn", "  postgres://u:p@h/db\n")
	clientSecretFile := writeSecret("client_secret", "\tclient-secret-val\r\n")
	sharedSecretFile := writeSecret("shared_secret", "shared-secret-value\n")
	keyFile := writeSecret("secret_key", "  master-key-value  \n")
	keyOldFile := writeSecret("secret_key_old", "old-key-1,old-key-2\n")
	emptyFile := writeSecret("empty", "")
	whitespaceFile := writeSecret("whitespace", "  \t\r\n  ")
	missingFile := filepath.Join(dir, "does-not-exist")

	tests := []struct {
		name    string
		env     map[string]string
		check   func(t *testing.T, c *Config)
		wantErr string
	}{
		{
			name: "loads and trims all *_FILE secrets",
			env: map[string]string{
				"DAKA_DB_DSN_FILE":             dsnFile,
				"DAKA_AUTH_CLIENT_SECRET_FILE": clientSecretFile,
				"DAKA_AUTH_SHARED_SECRET_FILE": sharedSecretFile,
				"DAKA_SECRET_KEY_FILE":         keyFile,
				"DAKA_SECRET_KEY_OLD_FILE":     keyOldFile,
			},
			check: func(t *testing.T, c *Config) {
				require.Equal(t, "postgres://u:p@h/db", c.DB.DSN.Reveal())
				require.Equal(t, "client-secret-val", c.Auth.ClientSecret.Reveal())
				require.Equal(t, "shared-secret-value", c.Auth.SharedSecret.Reveal())
				require.Equal(t, "master-key-value", c.Secrets.SecretKey.Reveal())
				require.Equal(t, "old-key-1,old-key-2", c.Secrets.SecretKeyOld.Reveal())
			},
		},
		{
			name: "direct env takes precedence over *_FILE even if file is missing",
			env: map[string]string{
				"DAKA_SECRET_KEY":              "direct-key",
				"DAKA_SECRET_KEY_FILE":         missingFile,
				"DAKA_AUTH_CLIENT_SECRET":      "direct-client-secret",
				"DAKA_AUTH_CLIENT_SECRET_FILE": emptyFile,
			},
			check: func(t *testing.T, c *Config) {
				require.Equal(t, "direct-key", c.Secrets.SecretKey.Reveal())
				require.Equal(t, "direct-client-secret", c.Auth.ClientSecret.Reveal())
			},
		},
		{
			name: "empty direct env falls back to *_FILE",
			env: map[string]string{
				"DAKA_SECRET_KEY":      "",
				"DAKA_SECRET_KEY_FILE": keyFile,
			},
			check: func(t *testing.T, c *Config) {
				require.Equal(t, "master-key-value", c.Secrets.SecretKey.Reveal())
			},
		},
		{
			name:    "missing file returns error",
			env:     map[string]string{"DAKA_SECRET_KEY_FILE": missingFile},
			wantErr: "DAKA_SECRET_KEY_FILE",
		},
		{
			name:    "empty file returns error",
			env:     map[string]string{"DAKA_AUTH_CLIENT_SECRET_FILE": emptyFile},
			wantErr: "DAKA_AUTH_CLIENT_SECRET_FILE",
		},
		{
			name:    "whitespace-only file returns error",
			env:     map[string]string{"DAKA_AUTH_SHARED_SECRET_FILE": whitespaceFile},
			wantErr: "DAKA_AUTH_SHARED_SECRET_FILE",
		},
		{
			name:    "missing DAKA_DB_DSN_FILE returns error",
			env:     map[string]string{"DAKA_DB_DSN_FILE": missingFile},
			wantErr: "DAKA_DB_DSN_FILE",
		},
		{
			name:    "empty DAKA_SECRET_KEY_OLD_FILE returns error",
			env:     map[string]string{"DAKA_SECRET_KEY_OLD_FILE": emptyFile},
			wantErr: "DAKA_SECRET_KEY_OLD_FILE",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Load("", envFrom(tt.env))
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			tt.check(t, c)
		})
	}
}
