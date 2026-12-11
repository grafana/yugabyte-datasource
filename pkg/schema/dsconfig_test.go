package schema_test

import (
	_ "embed"
	"testing"

	"github.com/grafana/dsconfig/schema"
	sdkSchema "github.com/grafana/grafana-plugin-sdk-go/experimental/pluginschema"
	"k8s.io/kube-openapi/pkg/spec3"
)

//go:embed dsconfig.json
var configSchemaJSON []byte

// yugabyteJSONData mirrors the complete jsonData contract read by the Yugabyte
// backend: Database is unmarshaled in pkg/settings.go (package main, which
// cannot be imported by schema_test), and EnableSecureSocksProxy is consumed by
// backend.DataSourceInstanceSettings.ProxyClient in pkg/driver.go.
type yugabyteJSONData struct {
	Database               string `json:"database"`
	EnableSecureSocksProxy bool   `json:"enableSecureSocksProxy,omitempty"`
}

//go:generate go test -run TestPlugin -args -generateArtifacts
func TestPlugin(t *testing.T) {
	schema.RunPluginTests(t, schema.PluginUnderTest{
		ID:                "grafana-yugabyte-datasource",
		ConfigSchemaJSON:  configSchemaJSON,
		SettingsJSONModel: yugabyteJSONData{},
		SecureKeys:        []string{"password"},
		SettingsExamples: &sdkSchema.SettingsExamples{
			Examples: map[string]*spec3.Example{
				"default": {
					ExampleProps: spec3.ExampleProps{
						Summary:     "Standard YugabyteDB connection",
						Description: "Connect to a YugabyteDB YSQL instance using host:port, database name, username, and password.",
						Value: map[string]any{
							"apiVersion": "datasource.grafana.app/v0alpha1",
							"kind":       "DataSource",
							"metadata": map[string]any{
								"name": "yugabyte-main",
							},
							"spec": map[string]any{
								"url":  "yugabyte.example.com:5433",
								"user": "yugabyte",
								"jsonData": map[string]any{
									"database": "yb_demo",
								},
							},
							"secure": map[string]any{
								"password": map[string]any{
									"create": "secret-password",
								},
							},
						},
					},
				},
				"pdc": {
					ExampleProps: spec3.ExampleProps{
						Summary:     "YugabyteDB with Private Data Source Connect (PDC)",
						Description: "Connect to a private YugabyteDB instance routed through Grafana's Secure Socks Proxy.",
						Value: map[string]any{
							"apiVersion": "datasource.grafana.app/v0alpha1",
							"kind":       "DataSource",
							"metadata": map[string]any{
								"name": "yugabyte-private",
							},
							"spec": map[string]any{
								"url":  "yugabyte.internal:5433",
								"user": "yugabyte",
								"jsonData": map[string]any{
									"database":               "yb_demo",
									"enableSecureSocksProxy": true,
								},
							},
							"secure": map[string]any{
								"password": map[string]any{
									"create": "secret-password",
								},
							},
						},
					},
				},
			},
		},
	})
}
