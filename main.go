package main

import "fmt"

func main() {
	const (
		UsdToEur = 0.85
		UsdToRub = 95.00
		EurToRub = UsdToRub / UsdToEur
	)

	fmt.Println(EurToRub)
}