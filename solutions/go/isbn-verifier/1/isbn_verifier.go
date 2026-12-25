package isbnverifier

import "strings"

func IsValidISBN(isbn string) bool {
	isbn = strings.ReplaceAll(isbn, "-", "")

	if len(isbn) != 10 {
		return false
	}

	sum := 0
	val := 0
	
	for i, char := range isbn {
		if i == 9 && char == 'X' {
			val = 10
		} else if char >= '0' && char <= '9' {
			val = int(char - '0')
		} else {
			return false
		}

		sum += (10 - i) * val
	}

	return sum % 11 == 0
}
