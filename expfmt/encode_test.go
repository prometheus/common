// Copyright 2018 The Prometheus Authors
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

package expfmt

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/prometheus/common/model"
)

func TestNegotiate(t *testing.T) {
	acceptValuePrefix := "application/vnd.google.protobuf;proto=io.prometheus.client.MetricFamily"
	tests := []struct {
		name              string
		acceptHeaderValue string
		expectedFmt       string
	}{
		{
			name:              "delimited format",
			acceptHeaderValue: acceptValuePrefix + ";encoding=delimited",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=delimited; escaping=underscores",
		},
		{
			name:              "text format",
			acceptHeaderValue: acceptValuePrefix + ";encoding=text",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=text; escaping=underscores",
		},
		{
			name:              "compact text format",
			acceptHeaderValue: acceptValuePrefix + ";encoding=compact-text",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=compact-text; escaping=underscores",
		},
		{
			name:              "plain text format",
			acceptHeaderValue: "text/plain;version=0.0.4",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=underscores",
		},
		{
			name:              "delimited format utf-8",
			acceptHeaderValue: acceptValuePrefix + ";encoding=delimited; escaping=allow-utf-8;",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=delimited; escaping=allow-utf-8",
		},
		{
			name:              "text format utf-8",
			acceptHeaderValue: acceptValuePrefix + ";encoding=text; escaping=allow-utf-8;",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=text; escaping=allow-utf-8",
		},
		{
			name:              "compact text format utf-8",
			acceptHeaderValue: acceptValuePrefix + ";encoding=compact-text; escaping=allow-utf-8;",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=compact-text; escaping=allow-utf-8",
		},
		{
			name:              "plain text format 0.0.4 with utf-8 not valid, falls back",
			acceptHeaderValue: "text/plain;version=0.0.4;",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=underscores",
		},
		{
			name:              "plain text format 0.0.4 with utf-8 not valid, falls back",
			acceptHeaderValue: "text/plain;version=0.0.4; escaping=values;",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "wildcard */*",
			acceptHeaderValue: "*/*",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=underscores",
		},
		{
			name:              "browser Accept header with wildcard",
			acceptHeaderValue: "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=underscores",
		},
		{
			name:              "json with wildcard fallback",
			acceptHeaderValue: "application/json, */*",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=underscores",
		},
	}

	oldDefault := model.NameEscapingScheme
	model.NameEscapingScheme = model.UnderscoreEscaping
	defer func() {
		model.NameEscapingScheme = oldDefault
	}()

	for i, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := http.Header{}
			h.Add(hdrAccept, test.acceptHeaderValue)
			actualFmt := string(Negotiate(h))
			if actualFmt != test.expectedFmt {
				t.Errorf("case %d: expected Negotiate to return format %s, but got %s instead", i, test.expectedFmt, actualFmt)
			}
		})
	}
}

func TestNegotiateIncludingOpenMetrics(t *testing.T) {
	acceptValuePrefix := "application/vnd.google.protobuf;proto=io.prometheus.client.MetricFamily"
	tests := []struct {
		name              string
		acceptHeaderValue string
		expectedFmt       string
	}{
		{
			name:              "OM format, no version",
			acceptHeaderValue: "application/openmetrics-text",
			expectedFmt:       "application/openmetrics-text; version=0.0.1; charset=utf-8; escaping=values",
		},
		{
			name:              "OM format, 0.0.1 version",
			acceptHeaderValue: "application/openmetrics-text;version=0.0.1; escaping=underscores",
			expectedFmt:       "application/openmetrics-text; version=0.0.1; charset=utf-8; escaping=underscores",
		},
		{
			name:              "OM format, 1.0.0 version",
			acceptHeaderValue: "application/openmetrics-text;version=1.0.0",
			expectedFmt:       "application/openmetrics-text; version=1.0.0; charset=utf-8; escaping=values",
		},
		{
			name:              "OM format, 2.0.0 version",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "OM format, 0.0.1 version with utf-8 is not valid, falls back",
			acceptHeaderValue: "application/openmetrics-text;version=0.0.1",
			expectedFmt:       "application/openmetrics-text; version=0.0.1; charset=utf-8; escaping=values",
		},
		{
			name:              "OM format, 1.0.0 version with utf-8 is not valid, falls back",
			acceptHeaderValue: "application/openmetrics-text;version=1.0.0; escaping=values;",
			expectedFmt:       "application/openmetrics-text; version=1.0.0; charset=utf-8; escaping=values",
		},
		{
			name:              "OM format, invalid version",
			acceptHeaderValue: "application/openmetrics-text;version=0.0.4",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "compact text format",
			acceptHeaderValue: acceptValuePrefix + ";encoding=compact-text; escaping=underscores",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=compact-text; escaping=underscores",
		},
		{
			name:              "plain text format",
			acceptHeaderValue: "text/plain;version=0.0.4",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "plain text format 0.0.4",
			acceptHeaderValue: "text/plain;version=0.0.4; escaping=allow-utf-8",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=allow-utf-8",
		},
		{
			name:              "delimited format utf-8",
			acceptHeaderValue: acceptValuePrefix + ";encoding=delimited; escaping=allow-utf-8;",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=delimited; escaping=allow-utf-8",
		},
		{
			name:              "text format utf-8",
			acceptHeaderValue: acceptValuePrefix + ";encoding=text; escaping=allow-utf-8;",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=text; escaping=allow-utf-8",
		},
		{
			name:              "compact text format utf-8",
			acceptHeaderValue: acceptValuePrefix + ";encoding=compact-text; escaping=allow-utf-8;",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=compact-text; escaping=allow-utf-8",
		},
		{
			name:              "delimited format escaped",
			acceptHeaderValue: acceptValuePrefix + ";encoding=delimited; escaping=underscores;",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=delimited; escaping=underscores",
		},
		{
			name:              "text format escaped",
			acceptHeaderValue: acceptValuePrefix + ";encoding=text; escaping=underscores;",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=text; escaping=underscores",
		},
		{
			name:              "compact text format escaped",
			acceptHeaderValue: acceptValuePrefix + ";encoding=compact-text; escaping=underscores;",
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=compact-text; escaping=underscores",
		},
		{
			name:              "wildcard */*",
			acceptHeaderValue: "*/*",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "browser Accept header with wildcard",
			acceptHeaderValue: "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "json with wildcard fallback",
			acceptHeaderValue: "application/json, */*",
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
	}

	oldDefault := model.NameEscapingScheme
	model.NameEscapingScheme = model.ValueEncodingEscaping
	defer func() {
		model.NameEscapingScheme = oldDefault
	}()

	for i, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := http.Header{}
			h.Add(hdrAccept, test.acceptHeaderValue)
			actualFmt := string(NegotiateIncludingOpenMetrics(h))
			if actualFmt != test.expectedFmt {
				t.Errorf("case %d: expected Negotiate to return format %s, but got %s instead", i, test.expectedFmt, actualFmt)
			}
		})
	}
}

func TestNegotiateAccept(t *testing.T) {
	tests := []struct {
		name              string
		acceptHeaderValue string
		acceptedFormats   []Format
		expectedFmt       string
	}{
		{
			name:              "zero quality protobuf falls back to text",
			acceptHeaderValue: "application/vnd.google.protobuf;proto=io.prometheus.client.MetricFamily;encoding=delimited;q=0",
			acceptedFormats:   []Format{FmtProtoDelim, FmtText},
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "zero quality OpenMetrics falls back to text",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0;q=0",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0, FmtText},
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "unsupported positive quality does not enable rejected format",
			acceptHeaderValue: "application/json;q=1, application/openmetrics-text;version=1.0.0;q=0",
			acceptedFormats:   []Format{FmtOpenMetrics_1_0_0, FmtText},
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "small positive quality remains acceptable",
			acceptHeaderValue: "application/openmetrics-text;version=1.0.0;q=0.001",
			acceptedFormats:   []Format{FmtOpenMetrics_1_0_0, FmtText},
			expectedFmt:       "application/openmetrics-text; version=1.0.0; charset=utf-8; escaping=values",
		},
		{
			name:              "zero quality OpenMetrics with wildcard falls back to text",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0;q=0, */*;q=0.5",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0, FmtText},
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "zero quality OpenMetrics with wildcard can still be the first format fallback",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0;q=0, */*;q=0.5",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0},
			expectedFmt:       "application/openmetrics-text; version=2.0.0; charset=utf-8; escaping=values",
		},
		{
			name:              "zero quality text can still be the text fallback",
			acceptHeaderValue: "text/plain;version=0.0.4;q=0",
			acceptedFormats:   []Format{FmtText},
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "zero quality clause does not exclude a format from another matching clause",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0;q=0, */*;version=2.0.0;q=0.5",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0, FmtText},
			expectedFmt:       "application/openmetrics-text; version=2.0.0; charset=utf-8; escaping=allow-utf-8",
		},
		{
			name:              "requested OM 2.0-rc, accepted OM 2.0-rc",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0-rc",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0_rc, FmtText},
			expectedFmt:       "application/openmetrics-text; version=2.0.0-rc; charset=utf-8; escaping=allow-utf-8",
		},
		{
			name:              "requested OM 2.0-rc with explicit escaping",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0-rc;escaping=underscores",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0_rc, FmtText},
			expectedFmt:       "application/openmetrics-text; version=2.0.0-rc; charset=utf-8; escaping=underscores",
		},
		{
			name:              "requested OM 2.0, accepted OM 2.0",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0, FmtText},
			expectedFmt:       "application/openmetrics-text; version=2.0.0; charset=utf-8; escaping=allow-utf-8",
		},
		{
			name:              "requested OM 2.0 with explicit escaping",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0;escaping=underscores",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0, FmtText},
			expectedFmt:       "application/openmetrics-text; version=2.0.0; charset=utf-8; escaping=underscores",
		},
		{
			name:              "requested OM 2.0 with unknown escaping",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0;escaping=foo",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0, FmtText},
			expectedFmt:       "application/openmetrics-text; version=2.0.0; charset=utf-8; escaping=allow-utf-8",
		},
		{
			name:              "requested OM 1.0 without escaping keeps the default",
			acceptHeaderValue: "application/openmetrics-text;version=1.0.0",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0, FmtOpenMetrics_1_0_0, FmtText},
			expectedFmt:       "application/openmetrics-text; version=1.0.0; charset=utf-8; escaping=values",
		},
		{
			name:              "escaping from a skipped clause is not applied to the match",
			acceptHeaderValue: "application/json;escaping=allow-utf-8, text/plain;version=0.0.4",
			acceptedFormats:   []Format{FmtProtoDelim, FmtText},
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "requested OM 2.0, not accepted, falls back to text",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0",
			acceptedFormats:   []Format{FmtOpenMetrics_1_0_0, FmtText},
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "requested OM 2.0, not accepted, falls back to first format when no text in accepted",
			acceptHeaderValue: "application/openmetrics-text;version=2.0.0",
			acceptedFormats:   []Format{FmtProtoDelim},
			expectedFmt:       "application/vnd.google.protobuf; proto=io.prometheus.client.MetricFamily; encoding=delimited; escaping=values",
		},
		{
			name:              "requested OM 1.0 and 2.0, prefers higher q value",
			acceptHeaderValue: "application/openmetrics-text;version=1.0.0;q=0.8, application/openmetrics-text;version=2.0.0;q=0.9",
			acceptedFormats:   []Format{FmtOpenMetrics_1_0_0, FmtOpenMetrics_2_0_0, FmtText},
			expectedFmt:       "application/openmetrics-text; version=2.0.0; charset=utf-8; escaping=allow-utf-8",
		},
		{
			name:              "wildcard */* matches text format if present",
			acceptHeaderValue: "*/*",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0, FmtProtoDelim, FmtText},
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "wildcard */* with text first in accepted",
			acceptHeaderValue: "*/*",
			acceptedFormats:   []Format{FmtText, FmtProtoDelim},
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "wildcard */* falls back to first format when no text in accepted",
			acceptHeaderValue: "*/*",
			acceptedFormats:   []Format{FmtOpenMetrics_2_0_0, FmtProtoDelim},
			expectedFmt:       "application/openmetrics-text; version=2.0.0; charset=utf-8; escaping=values",
		},
		{
			name:              "unversioned text/plain matches FmtText",
			acceptHeaderValue: "text/plain",
			acceptedFormats:   []Format{FmtProtoDelim, FmtText},
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
		{
			name:              "empty accepted list defaults to FmtText",
			acceptHeaderValue: "application/unknown",
			acceptedFormats:   nil,
			expectedFmt:       "text/plain; version=0.0.4; charset=utf-8; escaping=values",
		},
	}

	oldDefault := model.NameEscapingScheme
	model.NameEscapingScheme = model.ValueEncodingEscaping
	defer func() {
		model.NameEscapingScheme = oldDefault
	}()

	for i, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := http.Header{}
			h.Add(hdrAccept, test.acceptHeaderValue)
			actualFmt := string(NegotiateAccept(h, test.acceptedFormats...))
			if actualFmt != test.expectedFmt {
				t.Errorf("case %d: expected NegotiateAccept to return format %s, but got %s instead", i, test.expectedFmt, actualFmt)
			}
		})
	}
}

func TestDefaultAcceptedFormats(t *testing.T) {
	require.Equal(t, []Format{
		FmtProtoDelim,
		FmtProtoText,
		FmtProtoCompact,
		FmtText,
		FmtText_1_0_0,
	}, DefaultAcceptedFormats())

	require.Equal(t, []Format{
		FmtOpenMetrics_1_0_0,
		FmtOpenMetrics_0_0_1,
		FmtProtoDelim,
		FmtProtoText,
		FmtProtoCompact,
		FmtText,
		FmtText_1_0_0,
	}, DefaultOpenMetricsAcceptedFormats())

	// Verify slices are cloned and mutating the returned slice doesn't alter subsequent calls.
	cloned := DefaultAcceptedFormats()
	cloned[0] = FmtUnknown
	require.NotEqual(t, cloned[0], DefaultAcceptedFormats()[0])

	for _, accept := range []string{
		"application/vnd.google.protobuf;proto=io.prometheus.client.MetricFamily;encoding=delimited",
		"application/openmetrics-text;version=1.0.0",
		"application/openmetrics-text;version=2.0.0",
		"text/plain",
		"*/*",
		"unknown/format",
	} {
		h := http.Header{}
		h.Set(hdrAccept, accept)
		require.Equal(t, NegotiateAccept(h, DefaultAcceptedFormats()...), Negotiate(h))
		require.Equal(t, NegotiateAccept(h, DefaultOpenMetricsAcceptedFormats()...), NegotiateIncludingOpenMetrics(h))
	}
}

func TestEncode(t *testing.T) {
	metric1 := &dto.MetricFamily{
		Name: proto.String("foo_metric"),
		Type: dto.MetricType_UNTYPED.Enum(),
		Unit: proto.String("seconds"),
		Metric: []*dto.Metric{
			{
				Untyped: &dto.Untyped{
					Value: proto.Float64(1.234),
				},
			},
		},
	}

	scenarios := []struct {
		metric  *dto.MetricFamily
		format  Format
		options []EncoderOption
		expOut  string
	}{
		// 1: Untyped ProtoDelim
		{
			metric: metric1,
			format: FmtProtoDelim,
		},
		// 2: Untyped FmtProtoCompact
		{
			metric: metric1,
			format: FmtProtoCompact,
		},
		// 3: Untyped FmtProtoText
		{
			metric: metric1,
			format: FmtProtoText,
		},
		// 4: Untyped FmtText
		{
			metric: metric1,
			format: FmtText,
			expOut: `# TYPE foo_metric untyped
foo_metric 1.234
`,
		},
		// 5: Untyped FmtOpenMetrics_0_0_1
		{
			metric: metric1,
			format: FmtOpenMetrics_0_0_1,
			expOut: `# TYPE foo_metric unknown
# UNIT foo_metric seconds
foo_metric 1.234
`,
		},
		// 6: Untyped FmtOpenMetrics_1_0_0
		{
			metric: metric1,
			format: FmtOpenMetrics_1_0_0,
			expOut: `# TYPE foo_metric unknown
# UNIT foo_metric seconds
foo_metric 1.234
`,
		},
		// 7: Simple Counter FmtOpenMetrics_1_0_0
		{
			metric: metric1,
			format: FmtOpenMetrics_1_0_0,
			expOut: `# TYPE foo_metric unknown
# UNIT foo_metric seconds
foo_metric 1.234
`,
		},
		// 8: Untyped FmtOpenMetrics_2_0_0
		{
			metric: metric1,
			format: FmtOpenMetrics_2_0_0,
			expOut: `# TYPE foo_metric unknown
# UNIT foo_metric seconds
foo_metric 1.234
`,
		},
	}
	for i, scenario := range scenarios {
		out := bytes.NewBuffer(make([]byte, 0, len(scenario.expOut)))
		enc := NewEncoder(out, scenario.format, scenario.options...)
		err := enc.Encode(scenario.metric)
		if err != nil {
			t.Errorf("%d. error: %s", i, err)
			continue
		}

		if expected, got := len(scenario.expOut), len(out.Bytes()); expected != 0 && expected != got {
			t.Errorf(
				"%d. expected %d bytes written, got %d",
				i, expected, got,
			)
		}
		if expected, got := scenario.expOut, out.String(); expected != "" && expected != got {
			t.Errorf(
				"%d. expected out=%q, got %q",
				i, expected, got,
			)
		}

		if len(out.Bytes()) == 0 {
			t.Errorf(
				"%d. expected output not to be empty",
				i,
			)
		}
	}
}

func TestEscapedEncode(t *testing.T) {
	tests := []struct {
		name   string
		format Format
	}{
		{
			name:   "ProtoDelim",
			format: FmtProtoDelim,
		},
		{
			name:   "ProtoDelim with escaping underscores",
			format: FmtProtoDelim + "; escaping=underscores",
		},
		{
			name:   "ProtoCompact",
			format: FmtProtoCompact,
		},
		{
			name:   "ProtoText",
			format: FmtProtoText,
		},
		{
			name:   "Text",
			format: FmtText,
		},
	}

	metric := &dto.MetricFamily{
		Name: proto.String("foo.metric"),
		Type: dto.MetricType_UNTYPED.Enum(),
		Metric: []*dto.Metric{
			{
				Untyped: &dto.Untyped{
					Value: proto.Float64(1.234),
				},
			},
			{
				Label: []*dto.LabelPair{
					{
						Name:  proto.String("dotted.label.name"),
						Value: proto.String("my.label.value"),
					},
				},
				Untyped: &dto.Untyped{
					Value: proto.Float64(8),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buff bytes.Buffer
			encoder := NewEncoder(&buff, tt.format)
			err := encoder.Encode(metric)
			require.NoError(t, err)

			s := buff.String()
			assert.NotContains(t, s, "foo.metric")
			assert.Contains(t, s, "foo_metric")
			assert.NotContains(t, s, "dotted.label.name")
			assert.Contains(t, s, "dotted_label_name")
			assert.Contains(t, s, "my.label.value")
		})
	}
}

func TestDottedEncode(t *testing.T) {
	//nolint:staticcheck
	model.NameValidationScheme = model.UTF8Validation
	metric := &dto.MetricFamily{
		Name: proto.String("foo.metric"),
		Type: dto.MetricType_COUNTER.Enum(),
		Metric: []*dto.Metric{
			{
				Counter: &dto.Counter{
					Value: proto.Float64(1.234),
				},
			},
			{
				Label: []*dto.LabelPair{
					{
						Name:  proto.String("dotted.label.name"),
						Value: proto.String("my.label.value"),
					},
				},
				Counter: &dto.Counter{
					Value: proto.Float64(8),
				},
			},
		},
	}

	scenarios := []struct {
		format           Format
		expectMetricName string
		expectLabelName  string
	}{
		{
			format:           FmtProtoDelim,
			expectMetricName: "foo_metric",
			expectLabelName:  "dotted_label_name",
		},
		{
			format:           FmtProtoDelim.WithEscapingScheme(model.NoEscaping),
			expectMetricName: "foo.metric",
			expectLabelName:  "dotted.label.name",
		},
		{
			format:           FmtProtoDelim.WithEscapingScheme(model.DotsEscaping),
			expectMetricName: "foo_dot_metric",
			expectLabelName:  "dotted_dot_label_dot_name",
		},
		{
			format:           FmtText,
			expectMetricName: "foo_metric",
			expectLabelName:  "dotted_label_name",
		},
		{
			format:           FmtText.WithEscapingScheme(model.NoEscaping),
			expectMetricName: "foo.metric",
			expectLabelName:  "dotted.label.name",
		},
		{
			format:           FmtText.WithEscapingScheme(model.DotsEscaping),
			expectMetricName: "foo_dot_metric",
			expectLabelName:  "dotted_dot_label_dot_name",
		},
		// common library does not support proto text or open metrics parsing so we
		// do not test those here.
	}

	for i, scenario := range scenarios {
		out := bytes.NewBuffer(make([]byte, 0))
		enc := NewEncoder(out, scenario.format)
		err := enc.Encode(metric)
		if err != nil {
			t.Errorf("%d. error: %s", i, err)
			continue
		}

		dec := NewDecoder(bytes.NewReader(out.Bytes()), scenario.format)
		var gotFamily dto.MetricFamily
		err = dec.Decode(&gotFamily)
		if err != nil {
			t.Errorf("%v: unexpected error during decode: %s", scenario.format, err.Error())
		}
		if gotFamily.GetName() != scenario.expectMetricName {
			t.Errorf("%v: incorrect encoded metric name, want %v, got %v", scenario.format, scenario.expectMetricName, gotFamily.GetName())
		}
		lName := gotFamily.GetMetric()[1].Label[0].GetName()
		if lName != scenario.expectLabelName {
			t.Errorf("%v: incorrect encoded label name, want %v, got %v", scenario.format, scenario.expectLabelName, lName)
		}
	}
}

func BenchmarkNegotiate(b *testing.B) {
	h := http.Header{}
	h.Set(hdrAccept, "application/vnd.google.protobuf;proto=io.prometheus.client.MetricFamily;encoding=delimited;q=0.7,text/plain;version=0.0.4;q=0.3,application/json;q=0.1,*/*;q=0.01")
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = Negotiate(h)
	}
}

func BenchmarkNegotiateIncludingOpenMetrics(b *testing.B) {
	h := http.Header{}
	h.Set(hdrAccept, "application/openmetrics-text;version=1.0.0;q=0.8,application/openmetrics-text;version=0.0.1;q=0.5,text/plain;version=0.0.4;q=0.3,*/*;q=0.1")
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = NegotiateIncludingOpenMetrics(h)
	}
}

func BenchmarkNegotiateAccept(b *testing.B) {
	h := http.Header{}
	h.Set(hdrAccept, "application/openmetrics-text;version=1.0.0;q=0.8,text/plain;version=0.0.4;q=0.3,*/*;q=0.1")
	accepted := []Format{FmtOpenMetrics_1_0_0, FmtOpenMetrics_0_0_1, FmtProtoDelim, FmtProtoText, FmtProtoCompact, FmtText}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = NegotiateAccept(h, accepted...)
	}
}

func TestNegotiateAcceptEncodeUTF8Names(t *testing.T) {
	mf := &dto.MetricFamily{
		Name: proto.String("my.metric"),
		Type: dto.MetricType_GAUGE.Enum(),
		Metric: []*dto.Metric{
			{
				Label: []*dto.LabelPair{{Name: proto.String("my.label"), Value: proto.String("v")}},
				Gauge: &dto.Gauge{Value: proto.Float64(1)},
			},
		},
	}

	tests := []struct {
		name     string
		accept   string
		expected string
	}{
		{
			name:     "OM 2.0-rc without escaping keeps UTF-8 names",
			accept:   "application/openmetrics-text;version=2.0.0-rc",
			expected: `{"my.metric","my.label"="v"} 1.0`,
		},
		{
			name:     "OM 2.0-rc with escaping=underscores escapes",
			accept:   "application/openmetrics-text;version=2.0.0-rc;escaping=underscores",
			expected: `my_metric{my_label="v"} 1.0`,
		},
		{
			name:     "OM 2.0 without escaping keeps UTF-8 names",
			accept:   "application/openmetrics-text;version=2.0.0",
			expected: `{"my.metric","my.label"="v"} 1.0`,
		},
		{
			name:     "OM 2.0 with escaping=underscores escapes",
			accept:   "application/openmetrics-text;version=2.0.0;escaping=underscores",
			expected: `my_metric{my_label="v"} 1.0`,
		},
		{
			name:     "OM 1.0 without escaping escapes",
			accept:   "application/openmetrics-text;version=1.0.0",
			expected: `my_metric{my_label="v"} 1.0`,
		},
		{
			name:     "text without escaping escapes",
			accept:   "text/plain;version=0.0.4",
			expected: `my_metric{my_label="v"} 1`,
		},
	}

	oldDefault := model.NameEscapingScheme
	model.NameEscapingScheme = model.UnderscoreEscaping
	defer func() {
		model.NameEscapingScheme = oldDefault
	}()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := http.Header{}
			h.Add(hdrAccept, tt.accept)
			format := NegotiateAccept(h, FmtOpenMetrics_2_0_0_rc, FmtOpenMetrics_2_0_0, FmtOpenMetrics_1_0_0, FmtText)

			var buf bytes.Buffer
			enc := NewEncoder(&buf, format)
			require.NoError(t, enc.Encode(mf))
			require.NoError(t, enc.(Closer).Close())
			require.Contains(t, buf.String(), tt.expected)
		})
	}
}

func TestNewEncoder_OpenMetricsVersionDispatch(t *testing.T) {
	counterMetric := &dto.MetricFamily{
		Name: proto.String("test_counter"),
		Type: dto.MetricType_COUNTER.Enum(),
		Metric: []*dto.Metric{
			{
				Counter: &dto.Counter{
					Value: proto.Float64(42),
					CreatedTimestamp: &timestamppb.Timestamp{
						Seconds: 1234567890,
						Nanos:   0,
					},
				},
			},
		},
	}

	tests := []struct {
		name         string
		format       Format
		expectedLine string
	}{
		{
			name:         "OpenMetrics 1.0.0",
			format:       FmtOpenMetrics_1_0_0,
			expectedLine: "# TYPE test_counter unknown\ntest_counter 42.0\n",
		},
		{
			name:         "OpenMetrics 0.0.1",
			format:       FmtOpenMetrics_0_0_1,
			expectedLine: "# TYPE test_counter unknown\ntest_counter 42.0\n",
		},
		{
			name:         "OpenMetrics 2.0.0-rc standard",
			format:       FmtOpenMetrics_2_0_0_rc,
			expectedLine: "# TYPE test_counter counter\ntest_counter 42.0 st@1234567890\n",
		},
		{
			name:         "OpenMetrics 2.0.0 standard",
			format:       FmtOpenMetrics_2_0_0,
			expectedLine: "# TYPE test_counter counter\ntest_counter 42.0 st@1234567890\n",
		},
		{
			name:         "OpenMetrics 2.0.0 reordered parameters",
			format:       Format("application/openmetrics-text; charset=utf-8; version=2.0.0"),
			expectedLine: "# TYPE test_counter counter\ntest_counter 42.0 st@1234567890\n",
		},
		{
			name:         "OpenMetrics 2.0.0 quoted version parameter",
			format:       Format(`application/openmetrics-text; version="2.0.0"; charset=utf-8`),
			expectedLine: "# TYPE test_counter counter\ntest_counter 42.0 st@1234567890\n",
		},
		{
			name:         "OpenMetrics 2.0.0 with escaping scheme",
			format:       Format("application/openmetrics-text; version=2.0.0; charset=utf-8; escaping=values"),
			expectedLine: "# TYPE test_counter counter\ntest_counter 42.0 st@1234567890\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			enc := NewEncoder(&buf, tt.format)
			err := enc.Encode(counterMetric)
			require.NoError(t, err)
			closer, ok := enc.(Closer)
			require.True(t, ok)
			err = closer.Close()
			require.NoError(t, err)

			output := buf.String()
			require.Contains(t, output, tt.expectedLine)
			require.True(t, strings.HasSuffix(output, "# EOF\n"))
		})
	}
}

func TestNegotiatePrometheusTextVersion(t *testing.T) {
	const prometheusAccept = "application/openmetrics-text;version=1.0.0;escaping=allow-utf-8;q=0.6,application/openmetrics-text;version=0.0.1;q=0.5,text/plain;version=1.0.0;escaping=allow-utf-8;q=0.4,text/plain;version=0.0.4;q=0.3,*/*;q=0.2"
	type testCase struct {
		name     string
		accept   string
		accepted []Format
		want     Format
		sample   string
	}
	tests := []testCase{
		{
			name:     "Prometheus scrape preserves UTF-8 without OpenMetrics",
			accept:   prometheusAccept,
			accepted: DefaultAcceptedFormats(),
			want:     FmtText_1_0_0.WithEscapingScheme(model.NoEscaping),
			sample:   `{"my.metric","my.label"="v"} 1`,
		},
		{
			name:     "explicit UTF-8 text 1.0.0 with OpenMetrics enabled",
			accept:   "text/plain;version=1.0.0;escaping=allow-utf-8",
			accepted: DefaultOpenMetricsAcceptedFormats(),
			want:     FmtText_1_0_0.WithEscapingScheme(model.NoEscaping),
			sample:   `{"my.metric","my.label"="v"} 1`,
		},
		{
			name:     "text 1.0.0 honors explicit underscores",
			accept:   "text/plain;version=1.0.0;escaping=underscores",
			accepted: DefaultAcceptedFormats(),
			want:     FmtText_1_0_0.WithEscapingScheme(model.UnderscoreEscaping),
			sample:   `my_metric{my_label="v"} 1`,
		},
		{
			name:     "text 1.0.0 without escaping uses the default",
			accept:   "text/plain;version=1.0.0",
			accepted: DefaultAcceptedFormats(),
			want:     FmtText_1_0_0.WithEscapingScheme(model.UnderscoreEscaping),
			sample:   `my_metric{my_label="v"} 1`,
		},
		{
			name:     "higher quality legacy text wins without inheriting escaping",
			accept:   "text/plain;version=1.0.0;escaping=allow-utf-8;q=0.4,text/plain;version=0.0.4;q=0.8",
			accepted: DefaultAcceptedFormats(),
			want:     FmtText.WithEscapingScheme(model.UnderscoreEscaping),
			sample:   `my_metric{my_label="v"} 1`,
		},
		{
			name:     "caller can restrict support to legacy text",
			accept:   prometheusAccept,
			accepted: []Format{FmtText},
			want:     FmtText.WithEscapingScheme(model.UnderscoreEscaping),
			sample:   `my_metric{my_label="v"} 1`,
		},
	}
	for _, accept := range []string{"", "text/plain", "*/*", "application/json", "text/plain;version=9.9.9"} {
		tests = append(tests, testCase{
			name:     "legacy fallback for " + accept,
			accept:   accept,
			accepted: DefaultAcceptedFormats(),
			want:     FmtText.WithEscapingScheme(model.UnderscoreEscaping),
			sample:   `my_metric{my_label="v"} 1`,
		})
	}

	mf := &dto.MetricFamily{
		Name: proto.String("my.metric"),
		Type: dto.MetricType_GAUGE.Enum(),
		Metric: []*dto.Metric{{
			Label: []*dto.LabelPair{{Name: proto.String("my.label"), Value: proto.String("v")}},
			Gauge: &dto.Gauge{Value: proto.Float64(1)},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := http.Header{}
			h.Set(hdrAccept, tt.accept)
			format := NegotiateAccept(h, tt.accepted...)
			require.Equal(t, tt.want, format)
			var buf bytes.Buffer
			enc := NewEncoder(&buf, format)
			require.NoError(t, enc.Encode(mf))
			require.NoError(t, enc.(Closer).Close())
			require.Contains(t, buf.String(), "\n"+tt.sample+"\n")
			require.NotContains(t, buf.String(), "# EOF")

			h.Set(hdrContentType, string(format))
			responseFormat := ResponseFormat(h)
			require.Equal(t, format.FormatType(), responseFormat.FormatType())
			require.Equal(t, format.Version(), responseFormat.Version())
			var decoded dto.MetricFamily
			require.NoError(t, NewDecoder(&buf, responseFormat).Decode(&decoded))
			if format.ToEscapingScheme() == model.NoEscaping {
				require.Equal(t, "my.metric", decoded.GetName())
				require.Equal(t, "my.label", decoded.Metric[0].Label[0].GetName())
			} else {
				require.Equal(t, "my_metric", decoded.GetName())
				require.Equal(t, "my_label", decoded.Metric[0].Label[0].GetName())
			}
			require.Equal(t, "v", decoded.Metric[0].Label[0].GetValue())
			require.Equal(t, float64(1), decoded.Metric[0].Gauge.GetValue())
		})
	}
}
