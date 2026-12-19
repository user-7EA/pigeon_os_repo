// Чтобы правильно Откомпилировать файл, перенесите все файлы в одну папку и через терминал, выполните
// Команду: go run main.go calculators.go timers.go text_note_output_input.go help.go comand_to_sys.go
// Для компиляции в бинарный файл: go build main.go calculators.go timers.go text_note_output_input.go help.go comand_to_sys.go

package main

import (
	"fmt"
	"log"
	"strings"
	"time"
)

// Общие переменные.
const (
	name     string = "user"
	password uint64 = 1234
)

var err error

// Система авторизации.
func main() {
	var (
		user_name    string
		user_pasword uint64
	)
	// time slep используется, чтобы создать эффект сложной загрузки.
	log.Printf("[START]: Начинается запуск симулятора.\n")
	time.Sleep(500 * time.Millisecond)
	log.Printf("[DRIVERS]: Проверка инициализации драйверов системы.\n")
	time.Sleep(500 * time.Millisecond)
	log.Printf("[GENERAL VARS]: Проверка переменных >>>\n")
	time.Sleep(500 * time.Millisecond)
	log.Printf("\t[VAR 1]: name = {name}, type of data = %T , info = %v\n", name, name)
	time.Sleep(500 * time.Millisecond)
	log.Printf("\t[VAR 1]: name = {password}, type of data = %T , info = %v\n", password, password)

	for {
		fmt.Printf("Имя: ")
		fmt.Scanf("%s", &user_name)
		strings.ToLower(user_name)

		fmt.Printf("Код: ")
		_, err = fmt.Scanln(&user_pasword)

		if err != nil {
			fmt.Printf("Ошибка: %e\n", err)

		} else if user_name == name && user_pasword == password {
			break
		} else {
			fmt.Println("Неверное имя пользователя или пароль.")
			fmt.Printf("Password: %d , Name: %s\n", user_pasword, user_name)
		}
	}
	Shell_Simulator()

}

// Основной терминал.
/*
Набор программ {
	1. Калькуляторы (простой, степеней, кв. корней)
}
*/

func Shell_Simulator() {
	var user_command string
	for {
		fmt.Printf("%s# ", name)
		fmt.Scanf("%s", &user_command)
		strings.ToLower(user_command)
		switch user_command { // Программы калькулятора (начало)
		case "calculator-simple":
			calculator_simple()
			break
		case "calculator-square":
			calculating_square()
			break
		case "calculator-pow":
			calculating_Pow()
			break
		case "calculator-cos":
			calculator_cos()
			break
		case "calculator-sin":
			calculator_sin()
			break
		case "calculator-ctg":
			calculator_ctg()
			break
		case "calculator-tan":
			calculator_tan()
			break // Программы калькулятора (конец)
		case "timer": // Программы таймера (начало)
			timer_inputs()
		case "stopwatch":
			stopwatch()
		case "time-now":
			time_now()
			// Программы таймера (конец)
			// Программы блокноты (начало)
		case "notepad-input":
			notepad_input()
		case "notepad-output":
			notepad_output()
			// Программы блокноты (конец)
			// Программы системных команд (начало)
		case "clear":
			clear()
			// Программы системных команд (начало)
			// Программа помощь (1 программа)
		}
	}
}
