// Это файл с различными видами калькулятора.
/*
Тут уже есть:
	1. Простой калькулятор (базовый калькулятор для выполнения сложения, вычитания, умножения, деления)
	2. Калькулятор квадратных корней.
	3. Калькулятор возведения в степень.
	4. Калькулятор синусов.
	5. Калькулятор косинусов.
	6. Калькулятор тангенсов.
	7. Калькулятор котангенсов.
*/

package main

import (
	"fmt"
	"log"
	"math"
)

var last_ans float64
var confirm uint8
var ans float64

func calculator_simple() {
	var (
		fist_number   float64
		operator      string
		second_number float64
	)

	for {
		fmt.Println("КАЛЬКУЛЯТОР (простой)")
		fmt.Printf("Первое число:")
		_, err = fmt.Scanf("%f", &fist_number)
		if err != nil {
			fmt.Println("Ошибка. Вероятно указан неверный тип данных.")
			log.Println("Точная ошибка:", err)
			break
		}

		fmt.Printf("Оператор (+ , - , * , /):")
		fmt.Scanf("%s", &operator)

		fmt.Printf("Второе число:")
		_, err = fmt.Scanf("%f", &second_number)
		if err != nil {
			fmt.Println("Ошибка. Вероятно указан неверный тип данных")
			log.Println("Точная ошибка:", err)
			break
		}

		ans = calculating_simple(fist_number, operator, second_number)
		if ans == 00110001 {
			fmt.Println("Делить на 0 нельзя!")
		} else if ans == 00110010 {
			fmt.Println("Неверный оператор!")
		} else {
			fmt.Printf("Ответ:%f\n", ans)
		}
		// Трюк с номерами должен работать, ведь нельзя получить, ответ начинающийся с нуля без запятой или точки.
		last_ans = ans
		fmt.Println("Нажмите 0 для выхода ,или 1 для продолжения.")

		fmt.Print("Ваш выбор: ")
		_, err = fmt.Scanf("%d", &confirm)
		if err != nil {
			fmt.Println("Произошла какая-то ошибка.")
			log.Print("Точная ошибка:", err)
			break
		} else if confirm == 1 {
			continue
		} else {
			break
		}

	}
}

func calculating_simple(fist_number float64, operator string, second_number float64) float64 {
	// Важные коды ошибок:
	// 00110001 - Ошибка деления на ноль.
	// 00110010 - Ошибка оператора (неверный оператор)
	var a, b float64
	a = fist_number
	b = second_number

	switch operator {
	case "+":
		return a + b
	case "-":
		return a - b
	case "*":
		return a * b
	case "/":
		if b == 0 {
			return 00110001 // Ошибка деления на ноль
		} else {
			return a / b
		}
	default:
		fmt.Printf("Оператора [%s] не существует!\n", operator)
		return 00110010 // Ошибка неверного оператора.
	}
}

func calculating_square() {
	for {
		var number float64
		var ans float64
		fmt.Println("КАЛЬКУЛЯТОР (квадратных корней).")

		fmt.Printf("Исходное число: ")
		_, err = fmt.Scanf("%f", &number)
		if err != nil {
			fmt.Printf("Ошибка: %v\n", err)
			fmt.Printf("Выход!\n")
			break
		} else if number < 0 {
			fmt.Println("Ошибка. Корень не может быть ниже нуля!")
			break
		} else {
			ans = math.Sqrt(number)
		}
		fmt.Printf("Ответ: %f\n", ans)

		fmt.Printf("Нажмите 1 для продолжения и 0 для выхода: ")
		_, err = fmt.Scanf("%d", &confirm)
		if err != nil {
			fmt.Printf("Ошибка: %v\n", err)
			break
		} else if confirm == 0 {
			break
		} else {
			continue
		}
	}
}

// math.Pow(x , y) = число x степени y
func calculating_Pow() {
	var x, y float64

	for {
		fmt.Println("КАЛЬКУЛЯТОР (степени)")

		fmt.Printf("Исходное число: ")
		_, err = fmt.Scanf("%f", &x)
		if err != nil {
			fmt.Printf("Ошибка. Произашёл сбой: %v\n", err)
			break
		}

		fmt.Printf("Степень, в которую надо возвести исходное число: ")
		_, err = fmt.Scanf("%f", &y)
		if err != nil {
			fmt.Printf("Произашёл сбой! Ошибка: %v\n", err)
			break
		}
		ans = math.Pow(x, y)
		fmt.Printf("Ответ:%f\n", ans)

		fmt.Printf("Нажмите 1, чтобы продолжить, или 0, чтобы выйти:")
		_, err = fmt.Scanf("%d", &confirm)

		if err != nil {
			fmt.Printf("Произошла ошибка:%v\n", err)
			break
		} else if confirm == 0 {
			break
		} else {
			continue
		}
	}

}

func calculator_cos() {
	for {
		var x float64
		fmt.Println("КАЛЬКУЛЯТОР (косинусы)")

		fmt.Printf("Угол косинуса: ")
		_, err = fmt.Scanf("%f", &x)
		if err != nil {
			fmt.Printf("Ошибка: %v\n", err)
			fmt.Printf("Выход...\n")
			break
		}

		ans = math.Cos(x)

		fmt.Printf("Ответ: косинус угла %f* = %f.\n", x, ans)

		fmt.Printf("Нажмите 0 для выхода / 1 для продолжения: ")
		_, err = fmt.Scanf("%d", &confirm)
		if err != nil {
			fmt.Printf("Ошибка: %v\n", err)
			fmt.Printf("Выход...\n")
		} else if confirm == 1 {
			continue
		} else {
			break
		}
	}
}

func calculator_sin() {
	for {
		var x float64
		fmt.Printf("КАЛЬКУЛЯТОР (синусов)\n")

		fmt.Printf("Укажите угол синуса: ")
		_, err = fmt.Scanf("%f", &x)
		if err != nil {
			fmt.Printf("Ошибка: %v\n", err)
			fmt.Printf("Выход из приложения...")
			break
		}
		ans = math.Sin(x)
		fmt.Printf("Синус угла [%f*] = %f.\n", x, ans)

		fmt.Printf("Вы хотите продолжить (1 / 0): ")
		_, err = fmt.Scanf("%d", &confirm)
		if err != nil {
			fmt.Printf("Ошибка: %v", err)
		} else if confirm == 1 {
			continue
		} else {
			break
		}
	}
}

func calculator_ctg() { // ctg это cotangens (котангенс)
	var x float64
	for {
		fmt.Printf("КАЛЬКУЛЯТОР (котангенсов)\n")

		fmt.Printf("Угол котангенса: ")
		_, err = fmt.Scanf("%f", &x)
		if err != nil {
			fmt.Printf("Ошибка:%v\n", err)
			fmt.Printf("Выход...\n")
			break
		}
		// Формула котангенса = 1 / tg (по правилам математики.)
		fmt.Printf("Котангенс угла [%f*] = %f.\n", x, 1/math.Tan(x))

		fmt.Printf("Вы хотите продолжить (1 / 0): ")
		_, err = fmt.Scanf("%d", &confirm)
		if err != nil {
			fmt.Printf("Ошибка: %v\n", err)
			fmt.Printf("Выход...")
			break
		} else if confirm == 1 {
			continue
		} else {
			break
		}
	}
}

func calculator_tan() {
	for {
		var x float64
		fmt.Printf("\tКАЛЬКУЛЯТОР (тангенсов)\n")

		fmt.Printf("Укажите угол тангенса: ")
		_, err = fmt.Scanf("%f", &x)
		if err != nil {
			fmt.Printf("Ошибка: %v\n", err)
			fmt.Print("Выход...\n")
			break
		}
		fmt.Printf("Ответ: тангенс угла [%f*] = %f.\n", x, math.Tan(x))
		fmt.Printf("Вы хотите продолжить (1 / 0): ")
		_, err = fmt.Scanf("%d", &confirm)
		if err != nil {
			fmt.Printf("Ошибка: %v\n", err)
			fmt.Printf("Выход...")
			break
		} else if confirm == 1 {
			continue
		} else {
			break
		}
	}
}
