/*
В данном файле нахоядятся функции (программы), которые взаимодействуют с реальной операционной системой. Это может быть как
простая команда, вроде clear, так и более серьозные проекты, вроде запуска бинарных файлов, катомных терминалов и пр.
*/
package main

import (
	"log"
	"os"
	"os/exec"
)

type Publick_OS_Vars struct {
	err            error
	confirm_string string
	confirm_int    int64
	command        *exec.Cmd
}

var POSV Publick_OS_Vars = Publick_OS_Vars{}

func clear() {
	// Функция по хорошему НИЧЕГО не должна выводить пользователю, ведь это противоречит ЕЕ философии.
	POSV.command = exec.Command("clear")
	POSV.command.Stderr = os.Stderr
	POSV.command.Stdin = os.Stdin
	POSV.command.Stdout = os.Stdout

	POSV.err = POSV.command.Run()
	if POSV.err != nil {
		log.Printf("Очистка не выполнена успешно. Код ошибки: %v\n", err)
	}
}
