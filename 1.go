package main

import "fmt"

// Первая задача
const MAX_SCORE = 100

func task1() {
	score := 95

    fmt.Printf("Твой результат: %d из %d\n", score, MAX_SCORE)
}

// Вторая задача
func task2() {
	colors := []string{"красный", "синий", "зелёный"} // Срез — это динамический массив.

    grades := map[string]int{
		"Павел": 5,
		"Анастасия": 4,
		"Микола": 5,
	} // map — это набор пар "ключ → значение"

	grades["Светик"] = 5 // Это я

	fmt.Printf("Цвета: %v\n", colors)
	fmt.Printf("Твоя оценка: %d\n", grades["Светик"])
}


// Задача третья
func task3() {

	grade := 5

	switch grade {
	case 5:
		fmt.Println("Отлично")
    case 4:
		fmt.Println("Хорошо")
	case 3:
		fmt.Println("Удовлетворительно")
	default:
		fmt.Println("Неудовлетворительно")			
	}
}


// Четвёртая задача
func task4() {
	for i := 1; i <= 10; i++ {
		if i % 2 == 0 {
			continue
		}
		fmt.Print(i, " ")
	}
	fmt.Println()
}


// Пятая задача
func isEven(n int) bool {
	return n % 2 == 0
}

func task5() {
	fmt.Println("7 чётное?", isEven(7)) 
    fmt.Println("8 чётное?", isEven(8)) 
}


// Шестая задача
type Book struct {
	Title string
	Author string
	Pages int
}

func (b Book) print() {
	fmt.Printf("Книга %v от %v", b.Title, b.Author)
	fmt.Println()
}

func task6() {
	myBook := Book{
		Title: "Книга",
		Author: "light",
		Pages: 999,
	}
	myBook.print()
}



// Вывод
func main() {
	task1()
	task2()
	task3()
	task4()
	task5()
	task6()
}
