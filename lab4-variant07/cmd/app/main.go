package main

import (
	"fmt"
	"lab4-variant07/pkg/fueltrip"

	"github.com/fatih/color"
)

func main() {
	fmt.Println()
	color.Cyan("=== Расчет бюджета поездки по Казахстану ===")
	fmt.Println()

	fmt.Println("1. Поездка в Астану:")
	days1 := 5
	costPerDay1 := 5000.0

	budget1, err := fueltrip.CalculateBudget(days1, costPerDay1)
	if err != nil {
		color.Red("Ошибка: %v", err)
		return
	}
	fmt.Printf("   Дней: %d\n", days1)
	fmt.Printf("   Стоимость в день: %.0f тг\n", costPerDay1)
	fmt.Printf("   Бюджет: %.0f тг\n", budget1)

	err = fueltrip.AddExtra(&budget1, 20.0)
	if err != nil {
		color.Red("Ошибка: %v", err)
		return
	}
	fmt.Printf("   С резервом (20%%): %.0f тг\n", budget1)

	report1, err := fueltrip.FormatBudget("Астана", budget1)
	if err != nil {
		color.Red("Ошибка: %v", err)
		return
	}
	color.Green(report1)
	fmt.Println()

	fmt.Println("2. Поездка в Атырау:")
	days2 := 3
	costPerDay2 := 4000.0

	budget2, err := fueltrip.CalculateBudget(days2, costPerDay2)
	if err != nil {
		color.Red("Ошибка: %v", err)
		return
	}
	fmt.Printf("   Дней: %d\n", days2)
	fmt.Printf("   Стоимость в день: %.0f тг\n", costPerDay2)
	fmt.Printf("   Бюджет: %.0f тг\n", budget2)

	err = fueltrip.AddExtra(&budget2, 15.0)
	if err != nil {
		color.Red("Ошибка: %v", err)
		return
	}
	fmt.Printf("   С резервом (15%%): %.0f тг\n", budget2)

	report2, err := fueltrip.FormatBudget("Атырау", budget2)
	if err != nil {
		color.Red("Ошибка: %v", err)
		return
	}
	color.Green(report2)
	fmt.Println()

	fmt.Println("Итого:")
	total := budget1 + budget2
	fmt.Printf("   Обе поездки: %.0f тг\n", total)
	fmt.Println()

	color.Yellow("=== Проверка обработки ошибок ===")
	fmt.Println()

	_, err = fueltrip.CalculateBudget(-5, 5000)
	if err != nil {
		fmt.Printf("✓ Ошибка 1: %v\n", err)
	}

	_, err = fueltrip.CalculateBudget(5, 0)
	if err != nil {
		fmt.Printf("✓ Ошибка 2: %v\n", err)
	}

	testBudget := 10000.0
	err = fueltrip.AddExtra(&testBudget, 150)
	if err != nil {
		fmt.Printf("✓ Ошибка 3: %v\n", err)
	}

	_, err = fueltrip.FormatBudget("", 50000)
	if err != nil {
		fmt.Printf("✓ Ошибка 4: %v\n", err)
	}

	fmt.Println()
	color.Cyan("Готово!")
}
