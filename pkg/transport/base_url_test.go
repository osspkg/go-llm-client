/*
 *  Copyright (c) 2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package transport_test

import (
	"errors"
	"testing"

	llmerrors "go.osspkg.com/llm-client/pkg/errors"
	"go.osspkg.com/llm-client/pkg/transport"
)

func TestBaseURLRejectsEmptyHostnameAndInvalidPortRange(t *testing.T) {
	for _, value := range []string{
		"https://:8080/v1",
		"http://:80",
		"https://example.test:99999/v1",
		"https://example.test:65536",
		"https://example.test:0/v1",
	} {
		t.Run(value, func(t *testing.T) {
			_, err := transport.New(value)
			if !errors.Is(err, llmerrors.ErrInvalidConfig) {
				t.Fatalf("New(%q) error = %v, want ErrInvalidConfig", value, err)
			}
		})
	}
}

func TestBaseURLAcceptsValidHostnamesAndPorts(t *testing.T) {
	for _, value := range []string{
		"https://example.test/v1",
		"https://example.test:8443/v1",
		"https://example.test:65535",
		"http://127.0.0.1:8080/v1",
		"http://[::1]:8080/v1",
	} {
		t.Run(value, func(t *testing.T) {
			client, err := transport.New(value)
			if err != nil || client == nil {
				t.Fatalf("New(%q) = (%v, %v), want non-nil client and nil error", value, client, err)
			}
		})
	}
}
