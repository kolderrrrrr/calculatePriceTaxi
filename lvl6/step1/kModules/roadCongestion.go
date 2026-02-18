package kModules

type WeatherCondition int

const (
	Clear WeatherCondition = iota // Ключевое слово iota присваивает каждой константе числовое значение по порядку (0, 1, 2, 3 и т.д.)
	Rain
	HeavyRain
	Snow
)

type WeatherData struct {
	Condition WeatherCondition
	WindSpeed int
}

func GetWeatherMultiplier(weather WeatherData) float64 {
	k := 1.0
	if weather.WindSpeed > 15 {
		k += 0.1
	}
	switch weather.Condition {
	case Clear:
		return k
	case Rain:
		return k + 0.125
	case HeavyRain:
		return k + 0.2
	case Snow:
		return k + 0.15
	}
	return k
}
