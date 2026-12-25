package raindrops

import "fmt"

func Convert(number int) string {
	output := ""

	if number % 3 == 0 {
		output = fmt.Sprintf("%sPling", output)
	}

	if number % 5 == 0 {
		output = fmt.Sprintf("%sPlang", output)
	}

	if number % 7 == 0 {
		output = fmt.Sprintf("%sPlong", output)
	}

	if output == "" {
		output = fmt.Sprintf("%d", number)
	}

	return output
}
