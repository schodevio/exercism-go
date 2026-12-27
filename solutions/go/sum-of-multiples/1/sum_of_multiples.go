package sumofmultiples

func SumMultiples(limit int, divisors ...int) int {
    seen := make(map[int]struct{})
    sum := 0

    for _, divisor := range divisors {
        if divisor <= 0 {
            continue
        }

        for value := divisor; value < limit; value += divisor {
            if _, exists := seen[value]; exists {
                continue
            }

            seen[value] = struct{}{}
            sum += value
        }
    }

    return sum
}