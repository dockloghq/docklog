package access

import (
	"regexp"
	"strings"
)

func MatchesAnyPattern(patterns []string, identifiers ...string) bool {
	for _, id := range identifiers {
		for _, p := range patterns {
			if matched, _ := regexp.MatchString(p, id); matched {
				return true
			}
		}
	}
	return false
}

func PodAllowed(patterns []string, namespace, podName string) bool {
	return MatchesAnyPattern(patterns, podName, namespace+"/"+podName)
}

func ResourceAllowed(patterns []string, namespace, name string) bool {
	return MatchesAnyPattern(patterns, name, namespace+"/"+name)
}

// NamespaceVisible reports whether the patterns allow the namespace, or name
// something inside it, as "prod/api-*" does. It does not allow the resources in
// it: check those with ResourceAllowed.
func NamespaceVisible(patterns []string, namespace string) bool {
	if MatchesAnyPattern(patterns, namespace, namespace+"/placeholder") {
		return true
	}
	for _, p := range patterns {
		if own, _, found := strings.Cut(p, "/"); found && MatchesAnyPattern([]string{"^(?:" + own + ")$"}, namespace) {
			return true
		}
	}
	return false
}
