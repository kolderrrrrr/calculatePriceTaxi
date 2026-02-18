package kModules

type TripParameters struct {
	Distance (float64)
	Duration (float64)
}

const (
	pricePerKm     = 10.0 // Руб за км (в реальности это сложная формула)
	pricePerMinute = 2.0  // Руб за минуту
)

func CalculateBasePrice(trip TripParameters) float64 {
	return trip.Distance*pricePerKm + trip.Duration*pricePerMinute
}
