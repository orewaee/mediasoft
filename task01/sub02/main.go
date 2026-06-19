package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Employee struct {
	Name     string
	Age      int
	Position string
	Salary   int
}

const maxEmployees = 512

var (
	employees [maxEmployees]*Employee
	count     int
	reader    = bufio.NewReader(os.Stdin)
)

const commands = `
1 - Добавить нового сотрудника
2 - Удалить сотрудника
3 - Вывести список сотрудников
4 - Выйти из программы
> `

func main() {
	for {
		fmt.Print(commands)
		cmd := readInt()

		switch cmd {
		case 1:
			addEmployee()
		case 2:
			removeEmployee()
		case 3:
			printEmployees()
		case 4:
			fmt.Println("Выход.")
			return
		default:
			fmt.Println("Неизвестная команда.")
		}
	}
}

func addEmployee() {
	if count >= maxEmployees {
		fmt.Println("Достигнут лимит сотрудников (512).")
		return
	}

	fmt.Print("Имя: ")
	name := readLine()

	fmt.Print("Возраст: ")
	age := readInt()

	fmt.Print("Позиция: ")
	position := readLine()

	fmt.Print("Зарплата: ")
	salary := readInt()

	employees[count] = &Employee{
		Name:     name,
		Age:      age,
		Position: position,
		Salary:   salary,
	}

	count++

	fmt.Println("Сотрудник добавлен.")
}

func removeEmployee() {
	if count == 0 {
		fmt.Println("Список сотрудников пуст.")
		return
	}

	printEmployees()
	fmt.Print("Введите номер сотрудника для удаления: ")
	idx := readInt() - 1

	if idx < 0 || idx >= count {
		fmt.Println("Неверный номер.")
		return
	}

	for i := idx; i < count-1; i++ {
		employees[i] = employees[i+1]
	}

	employees[count-1] = nil
	count--

	fmt.Println("Сотрудник удалён.")
}

func printEmployees() {
	if count == 0 {
		fmt.Println("Список сотрудников пуст.")
		return
	}

	fmt.Println()
	fmt.Println(padRunes("№", 4) +
		padRunes("Имя", 17) +
		padRunes("Воз", 6) +
		padRunes("Позиция", 17) +
		"Зарплата")

	for i := 0; i < count; i++ {
		e := employees[i]
		row := padRunes(strconv.Itoa(i+1), 4) +
			padRunes(e.Name, 17) +
			padRunes(strconv.Itoa(e.Age), 6) +
			padRunes(e.Position, 17) +
			strconv.Itoa(e.Salary)

		fmt.Println(row)
	}

	fmt.Println()
}

func padRunes(s string, width int) string {
	n := utf8.RuneCountInString(s)
	if n >= width {
		return s + " "
	}

	return s + strings.Repeat(" ", width-n)
}

func readLine() string {
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func readInt() int {
	line := readLine()
	n, err := strconv.Atoi(line)
	if err != nil {
		return 0
	}

	return n
}
