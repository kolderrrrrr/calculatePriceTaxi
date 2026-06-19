package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

type User struct {
	ID   int
	Name string
	Age  int
}

func addUser(users map[int]User, user User) error {
	user, ok := users[user.ID]
	if !ok {
		return errors.New("Пользователь с таким ID уже существует")
	}
	users[user.ID] = user
	return nil
}
func findUserByID(users map[int]User, id int) (User, error) {
	user, ok := users[id]
	if !ok {
		return User{}, errors.New("Пользователя с таким ID не существует")
	}

	return user, nil
}
func updateUserByID(users map[int]User, id int, newName string, newAge int) error {
	user, ok := users[id]
	if !ok {
		return errors.New("Пользователя с таким ID не существует")
	}
	user.Name = newName
	user.Age = newAge
	users[id] = user

	return nil
}
func deleteUserByID(users map[int]User, id int) error {
	_, ok := users[id]
	if !ok {
		return errors.New("Пользователя с таким ID не существует")
	}

	delete(users, id)
	return nil

}

func printMenu() {
	greeting := `Привет ты в консоли. вот список того, что ты можешь сделать: 
	1. Add user
	2. Find user
	3. Update user
	4. Delete user
	5. List users
	0. Exit`

	fmt.Println(greeting)

	fmt.Println("Введи номер задачи: ")
}
func handleAddUser(scanner *bufio.Scanner, users map[int]User) {
	fmt.Println("Введите ID, имя и возраст пользователя через пробел(для отмены нажмите 0): ")
	for scanner.Scan() {

		input := scanner.Text()
		var id int
		var name string
		var age int
		n, err := fmt.Sscanf(input, "%d %s %d", &id, &name, &age)
		if err != nil || n != 3 {
			fmt.Println("Неверный формат ввода. Попробуйте снова.")
			fmt.Println("Введите ID, имя и возраст пользователя через пробел(для отмены нажмите 0): ")
			continue
		}
		err = addUser(users, User{ID: id, Name: name, Age: age})
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("Пользователь добавлен.")
			return
		}
	}
}
func handleFindUser(scanner *bufio.Scanner, users map[int]User) {
	fmt.Println("Введите ID пользователя для поиска: ")
	for scanner.Scan() {

		input := scanner.Text()
		var id int
		n, err := fmt.Sscanf(input, "%d", &id)
		if err != nil || n != 1 {
			fmt.Println("Неверный формат ввода. Попробуйте снова.")
			fmt.Println("Введите ID пользователя для поиска: ")
			continue
		}
		user, err := findUserByID(users, id)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println(user)
			return
		}
	}
}
func handleUpdateUser(scanner *bufio.Scanner, users map[int]User) {
	fmt.Println("Введите ID пользователя для обновления, новое имя и новый возраст через пробел: ")
	for scanner.Scan() {
		input := scanner.Text()
		var id int
		var newName string
		var newAge int
		n, err := fmt.Sscanf(input, "%d %s %d", &id, &newName, &newAge)
		if err != nil || n != 3 {
			fmt.Println("Неверный формат ввода. Попробуйте снова.")
			fmt.Println("Введите ID пользователя для обновления, новое имя и новый возраст через пробел: ")
			continue
		}
		err = updateUserByID(users, id, newName, newAge)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("Пользователь обновлен.")
			return
		}
	}
}
func handleDeleteUser(scanner *bufio.Scanner, users map[int]User) {
	fmt.Println("Введите ID пользователя для удаления: ")
	for scanner.Scan() {
		input := scanner.Text()
		var id int
		n, err := fmt.Sscanf(input, "%d", &id)
		if err != nil || n != 1 {
			fmt.Println("Неверный формат ввода. Попробуйте снова.")
			fmt.Println("Введите ID пользователя для удаления: ")
			continue
		}
		err = deleteUserByID(users, id)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("Пользователь удален.")
			return
		}
	}
}
func listUsers(users map[int]User) {
	fmt.Println("Список пользователей:")
	for _, user := range users {
		fmt.Println(user)
	}
}

func main() {

	users := map[int]User{}

	scanner := bufio.NewScanner(os.Stdin)

	printMenu()

	for scanner.Scan() {
		line := scanner.Text()
		switch line {
		case "1":
			handleAddUser(scanner, users)
		case "2":
			handleFindUser(scanner, users)
		case "3":
			handleUpdateUser(scanner, users)
		case "4":
			handleDeleteUser(scanner, users)
		case "5":
			listUsers(users)
		case "0":
			fmt.Println("Выход из программы.")
			return
		default:
			fmt.Println("not found this task, try again")
		}
		fmt.Println("Введи номер задачи: ")
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "reading standard input:", err)
	}

}
