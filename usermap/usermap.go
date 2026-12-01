package usermap

func CountUniqueUsers(userIDs []string) int {
	seen := make(map[string]bool)

	for _, id := range userIDs {
		seen[id] = true
	}

	return len(seen)
}