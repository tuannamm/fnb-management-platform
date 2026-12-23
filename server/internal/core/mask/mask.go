// Package mask hides personal values from people who may not see them (BR-510, BR-617).
package mask

import "strings"

// Phone keeps the last four digits: ******6789.
func Phone(value string) string {
	digits := strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, value)
	if len(digits) <= 4 {
		return "******"
	}
	return "******" + digits[len(digits)-4:]
}
