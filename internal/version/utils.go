package version

import (
	"fmt"
	"sort"
	"strings"
)

func SortVersions(versions []Version) {
	sort.Slice(versions, func(i, j int) bool {
		return CompareVersions(versions[j].Version, versions[i].Version) < 0
	})
}

func CompareVersions(v1, v2 string) int {
	parts1 := parseVersionParts(v1)
	parts2 := parseVersionParts(v2)

	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	for i := 0; i < maxLen; i++ {
		n1 := 0
		n2 := 0
		if i < len(parts1) {
			fmt.Sscanf(parts1[i], "%d", &n1)
		}
		if i < len(parts2) {
			fmt.Sscanf(parts2[i], "%d", &n2)
		}

		if n1 < n2 {
			return -1
		}
		if n1 > n2 {
			return 1
		}
	}

	return len(parts1) - len(parts2)
}

func parseVersionParts(v string) []string {
	return strings.Split(v, ".")
}
