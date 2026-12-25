package clock

import "fmt"

const dayMinutes int = 1440

// Define the Clock type here.
type Clock struct {
	minutes int
}

func New(h, m int) Clock {
	minutes := (h * 60 + m) % dayMinutes

	if minutes < 0 {
		minutes += dayMinutes
	}
	
	return Clock{minutes: minutes}
}

func (c Clock) Add(m int) Clock {
	c.minutes = (c.minutes + m) % dayMinutes

	if c.minutes < 0 {
		c.minutes += dayMinutes
	}
	
	return c
}

func (c Clock) Subtract(m int) Clock {
	c.minutes = (c.minutes - m) % dayMinutes

	if c.minutes < 0 {
		c.minutes += dayMinutes
	}
	
	return c
}

func (c Clock) String() string {
	hour := (c.minutes / 60) % 24
	minute := c.minutes % 60
	
	return fmt.Sprintf("%02d:%02d", hour, minute)
}
