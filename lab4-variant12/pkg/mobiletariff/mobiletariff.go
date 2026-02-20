// Package mobiletariff предоставляет функции для расчёта стоимости
// мобильных услуг, применения скидок и формирования форматированного
// отчёта по тарифу.
// Пакет включает обработку ошибок, работу с указателями и форматирование вывода.
package mobiletariff

import "fmt"

// CallCost рассчитывает общую стоимость голосовых звонков
// на основе количества минут и цены за минуту.
// Возвращает ошибку, если входные значения отрицательные.
func CallCost(minutes float64, pricePerMin float64) (float64, error) {
	if minutes < 0 {
		return 0, fmt.Errorf("количество минут не может быть отрицательным: %.2f", minutes)
	}
	if pricePerMin < 0 {
		return 0, fmt.Errorf("цена за минуту не может быть отрицательной: %.2f", pricePerMin)
	}
	return minutes * pricePerMin, nil
}

// InternetCost рассчитывает общую стоимость интернет-трафика
// на основе объёма в гигабайтах и цены за гигабайт.
// Возвращает ошибку, если входные значения отрицательные.
func InternetCost(gb float64, pricePerGb float64) (float64, error) {
	if gb < 0 {
		return 0, fmt.Errorf("объём интернета (ГБ) не может быть отрицательным: %.2f", gb)
	}
	if pricePerGb < 0 {
		return 0, fmt.Errorf("цена за гигабайт не может быть отрицательной: %.2f", pricePerGb)
	}
	return gb * pricePerGb, nil
}

// ApplyPackageDiscount применяет процентную скидку к общей сумме,
// переданной через указатель.
// Процент скидки должен быть в диапазоне от 0 до 100 включительно.
// Возвращает ошибку, если указатель nil или процент вне допустимого диапазона.
func ApplyPackageDiscount(total *float64, percent float64) error {
	if total == nil {
		return fmt.Errorf("указатель на сумму не может быть nil")
	}
	if percent < 0 || percent > 100 {
		return fmt.Errorf("процент скидки должен быть от 0 до 100, получено: %.2f", percent)
	}

	discount := (*total * percent) / 100
	*total -= discount
	return nil
}

// FormatTariffReport формирует отформатированную строку отчёта,
// содержащую информацию о пользователе, стоимости звонков,
// стоимости интернета и итоговой сумме.
// Возвращает ошибку, если имя пользователя пустое.
func FormatTariffReport(user string, calls float64, internet float64, total float64) (string, error) {
	if user == "" {
		return "", fmt.Errorf("имя пользователя не может быть пустым")
	}

	report := fmt.Sprintf("============= Отчёт по тарифу =============\n"+
		"Пользователь:  %s\n"+
		"Стоимость звонков:    %8.2f\n"+
		"Стоимость интернета:  %8.2f\n"+
		"--------------------------------------------\n"+
		"Итоговая сумма:       %8.2f\n"+
		"============================================",
		user, calls, internet, total)

	return report, nil
}
