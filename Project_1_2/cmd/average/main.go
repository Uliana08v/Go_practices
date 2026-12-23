package main

import "fmt"

func main() {
	a := 1
	b := 1
	c := 2
	var summ int = a + b + c
	mid := float64(summ) / 3

	fmt.Printf("Сумма: %d\n", summ)
	fmt.Printf("Среднее значение: %.2f", mid)
}
