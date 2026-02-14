package key

import "strings"

func ExtractProvider(nodeID string) string {
	if parts := strings.SplitN(nodeID, "_", 2); len(parts) > 0 {
		return parts[0]
	}
	return nodeID
}
