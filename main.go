package main

import (
	"errors"
	"fmt"
	"sync"
)

type User struct {
	ID      string
	Name    string
	Balance float64
	mu      sync.Mutex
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

func (u *User) Deposit(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if amount <= 0 {
		return errors.New("invalid amount")
	}
	u.Balance += amount
	return nil
}

func (u *User) Withdraw(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if amount <= 0 {
		return errors.New("invalid amount")
	} else if u.Balance >= amount {
		u.Balance -= amount
		return nil
	}
	return errors.New("user doesn't have enough money")
}

func (ps *PaymentSystem) ProcessingTransactions(tx Transaction) error {
	toUser, ok := ps.Users[tx.ToID]
	if !ok {
		return errors.New("user ToID not found")
	}

	fromUser, ok := ps.Users[tx.FromID]
	if !ok {
		return errors.New("user FromID not found")
	}

	err := fromUser.Withdraw(tx.Amount)
	if err != nil {
		return err
	}

	return toUser.Deposit(tx.Amount)
}

func (ps *PaymentSystem) Worker(ch <-chan Transaction, wg *sync.WaitGroup) {
	defer wg.Done()
	for tx := range ch {
		err := ps.ProcessingTransactions(tx)

		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println("Транзакция прошла успешно")
	}
}

func main() {
	ps := &PaymentSystem{Users: make(map[string]*User)}

	fmt.Println("Создаю UserID: 1 с балансом 1000")
	fmt.Println("Создаю UserID: 2 с балансом 500")

	user1 := &User{ID: "1", Name: "user1", Balance: 1000}
	user2 := &User{ID: "2", Name: "user2", Balance: 500}

	fmt.Println(user1)
	fmt.Println(user2)

	ps.AddUser(user1)
	ps.AddUser(user2)

	fmt.Println("Перевожу с UserID: 1 на UserID: 2 сумму в размере 200")
	fmt.Println("Перевожу с UserID: 2 на UserID: 1 сумму в размере 50")
	fmt.Println("Пробую перевести с UserID: 1 на UserID: 2 сумму в размере 5000")
	fmt.Println("Пробую перевести с UserID: 1 на UserID: 2 сумму в размере -400")

	ps.AddTransaction(Transaction{FromID: "1", ToID: "2", Amount: 200})
	ps.AddTransaction(Transaction{FromID: "2", ToID: "1", Amount: 50})
	ps.AddTransaction(Transaction{FromID: "1", ToID: "2", Amount: 5000})
	ps.AddTransaction(Transaction{FromID: "1", ToID: "2", Amount: -400})

	ch := make(chan Transaction, len(ps.TransactionQueue))

	var wg sync.WaitGroup

	for range 3 {
		wg.Add(1)
		go ps.Worker(ch, &wg)
	}

	for _, tx := range ps.TransactionQueue {
		ch <- tx
	}

	close(ch)
	wg.Wait()

	fmt.Println("Итого")
	fmt.Printf("У первого пользователя должно получиться 850, а получилось %f\n", ps.Users["1"].Balance)
	fmt.Printf("У второго пользователя должно получиться 650, а получилось %f\n", ps.Users["2"].Balance)
}
