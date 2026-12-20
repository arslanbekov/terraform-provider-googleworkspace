// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/logging"
)

// scrubbedKeys are JSON keys whose values are replaced in debug logs, at any
// depth and compared case-insensitively. They cover OAuth tokens, the user
// password (sent in plain text unless hash_function is set) and
// smtp_msa.password on Gmail send-as aliases.
var scrubbedKeys = []string{
	"accessToken",
	"access_token",
	"refreshToken",
	"refresh_token",
	"idToken",
	"id_token",
	"password",
	"privateKey",
	"private_key",
	"clientSecret",
	"client_secret",
}

type loggingTransport struct {
	name      string
	transport http.RoundTripper
}

func (t *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if logging.IsDebugOrHigher() {
		t.logRequest(req)
	}

	resp, err := t.transport.RoundTrip(req)
	if err != nil {
		return resp, err
	}

	if logging.IsDebugOrHigher() {
		t.logResponse(resp)
	}

	return resp, nil
}

func NewTransportWithScrubbedLogs(name string, t http.RoundTripper) *loggingTransport {
	return &loggingTransport{name, t}
}

// logRequest logs the request headers and its scrubbed body. Logging problems
// are reported in the log and never fail the request.
func (t *loggingTransport) logRequest(req *http.Request) {
	head, err := httputil.DumpRequestOut(req, false)
	if err != nil {
		log.Printf("[ERROR] %s API Request error: %#v", t.name, err)
		return
	}
	body, err := readAndRestoreBody(&req.Body)
	if err != nil {
		log.Printf("[ERROR] %s API Request body could not be read for logging: %v", t.name, err)
		return
	}
	formatted, err := formatBodyForLog(body)
	if err != nil {
		log.Printf("[ERROR] %s API Request could not be formatted for logging: %v", t.name, err)
		return
	}
	log.Printf("[DEBUG] "+logReqMsg, t.name, string(head)+formatted)
}

// logResponse logs the response headers and its scrubbed body. The body is
// read separately from the headers so that a pretty-printed or chunked JSON
// body is parsed, and scrubbed, as a whole.
func (t *loggingTransport) logResponse(resp *http.Response) {
	head, err := httputil.DumpResponse(resp, false)
	if err != nil {
		log.Printf("[ERROR] %s API Response error: %#v", t.name, err)
		return
	}
	body, err := readAndRestoreBody(&resp.Body)
	if err != nil {
		log.Printf("[ERROR] %s API Response body could not be read for logging: %v", t.name, err)
		return
	}
	formatted, err := formatBodyForLog(body)
	if err != nil {
		log.Printf("[ERROR] %s API Response could not be formatted for logging: %v", t.name, err)
		return
	}
	log.Printf("[DEBUG] "+logRespMsg, t.name, string(head)+formatted)
}

// readAndRestoreBody reads a request or response body and replaces it with
// an in-memory copy, so the caller can still consume it.
func readAndRestoreBody(body *io.ReadCloser) ([]byte, error) {
	if *body == nil || *body == http.NoBody {
		return nil, nil
	}
	b, err := io.ReadAll(*body)
	closeErr := (*body).Close()
	*body = io.NopCloser(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	return b, closeErr
}

// formatBodyForLog scrubs secrets from a body and pretty-prints it. A body
// that is a single JSON value is handled as a whole; anything else, such as a
// multipart batch, falls back to scrubbing each line that is complete JSON.
func formatBodyForLog(body []byte) (string, error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return "", nil
	}
	if json.Valid(trimmed) {
		return scrubAndIndentJSON(trimmed)
	}
	return prettyPrintJsonLines(body)
}

// prettyPrintJsonLines iterates through a []byte line-by-line,
// transforming any lines that are complete json into scrubbed, pretty-printed json.
func prettyPrintJsonLines(b []byte) (string, error) {
	parts := strings.Split(string(b), "\n")
	for i, p := range parts {
		if line := []byte(p); json.Valid(line) {
			pretty, err := scrubAndIndentJSON(line)
			if err != nil {
				return "", err
			}
			parts[i] = pretty
		}
	}
	return strings.Join(parts, "\n"), nil
}

func scrubAndIndentJSON(b []byte) (string, error) {
	var jsonVal any
	if err := json.Unmarshal(b, &jsonVal); err != nil {
		return "", err
	}

	scrubbed, err := json.Marshal(obfuscateValues(jsonVal))
	if err != nil {
		return "", err
	}

	var out bytes.Buffer
	if err := json.Indent(&out, scrubbed, "", " "); err != nil {
		return "", err
	}
	return out.String(), nil
}

// obfuscateValues replaces the values of scrubbedKeys anywhere in a decoded
// JSON value, including inside nested objects and arrays.
func obfuscateValues(v any) any {
	switch val := v.(type) {
	case map[string]any:
		for k, nested := range val {
			if isScrubbedKey(k) {
				val[k] = "********"
				continue
			}
			val[k] = obfuscateValues(nested)
		}
	case []any:
		for i, nested := range val {
			val[i] = obfuscateValues(nested)
		}
	}
	return v
}

func isScrubbedKey(key string) bool {
	for _, k := range scrubbedKeys {
		if strings.EqualFold(k, key) {
			return true
		}
	}
	return false
}

const logReqMsg = `%s API Request Details:
---[ REQUEST ]---------------------------------------
%s
-----------------------------------------------------`

const logRespMsg = `%s API Response Details:
---[ RESPONSE ]--------------------------------------
%s
-----------------------------------------------------`
