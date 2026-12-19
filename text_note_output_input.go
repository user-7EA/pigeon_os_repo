package main

import (
	"fmt"
)

type publick_notes struct {
	note        []string
	err         error
	line_number int64
}

var pn publick_notes = publick_notes{}

func notepad_input() {
	pn.line_number = 1
	var line_content string
	fmt.Println("БЛОКНОТ (запись)")
	fmt.Println("Введите \"*stop\" для выхода, пока ранее записанные строки можно стереть только перезагрузской симулятора")
	for {
		fmt.Printf("%d |", pn.line_number)
		fmt.Scanln(&line_content)
		if line_content == "*stop" {
			fmt.Printf("Вы записали [%d] строк текста и [%d символов]\n", pn.line_number, len(pn.note))
			break
		} else {
			pn.note = append(pn.note, line_content)
			pn.line_number++
		}
	}
}

func notepad_output() {
	pn.line_number = 1
	var text string

	for _, text = range pn.note {
		fmt.Printf("%d | %s\n", pn.line_number, text)
		pn.line_number++
	}
}
