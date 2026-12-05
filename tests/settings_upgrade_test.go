//go:build integration

package tests

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	administration "github.com/gomnium/plugin-administration/backend"
	"github.com/google/uuid"
)

func TestPostgresAdministrationSettingsUpgrade(t *testing.T) {
	db, ctx := postgresFixture(t), t.Context()
	for _, factory := range administration.Histories() {
		runner, err := factory(db)
		check(t, err)
		_, err = runner.Up(ctx)
		check(t, err)
	}
	key := make([]byte, 32)
	_, err := rand.Read(key)
	check(t, err)
	secrets, err := administration.NewSecrets(base64.StdEncoding.EncodeToString(key))
	check(t, err)
	check(t, administration.ImportUptime(ctx, db, "", secrets))

	id := uuid.NewString()
	const probePassword, providerPassword, apiKey = "fixture-probe-secret", "fixture-provider-secret", "fixture-api-key"
	definition, err := json.Marshal(map[string]any{
		"ID": id, "Name": "Archive", "Kind": "sftp", "Target": "files.example.test:22",
		"HostKey": "SHA256:fixture", "User": "reader", "Password": probePassword, "Heartbeat": 60, "Timeout": 10,
	})
	check(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO gomnium_uptime_checks(id,revision,definition,last_probe)
		VALUES ($1,$2,$3,'{"status":"up"}')`, id, uuid.NewString(), string(definition))
	check(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO gomnium_translation_provider(id,provider,endpoint,username,password,api_key)
		VALUES(1,'libretranslate','https://translate.example.test','reader',$1,$2)`, providerPassword, apiKey)
	check(t, err)

	var previous [5]string
	for pass := range 2 {
		check(t, administration.EncryptLegacySettings(ctx, db, secrets))
		var stored [5]string
		check(t, db.QueryRowContext(ctx, `SELECT c.definition::text,c.revision::text,c.last_probe->>'status',p.password,p.api_key
			FROM gomnium_uptime_checks c CROSS JOIN gomnium_translation_provider p
			WHERE c.id=$1 AND p.id=1`, id).Scan(&stored[0], &stored[1], &stored[2], &stored[3], &stored[4]))
		for _, v := range []string{stored[0], stored[3], stored[4]} {
			if !strings.Contains(v, "gomnium:v1:") || strings.Contains(v, probePassword) || strings.Contains(v, providerPassword) || strings.Contains(v, apiKey) {
				t.Fatal("settings were lost or left in plaintext")
			}
		}
		if stored[2] != "up" || (pass > 0 && previous != stored) {
			t.Fatal("upgrade lost history or changed an already encrypted row")
		}
		previous = stored
	}
}
