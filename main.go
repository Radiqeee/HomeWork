package main

import "fmt"

func main() {
	const (
		UsdToEur = 0.85
		UsdToRub = 95.00
		EurToRub = UsdToRub / UsdToEur
	)

	fmt.Println(EurToRub)
	input()
}

func input () {
    var sum int
    fmt.Print("Введите сумму: ")
    fmt.Scan(&sum)
    fmt.Println("Вы ввели сумму:", sum)
}

func calculate (sum int, originalCurrency, targetCurrency string) {
	
}
