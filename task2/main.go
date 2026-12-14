package main

import (
	"fmt"
	"slices"
)

type Money int

func (m Money) String() string {
	sign := ""
	val := int(m)
	if val < 0 {
		sign = "-"
		val = -val
	}

	if val == 0 {
		return "0 KZT"
	}

	var groups []string
	for val > 0 {
		if val >= 1000 {
			groups = append(groups, fmt.Sprintf("%03d", val%1000))
		} else {
			groups = append(groups, fmt.Sprintf("%d", val%1000))
		}
		val /= 1000
	}

	res := sign
	for i := len(groups) - 1; i >= 0; i-- {
		if i < len(groups)-1 {
			res += " "
		}
		res += groups[i]
	}
	return res + " KZT"
}

const maxBooks = 3
const finePerDay Money = 100

type Account struct {
	Name     string
	Borrowed []int
	Fines    Money
}

func (a *Account) Borrow(id int) error {
	if a.Fines > 0 {
		return fmt.Errorf("%s has unpaid fines of %s", a.Name, a.Fines)
	}
	if len(a.Borrowed) >= maxBooks {
		return fmt.Errorf("%s has reached the limit of %d books", a.Name, maxBooks)
	}
	if slices.Contains(a.Borrowed, id) {
		return fmt.Errorf("book %d is already borrowed by %s", id, a.Name)
	}

	a.Borrowed = append(a.Borrowed, id)
	return nil
}

func (a *Account) Return(id, daysLate int) error {
	idx := slices.Index(a.Borrowed, id)
	if idx == -1 {
		return fmt.Errorf("%s has not borrowed book %d", a.Name, id)
	}

	a.Borrowed = slices.Delete(a.Borrowed, idx, idx+1)
	if daysLate > 0 {
		a.Fines += Money(daysLate) * finePerDay
	}
	return nil
}

func (a *Account) Pay(amount Money) (change Money, err error) {
	if amount <= 0 {
		return 0, fmt.Errorf("payment amount must be positive")
	}
	if amount >= a.Fines {
		change = amount - a.Fines
		a.Fines = 0
		return change, nil
	}
	a.Fines -= amount
	return 0, nil
}

func (a Account) String() string {
	return fmt.Sprintf("%s: %d book(s) %v, fines %s", a.Name, len(a.Borrowed), a.Borrowed, a.Fines)
}

func main() {
	fmt.Printf("%s | %s | %s | %s\n", Money(1250000), Money(-500), Money(0), Money(999))

	acc := Account{Name: "Aruzhan"}

	ids := []int{101, 205, 101, 310, 412}
	for _, id := range ids {
		if err := acc.Borrow(id); err != nil {
			fmt.Println("error:", err)
		}
	}
	fmt.Println(acc)

	if err := acc.Return(205, 4); err != nil {
		fmt.Println("error:", err)
	}
	if err := acc.Return(999, 0); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println(acc)

	if err := acc.Borrow(500); err != nil {
		fmt.Println("error:", err)
	}

	change, err := acc.Pay(300)
	fmt.Printf("paid %s, change: %s %v\n", Money(300), change, err)

	change, err = acc.Pay(1000)
	fmt.Printf("paid %s, change: %s %v\n", Money(1000), change, err)

	if err := acc.Borrow(500); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println(acc)
}
