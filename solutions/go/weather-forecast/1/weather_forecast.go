// Package weather provides forecast functionality.
package weather

var (
	// CurrentCondition variable.
	CurrentCondition string

	// CurrentLocation variable.
	CurrentLocation  string
)

// Forecast function.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
