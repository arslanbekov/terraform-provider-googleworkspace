// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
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

func TestLoggingTransport_scrubsMultilineAndChunkedBodies(t *testing.T) {
	const secret = "s3cr3t-value"
	t.Setenv("TF_LOG", "DEBUG")

	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(got), secret) {
			t.Errorf("the request body reached the server changed: %q", got)
		}
		// Flushing before the end forces a chunked, pretty-printed response, as Google sends.
		if _, err := fmt.Fprint(w, "{\n  \"primaryEmail\": \"a@example.com\",\n"); err != nil {
			t.Errorf("writing the response failed: %v", err)
		}
		w.(http.Flusher).Flush()
		fmt.Fprintf(w, "  \"password\": %q\n}\n", secret)
	}))
	t.Cleanup(srv.Close)

	client := &http.Client{Transport: NewTransportWithScrubbedLogs("test", http.DefaultTransport)}
	resp, err := client.Post(srv.URL, "application/json", strings.NewReader(`{"password":"`+secret+`"}`))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading the response failed: %v", err)
	}
	if !strings.Contains(string(body), secret) {
		t.Errorf("the response body was changed for the caller: %q", body)
	}

	out := logs.String()
	if strings.Contains(out, secret) {
		t.Fatalf("secret leaked into the log output:\n%s", out)
	}
	if !strings.Contains(out, `"primaryEmail": "a@example.com"`) {
		t.Errorf("expected the response body in the log output:\n%s", out)
	}
}
