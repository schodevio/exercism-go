package luhn

import (
	"strings"
)

func Valid(id string) bool {
	id = strings.ReplaceAll(id, " ", "")

	if len(id) <= 1 {
        return false
    }

	even := false
	sum := 0

	for i := len(id) - 1; i >=0; i-- {
		char := id[i]

		if char < '0' || char > '9' {
			return false
		}

		digit := int(char - '0')

		if even {
            digit *= 2

            if digit > 9 {
                digit -= 9
            }
        }

		sum += digit
		even = !even
	}

	return sum % 10 == 0
}
