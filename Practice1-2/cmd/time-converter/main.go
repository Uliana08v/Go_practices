package main

import "fmt"

func main() {
	var totalMinutes int
	fmt.Print("Введите количество минут: ")

	// Этот блок ввода дан готовым; вычисления добавьте самостоятельно.
	_, err := fmt.Scan(&totalMinutes)
	if err != nil {
		fmt.Println("Ошибка: нужно ввести целое число.")
		return
	}
	if totalMinutes < 0 {
		fmt.Println("Ошибка: количество минут не должно быть отрицательным.")
		return
	}

	const cnt_min = 60
	var hours int = totalMinutes / cnt_min
	var minutes int = totalMinutes % cnt_min

	// TODO: объявите константу — количество минут в одном часе.
	// TODO: вычислите полные часы и оставшиеся минуты.
	// TODO: выведите результаты в формате задания 3.
	fmt.Printf("Получено минут: %d.\nВычисления:\n", totalMinutes)
	fmt.Printf("%d / 60 = %d\n%d - %d * 60 = %d\n", totalMinutes, hours, totalMinutes, hours, minutes)
	fmt.Printf("Полных часов: %d\n", hours)
	fmt.Printf("Оставшихся минут: %d\n", minutes)
}
