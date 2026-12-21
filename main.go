package main

import (
	"errors"
	"fmt"
)

type User struct {
	ID      string
	Name    string
	Balance float64
}

func (r *User) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("invalid amount")
	}
	r.Balance += amount
	return nil
}

func (r *User) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("invalid amount")
	} else if r.Balance >= amount {
		r.Balance -= amount
		return nil
	}
	return errors.New("не хватает денег")
}

func main() {
	user1 := &User{ID: "1", Name: "user1", Balance: 1000}
	user2 := &User{ID: "2", Name: "user2", Balance: 3000}

	err := user1.Deposit(2000)
	if err != nil {
		fmt.Printf("ошибка для %s: %v\n", user1.Name, err)
	}
	fmt.Println(*user1)

	err = user1.Withdraw(1000)
	if err != nil {
		fmt.Printf("ошибка для %s: %v\n", user1.Name, err)
	}
	fmt.Println(*user1)

	err = user2.Deposit(1000)
	if err != nil {
		fmt.Printf("ошибка для %s: %v\n", user1.Name, err)
	}
	fmt.Println(*user2)

	err = user2.Withdraw(5000)
	if err != nil {
		fmt.Printf("ошибка для %s: %v\n", user2.Name, err)
	}
	fmt.Println(*user2)

	err = user2.Withdraw(-2000)
	if err != nil {
		fmt.Printf("ошибка для %s: %v\n", user2.Name, err)
	}
	fmt.Println(*user2)

	fmt.Println(*user1)
	fmt.Println(*user2)
}
