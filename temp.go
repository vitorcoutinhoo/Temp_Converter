package main

import "fmt"

type Temp struct {
	F float64
	C float64
	K float64
}

func main() {
	var temp float64
	fmt.Print("Digite um valor: ") // C por default
	fmt.Scan(&temp)

	x := Temp{F: temp*9/5 + 32, C: temp, K: temp + 273.15}
	fmt.Printf("\nCelsius: %.2f\nFahrenheit: %.2f\nKelvin: %.2f\n", x.C, x.F, x.K)
}
