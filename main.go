package main

import (
	"fmt"
)

type User struct {
	ID      string
	Name    string
	Balance float64
}

type Transaction struct {
	FromID string
	ToID   string
	Amount float64
}

type PaymentSystem struct {
	Users            map[string]*User
	TransactionQueue []Transaction
}

func (ps *PaymentSystem) AddUser(u *User) {
	if u == nil {
		return
	}
	ps.Users[u.ID] = u
}

func (ps *PaymentSystem) AddTransaction(tx Transaction) {
	ps.TransactionQueue = append(ps.TransactionQueue, tx)
}

func (u *User) Deposit(amount float64) {
	u.Balance += amount
}

func (u *User) Withdraw(amount float64) error {
	if u.Balance >= amount {
		u.Balance -= amount
		return nil
	}
	return fmt.Errorf("user doesn't have enough money")
}

func (ps *PaymentSystem) ProcessingTransactions(tx Transaction) error {
	toUser, ok := ps.Users[tx.ToID]
	if !ok {
		return fmt.Errorf("user ToID not found")
	}

	fromUser, ok := ps.Users[tx.FromID]
	if !ok {
		return fmt.Errorf("user FromID not found")
	}

	err := fromUser.Withdraw(tx.Amount)
	if err != nil {
		return err
	}

	toUser.Deposit(tx.Amount)
	return nil
}

func main() {
	ps := &PaymentSystem{Users: make(map[string]*User)}

	fmt.Println("Создаю UserID: 1 с балансом 1000")
	fmt.Println("Создаю UserID: 2 с балансом 500")

	user1 := &User{ID: "1", Name: "user1", Balance: 1000}
	user2 := &User{ID: "2", Name: "user2", Balance: 500}

	fmt.Println(*user1)
	fmt.Println(*user2)

	ps.AddUser(user1)
	ps.AddUser(user2)

	fmt.Println("Перевожу с UserID: 1 на UserID: 2 сумму в размере 200")
	fmt.Println("Перевожу с UserID: 2 на UserID: 1 сумму в размере 50")

	ps.AddTransaction(Transaction{FromID: "1", ToID: "2", Amount: 200})
	ps.AddTransaction(Transaction{FromID: "2", ToID: "1", Amount: 50})
	ps.AddTransaction(Transaction{FromID: "1", ToID: "2", Amount: 5000})

	fmt.Println(*user1)
	fmt.Println(*user2)

	for _, tx := range ps.TransactionQueue {
		err := ps.ProcessingTransactions(tx)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println("Транзакция прошла успешно")
	}

	fmt.Println("Итого")
	fmt.Println("У первого пользователя должно получиться 850")
	fmt.Println("У второго пользователя должно получиться 650")

	fmt.Println(*user1)
	fmt.Println(*user2)
}
