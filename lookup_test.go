package sintax

import (
	"reflect"
	"testing"
)

func Test_Lookup(t *testing.T) {
	tests := []struct {
		name      string
		vars      map[string]any
		lookup    string
		want      any
		wantFound bool
		wantErr   bool
	}{
		{
			name:      "plain name",
			vars:      map[string]any{"a": 1},
			lookup:    "a",
			want:      1,
			wantFound: true,
		},
		{
			name: "flat key wins over a path",
			vars: map[string]any{
				"step.field": "flat",
				"step":       map[string]any{"field": "nested"},
			},
			lookup:    "step.field",
			want:      "flat",
			wantFound: true,
		},
		{
			name: "longest prefix owns the walk",
			vars: map[string]any{
				"row.record": map[string]any{"id": "long"},
				"row":        map[string]any{"record": map[string]any{"id": "short"}},
			},
			lookup:    "row.record.id",
			want:      "long",
			wantFound: true,
		},
		{
			name:      "walk into a nested map",
			vars:      map[string]any{"a": map[string]any{"b": map[string]any{"c": 3}}},
			lookup:    "a.b.c",
			want:      3,
			wantFound: true,
		},
		{
			name:      "walk into a list by position",
			vars:      map[string]any{"items": []any{"x", "y"}},
			lookup:    "items.1",
			want:      "y",
			wantFound: true,
		},
		{
			name:   "no key answers",
			vars:   map[string]any{"a": 1},
			lookup: "b.c",
		},
		{
			name:    "walk into plain text fails",
			vars:    map[string]any{"a": "text"},
			lookup:  "a.b",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found, err := Lookup(tt.vars, tt.lookup)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if found != tt.wantFound {
				t.Fatalf("found = %v, want %v", found, tt.wantFound)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("value = %#v, want %#v", got, tt.want)
			}
		})
	}
}
