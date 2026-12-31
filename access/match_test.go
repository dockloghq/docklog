package access

import "testing"

func TestNamespaceVisible(t *testing.T) {
	for _, tc := range []struct {
		pattern, namespace string
		want               bool
	}{
		{"^prod$", "prod", true},
		{"^prod/api-.*$", "prod", true},
		{"^prod/api-.*$", "prod-eu", false},
		{"^prod/api-.*$", "my-prod", false},
		{"^prod/api-.*$", "dev", false},
		{"prod/(api|web)", "prod", true},
		{"(prod/api|dev)", "staging", false},
		{"^api-.*$", "prod", false},
	} {
		if got := NamespaceVisible([]string{tc.pattern}, tc.namespace); got != tc.want {
			t.Errorf("NamespaceVisible(%q, %q) = %v, want %v", tc.pattern, tc.namespace, got, tc.want)
		}
	}
	if ResourceAllowed([]string{"^prod/api-.*$"}, "prod", "db-1") {
		t.Error("prod/api-* must not allow prod/db-1")
	}
}
