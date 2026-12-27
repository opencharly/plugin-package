package pkg

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesAPackageAndItsVersion(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{"#PackageCheck": {
		`{"name":"redis"}`:               true,
		`{"name":"g++","present":false}`: true,
		`{"name":"redis","version":{"matches":"^7"},"package_map":{"fedora":"valkey"}}`:               true,
		`{"name":"helm:oci://charts.example/app","revision":{"equals":"3"},"hash":{"contains":"ab"}}`: true,
		`{"name":"redis","version":"7"}`:            false,
		`{"name":"redis","package_map":["valkey"]}`: false,
		`{"name":"two names"}`:                      false,
		`{"name":""}`:                               false,
		`{"version":{"matches":"^7"}}`:              false,
		`"redis"`:                                   false,
		`{"name":"redis","phase":"ready"}`:          false,
		`{"package":{"name":"redis"}}`:              false,
	}})
}
