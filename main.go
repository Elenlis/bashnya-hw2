package main

import "fmt"

func main() {
	fmt.Print("Введите целое число: ")
	var num int
	fmt.Scan(&num)

	if num >= 12307 {
		fmt.Printf("Число %d не обрабатывается.\n", num)
		return
	}

	for num < 12307 {
		if num < 0 {
			num = -num
		} else if num%9 == 0 {
			num = num*13 + 1
			continue
		} else if num%7 == 0 {
			num = num * 39
		} else {
			num = (num + 2) * 3
		}

		if num%13 == 0 && num%9 == 0 {
			fmt.Println("service error")
			return
		}
		num += 1
	}

	fmt.Printf("Итоговое значение: %d\n", num)
}
