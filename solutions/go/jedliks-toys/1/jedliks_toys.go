package jedlik

import "fmt"

// Drive reduces the battery according to the battery drain and increases the distance according to the speed.
func (c *Car) Drive() {
	if c.battery - c.batteryDrain >= 0 {
		c.battery -= c.batteryDrain
		c.distance += c.speed
	}
}

// DisplayDistance displays how many meters the car has travelled.
func (c *Car) DisplayDistance() string {
	return fmt.Sprintf("Driven %d meters", c.distance)
}

// DisplayBattery displays the car's current battery.
func (c *Car) DisplayBattery() string {
	return fmt.Sprintf("Battery at %d%%", c.battery)
}

func (c *Car) CanFinish(distance int) bool {
	battery := float64(c.battery) - (float64(distance) / float64(c.speed)) * float64(c.batteryDrain)

	return battery >= 0.0
}