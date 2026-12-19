// В этом файле находятся программы для работы со временем. Это таймер и секундамер.
// TODO: пофиксить баги секундамера (не срочно)

package main

import (
	"fmt"
	"log"
	"strings"
	"time"
)

// Общие переменные и типы данных
type puplick_timer struct {
	err     error
	confirm uint8
}

var pt = puplick_timer{}

func timer_inputs() {
	var TimeSeconds uint64
	pt.err = nil

	for {
		fmt.Println("Таймер (классический)")
		fmt.Printf("Укажите время (секунды): ")
		_, pt.err = fmt.Scanf("%d", &TimeSeconds)
		if pt.err != nil {
			fmt.Printf("ОШИБКА: %v\n", pt.err)
			defer log.Println("Выход из фукции по причине ошибки...")
			break
		}
		fmt.Println(timer_count(TimeSeconds))

		fmt.Printf("Вы хотите повторить (1 / 0): ")
		_, pt.err = fmt.Scanf("%d", &pt.confirm)
		if pt.err != nil {
			fmt.Printf("Ошибка: %v\nВыход...\n", pt.err)
			defer log.Println("Выход из фукции по причине ошибки...")
			break
		} else if pt.confirm == 1 {
			continue
		} else {
			defer log.Println("Функция завершена по решению пользователя")
			break
		}
	}
}

func timer_count(TimeSeconds uint64) string {
	for ; TimeSeconds != 0; TimeSeconds-- {
		fmt.Printf("Осталось: %d\n", TimeSeconds)
		time.Sleep(1 * time.Second)
	}
	return "Время вышло!"
}

func stopwatch() {
	for {
		fmt.Println("Секундамер (классический)")
		var text, IsGetHelp, user_continue string
		var help_info = []string{
			"ПОМОЩЬ ПО СЕКУНДОМЕРУ",
			"В данном секундамере нет функций, которые могут перехватить вывод.",
			"Поэтому было принято решение сделать, так, чтобы секундамер каждую",
			"секунду позволял продолжить на enter. Чтобы секундомер сам считал",
			"положите на enter тяжелый груз вот так:",
			"  =========",
			"  |  KG   |",
			"  =========",
			"	  | |	",
			" ============",
			" |  enter   |",
			" ============",
			"Если вам надо выйти из секундомера, нажмите любую другую клавишу",
		}
		fmt.Printf("Нажмите \"h\", чтобы получить подсказку: ")
		fmt.Scanf("%s", &IsGetHelp)
		strings.ToLower(IsGetHelp)
		switch IsGetHelp {
		case "h":
			for _, text = range help_info {
				fmt.Println(text)
			}
		}
		// Подсчёт
		for t := 0; user_continue == ""; t++ {
			fmt.Printf("Прошло: %d\n", t)
			time.Sleep(1 * time.Second)
			fmt.Scanf("%s", &user_continue)
			if user_continue == "" {
				log.Println(user_continue)
				continue
			} else {
				log.Println(user_continue)
				break
			}

		}
		fmt.Println("Остановка счета")
		fmt.Printf("Вы хотите продолжить ? (1 / 0): ")
		_, pt.err = fmt.Scanf("%d", &pt.confirm)
		if pt.err != nil {
			fmt.Printf("Произошла ошибка: %v", pt.err)
			defer log.Println("Выход из функции по причине ошибки")
			break
		} else if pt.confirm == 1 {
			continue
		} else {
			defer log.Println("Выход из функции по решению пользователя")
			break
		}
	}
}

func time_now() {
	fmt.Println(time.Now())
}
