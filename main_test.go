package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		tmpl     string
		data     any
		expected string
		wantErr  bool
	}{
		{
			name:     "simple substitution",
			tmpl:     "Hello, {{.name}}!",
			data:     map[string]any{"name": "World"},
			expected: "Hello, World!",
		},
		{
			name:     "no data",
			tmpl:     "Hello, World!",
			data:     nil,
			expected: "Hello, World!",
		},
		{
			name:    "invalid template",
			tmpl:    "{{.unclosed",
			data:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := replace(strings.NewReader(tt.tmpl), &out, tt.data)
			if (err != nil) != tt.wantErr {
				t.Fatalf("replace() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && out.String() != tt.expected {
				t.Errorf("got %q, want %q", out.String(), tt.expected)
			}
		})
	}
}
