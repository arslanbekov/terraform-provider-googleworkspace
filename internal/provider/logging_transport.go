// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"bytes"
	"encoding/json"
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
		reqData, err := httputil.DumpRequestOut(req, true)
		if err == nil {
			prettyPrint, err := prettyPrintJsonLines(reqData)
			if err != nil {
				// A request whose body can't be scrubbed is not logged; logging must never fail the request.
				log.Printf("[ERROR] %s API Request could not be formatted for logging: %v", t.name, err)
			} else {
				log.Printf("[DEBUG] "+logReqMsg, t.name, prettyPrint)
			}
		} else {
			log.Printf("[ERROR] %s API Request error: %#v", t.name, err)
		}
	}

	resp, err := t.transport.RoundTrip(req)
	if err != nil {
		return resp, err
	}

	if logging.IsDebugOrHigher() {
		respData, err := httputil.DumpResponse(resp, true)
		if err == nil {
			prettyPrint, err := prettyPrintJsonLines(respData)
			if err != nil {
				log.Printf("[ERROR] %s API Response could not be formatted for logging: %v", t.name, err)
			} else {
				log.Printf("[DEBUG] "+logRespMsg, t.name, prettyPrint)
			}
		} else {
			log.Printf("[ERROR] %s API Response error: %#v", t.name, err)
		}
	}

	return resp, nil
}

func NewTransportWithScrubbedLogs(name string, t http.RoundTripper) *loggingTransport {
	return &loggingTransport{name, t}
}

// prettyPrintJsonLines iterates through a []byte line-by-line,
// transforming any lines that are complete json into pretty-printed json.
// this was copied from the SDK's logging package
func prettyPrintJsonLines(b []byte) (string, error) {
	parts := strings.Split(string(b), "\n")
	for i, p := range parts {
		if b := []byte(p); json.Valid(b) {
			var out bytes.Buffer

			var jsonVal any
			err := json.Unmarshal(b, &jsonVal)
			if err != nil {
				return "", err
			}

			b, err = json.Marshal(obfuscateValues(jsonVal))
			if err != nil {
				return "", err
			}

			if err := json.Indent(&out, b, "", " "); err != nil {
				return "", err
			}
			parts[i] = out.String()
		}
	}
	return strings.Join(parts, "\n"), nil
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
