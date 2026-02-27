package weather

func ConvertCelsiusToAll(celsius float64) (fahrenheit, kelvin float64) {
	fahrenheit = celsius*1.8 + 32
	kelvin = celsius + 273
	return fahrenheit, kelvin
}
