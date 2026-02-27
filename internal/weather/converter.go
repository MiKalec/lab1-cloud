package weather

// ConvertCelsiusToAll converts temperature from Celsius to Fahrenheit and Kelvin.
// F = C * 1.8 + 32
// K = C + 273
func ConvertCelsiusToAll(celsius float64) (fahrenheit, kelvin float64) {
	fahrenheit = celsius*1.8 + 32
	kelvin = celsius + 273
	return fahrenheit, kelvin
}
