// Copyright 2024 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package version

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrometheusUserAgent(t *testing.T) {
	require.Equal(t, "Prometheus/"+Version, PrometheusUserAgent())
}

func TestComponentUserAgent(t *testing.T) {
	require.Equal(t, "Component/"+Version, ComponentUserAgent("Component"))
}

func TestSlogRevision(t *testing.T) {
	origRevision, origComputed := Revision, computedRevision
	t.Cleanup(func() { Revision, computedRevision = origRevision, origComputed })

	// Without a revision set at build time, Slog falls back to the
	// revision computed from the build info, like Info and Print do.
	Revision, computedRevision = "", "abc123"
	require.Equal(t, "abc123", slogValue(Slog(), "revision"))

	// A revision set at build time takes precedence.
	Revision = "def456"
	require.Equal(t, "def456", slogValue(Slog(), "revision"))
}

func TestSlogTags(t *testing.T) {
	origTags := computedTags
	t.Cleanup(func() { computedTags = origTags })

	// Slog reports the build tags, like Print and BuildContext do.
	computedTags = "netgo,builtinassets"
	require.Equal(t, "netgo,builtinassets", slogValue(Slog(), "tags"))
}

// slogValue returns the value of key in attrs, or nil if key is absent.
func slogValue(attrs []any, key string) any {
	for i := 0; i+1 < len(attrs); i += 2 {
		if attrs[i] == key {
			return attrs[i+1]
		}
	}
	return nil
}
