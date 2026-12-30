//go:build integration

package testdb

import "testing"

func TestIntegrationDatabaseURI(t *testing.T) {
	for _, tc := range []struct {
		uri  string
		want bool
	}{
		{"", false},
		{"postgres://localhost/account", false},
		{"postgres://localhost/account_test?dbname=account", false},
		{"postgres://localhost/account_test?sslmode=disable", true},
		{"postgresql://localhost/account_test", true},
	} {
		if validURI(tc.uri) != tc.want {
			t.Errorf("validURI(%q) should be %v", tc.uri, tc.want)
		}
	}
}
