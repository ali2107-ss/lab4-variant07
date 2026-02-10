// Package fueltrip - расчет бюджета для поездки по Казахстану.
package fueltrip

import "fmt"

// CalculateBudget считает бюджет поездки.
// Входные: количество дней, стоимость одного дня в тенге.
// Возвращает: общий бюджет или ошибку.
func CalculateBudget(days int, costPerDay float64) (float64, error) {
	if days <= 0 {
		return 0, fmt.Errorf("дни должны быть больше нуля: %d", days)
	}
	if costPerDay <= 0 {
		return 0, fmt.Errorf("стоимость дня должна быть положительной: %.2f тг", costPerDay)
	}

	budget := float64(days) * costPerDay
	return budget, nil
}

// AddExtra добавляет резерв денег через указатель.
// Входные: указатель на бюджет, процент резерва (0-100).
// Меняет значение через указатель, возвращает ошибку если данные неправильные.
func AddExtra(budget *float64, percent float64) error {
	if budget == nil {
		return fmt.Errorf("указатель не может быть nil")
	}
	if percent < 0 || percent > 100 {
		return fmt.Errorf("процент должен быть 0-100: %.1f", percent)
	}

	extra := *budget * (percent / 100)
	*budget = *budget + extra
	return nil
}

// FormatBudget форматирует бюджет в красивую строку.
// Входные: название города, сумма в тенге.
// Возвращает: отформатированную строку или ошибку.
func FormatBudget(city string, budget float64) (string, error) {
	if city == "" {
		return "", fmt.Errorf("город не может быть пустым")
	}
	if budget < 0 {
		return "", fmt.Errorf("бюджет не может быть отрицательным: %.2f", budget)
	}

	text := fmt.Sprintf("Город: %s | Бюджет: %.0f тг", city, budget)
	return text, nil
}
