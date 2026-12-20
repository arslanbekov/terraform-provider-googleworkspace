// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"strings"
	"testing"
)

func TestPrettyPrintJsonLines_scrubsSecrets(t *testing.T) {
	const secret = "s3cr3t-value"
	dump := strings.Join([]string{
		"POST /admin/directory/v1/users HTTP/1.1",
		"Content-Type: application/json",
		"",
		`{"primaryEmail":"a@example.com","password":"` + secret + `","smtpMsa":{"host":"smtp.example.com","Password":"` + secret + `"},"tokens":[{"access_token":"` + secret + `"}]}`,
	}, "\n")

	out, err := prettyPrintJsonLines([]byte(dump))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(out, secret) {
		t.Fatalf("secret leaked into the log output:\n%s", out)
	}
	for _, want := range []string{`"primaryEmail": "a@example.com"`, `"host": "smtp.example.com"`, "POST /admin/directory/v1/users"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q to be kept in the log output:\n%s", want, out)
		}
	}
}
