package main

import (
	"fmt"
	"homeworkitog2/daysteps"
	"homeworkitog2/spentcalories"
	"time"
)

func main() {
	fmt.Println("=== Тест DayActionInfo ===")
	result := daysteps.DayActionInfo("792,0h30m", 70.0, 1.75)
	fmt.Println(result)

	fmt.Println("\n=== Тест TrainingInfo ===")
	info, err := spentcalories.TrainingInfo("5000,Бег,0h30m", 70.0, 1.75)
	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println(info)
	}

	fmt.Println("\n=== Тест WalkingSpentCalories ===")
	calories, err := spentcalories.WalkingSpentCalories(5000, 70.0, 1.75, 30*time.Minute)
	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Printf("Сожжено калорий при ходьбе: %.2f\n", calories)
	}

	fmt.Println("\n=== Тест RunningSpentCalories ===")
	calories, err = spentcalories.RunningSpentCalories(5000, 70.0, 1.75, 30*time.Minute)
	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Printf("Сожжено калорий при беге: %.2f\n", calories)
	}
}
