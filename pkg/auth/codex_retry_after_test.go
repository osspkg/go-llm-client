/*
 *  Copyright (c) 2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnit_CodexDeviceAuth_RetryAfterHeader(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		retryAfter string
		want       string
	}{
		{name: "delay seconds", retryAfter: "23", want: "23"},
		{name: "http date", retryAfter: "Fri, 01 Jan 2027 00:00:00 GMT", want: "Fri, 01 Jan 2027 00:00:00 GMT"},
		{name: "absent", retryAfter: "", want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				if tc.retryAfter != "" {
					writer.Header().Set("Retry-After", tc.retryAfter)
				}
				writer.WriteHeader(http.StatusTooManyRequests)
				_, _ = writer.Write([]byte(`{"error":"rate limited"}`))
			}))
			defer server.Close()

			authenticator, err := NewCodexDeviceAuth(WithCodexIssuer(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			_, err = authenticator.RequestDeviceCode(t.Context())
			var httpErr *CodexHTTPError
			if !errors.As(err, &httpErr) {
				t.Fatalf("error = %v, want *CodexHTTPError", err)
			}
			if httpErr.StatusCode != http.StatusTooManyRequests {
				t.Fatalf("status code = %d, want %d", httpErr.StatusCode, http.StatusTooManyRequests)
			}
			if httpErr.RetryAfter != tc.want {
				t.Fatalf("RetryAfter = %q, want %q", httpErr.RetryAfter, tc.want)
			}
			if !errors.Is(err, ErrCodexServerResponse) {
				t.Fatalf("error = %v, want ErrCodexServerResponse", err)
			}
			if got, want := httpErr.Error(), "auth: codex request device code: http status 429"; got != want {
				t.Fatalf("Error() = %q, want %q", got, want)
			}
		})
	}
}
