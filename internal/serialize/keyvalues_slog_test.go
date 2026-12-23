//go:build go1.21
// +build go1.21

/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package serialize

import (
	"bytes"
	"log/slog"
	"testing"
)

type panickingTestError struct{}

func (panickingTestError) Error() string {
	panic("test error panic")
}

func TestGenerateJSONWithPanickingError(t *testing.T) {
	tests := []struct {
		name  string
		value slog.Value
		want  string
	}{
		{
			name:  "panicking error",
			value: slog.AnyValue(panickingTestError{}),
			want:  `"<panic: test error panic>"`,
		},
		{
			name:  "ordinary error",
			value: slog.AnyValue(testError("ordinary error")),
			want:  `"ordinary error"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got bytes.Buffer

			generateJSON(&got, tt.value)

			if got.String() != tt.want {
				t.Errorf("generateJSON() = %q, want %q", got.String(), tt.want)
			}
		})
	}
}

type testError string

func (e testError) Error() string {
	return string(e)
}
