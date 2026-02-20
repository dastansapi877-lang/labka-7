package main

import (
	"fmt"
	"log"

	"github.com/fatih/color"
	"github.com/google/uuid"

	"github.com/dastansapi877-lang/labka-4.git/pkg/mobiletariff"
)

func main() {
	// Генерация уникального ID пользователя с помощью внешнего пакета github.com/google/uuid
	userID := uuid.New().String()

	color.Cyan("Обработка тарифа для пользователя с ID: %s", userID)

	// 1. Расчёт стоимости звонков
	callsCost, err := mobiletariff.CallCost(120.5, 2.5) // ≈ 301.25
	if err != nil {
		log.Fatalf("Ошибка CallCost: %v", err)
	}
	color.Green("Стоимость звонков рассчитана: %.2f", callsCost)

	// 2. Расчёт стоимости интернета
	internetCost, err := mobiletariff.InternetCost(15.4, 50.0) // 770.00
	if err != nil {
		log.Fatalf("Ошибка InternetCost: %v", err)
	}
	color.Green("Стоимость интернета рассчитана: %.2f", internetCost)

	// Демонстрация обработки ошибки (отрицательное значение)
	_, err = mobiletariff.InternetCost(-5.0, 50.0)
	if err != nil {
		color.Red("Ожидаемая ошибка получена: %v", err)
	}

	// 3. Применение скидки через указатель
	totalCost := callsCost + internetCost
	color.Yellow("Общая стоимость до скидки: %.3f", totalCost)

	err = mobiletariff.ApplyPackageDiscount(&totalCost, 10.0) // скидка 10%
	if err != nil {
		log.Fatalf("Ошибка ApplyPackageDiscount: %v", err)
	}
	color.Yellow("Общая стоимость после скидки 10%%: %.3f", totalCost)

	// 4. Формирование отчёта
	report, err := mobiletariff.FormatTariffReport(userID, callsCost, internetCost, totalCost)
	if err != nil {
		log.Fatalf("Ошибка FormatTariffReport: %v", err)
	}

	fmt.Printf("\n%s\n", report)
}
