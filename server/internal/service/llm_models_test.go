package service

import (
	"reflect"
	"testing"
)

func TestParseModelsJSONFormats(t *testing.T) {
	cases := []struct {
		name string
		data string
		want []string
	}{
		{
			name: "openai data array of objects",
			data: `{"object":"list","data":[{"id":"gpt-4o","object":"model"},{"id":"gpt-4o-mini"}]}`,
			want: []string{"gpt-4o", "gpt-4o-mini"},
		},
		{
			name: "models key",
			data: `{"models":[{"id":"claude-sonnet"},{"id":"claude-haiku"}]}`,
			want: []string{"claude-sonnet", "claude-haiku"},
		},
		{
			name: "bare array of strings",
			data: `["gpt-4o","text-embedding-3-small"]`,
			want: []string{"gpt-4o", "text-embedding-3-small"},
		},
		{
			name: "objects with name/model fallbacks",
			data: `{"data":[{"name":"name-only"},{"model":"model-only"},{"id":"id-first"}]}`,
			want: []string{"name-only", "model-only", "id-first"},
		},
		{
			name: "deduplicates ids",
			data: `{"data":[{"id":"dup"},{"id":"dup"},{"id":"other"}]}`,
			want: []string{"dup", "other"},
		},
		{
			name: "trims whitespace and skips empty",
			data: `{"data":[{"id":"  spaced  "},{"id":""},{"foo":"bar"}]}`,
			want: []string{"spaced"},
		},
		{
			name: "empty and garbage input",
			data: `{"data":[]}`,
			want: nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseModelsJSON([]byte(tc.data))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("parseModelsJSON(%s) = %v, want %v", tc.data, got, tc.want)
			}
		})
	}
}
