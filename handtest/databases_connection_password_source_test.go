package handtest

import (
	"encoding/json"
	"testing"

	openapiclient "github.com/bare-metal-cloud/client-go"
	"github.com/stretchr/testify/require"
)

// BAR-11613: the connection read answers password_source and never a password.
func TestConnectionInfoDecodesPasswordSource(t *testing.T) {
	// Shape = the backend producer's json tags (services.DatabaseConnectionInfo).
	const payload = `{"database_name":"appdb","host":"db","port":3306,"username":"app_user",` +
		`"password":"","password_source":{"kind":"secret","name":"plain-db-app","key":"password","namespace":"apps"}}`
	var info openapiclient.ServicesDatabaseConnectionInfo
	require.NoError(t, json.Unmarshal([]byte(payload), &info))
	require.NotNil(t, info.Password)
	require.Equal(t, "", info.GetPassword())
	m, err := info.ToMap()
	require.NoError(t, err)
	raw, ok := m["password_source"]
	require.True(t, ok, "password_source must decode")
	b, err := json.Marshal(raw)
	require.NoError(t, err)
	var src map[string]interface{}
	require.NoError(t, json.Unmarshal(b, &src))
	require.Equal(t, "secret", src["kind"])
	require.Equal(t, "plain-db-app", src["name"])
	require.Equal(t, "password", src["key"])
	require.Equal(t, "apps", src["namespace"])
}
