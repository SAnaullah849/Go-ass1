package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/SAnaullah849/assignment1/bank"
	"github.com/SAnaullah849/assignment1/company"
	"github.com/SAnaullah849/assignment1/library"
	"github.com/SAnaullah849/assignment1/shapes"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n=== Assignment 1: Go Basics ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		choice, ok := readChoice(input)
		if !ok {
			return
		}

		switch choice {
		case 1:
			runLibrary(input)
		case 2:
			runShapes()
		case 3:
			runCompany(input)
		case 4:
			runBank(input)
		case 0:
			fmt.Println("Goodbye.")
			return
		default:
			fmt.Println("Please enter a number from 0 to 4.")
		}
	}
}

func readChoice(input *bufio.Scanner) (int, bool) {
	if !input.Scan() {
		return 0, false
	}
	choice, err := strconv.Atoi(strings.TrimSpace(input.Text()))
	if err != nil {
		fmt.Println("Please enter a number.")
		return -1, true
	}
	return choice, true
}

func runLibrary(input *bufio.Scanner) {
	librarySystem := library.NewLibrary()
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")
		fmt.Print("> ")

		choice, ok := readChoice(input)
		if !ok {
			return
		}

		switch choice {
		case 1:
			fmt.Print("ID: ")
			id := readLine(input)
			fmt.Print("Title: ")
			title := readLine(input)
			fmt.Print("Author: ")
			author := readLine(input)
			err := librarySystem.AddBook(library.Book{
				ID: id, Title: title, Author: author,
			})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case 2:
			fmt.Print("ID: ")
			err := librarySystem.BorrowBook(readLine(input))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case 3:
			fmt.Print("ID: ")
			err := librarySystem.ReturnBook(readLine(input))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case 4:
			available := librarySystem.ListAvailableBooks()
			if len(available) == 0 {
				fmt.Println("No available books.")
			} else {
				for _, book := range available {
					fmt.Printf("%s - %s by %s\n", book.ID, book.Title, book.Author)
				}
			}
		case 0:
			return
		default:
			fmt.Println("Please enter a number from 0 to 4.")
		}
	}
}

func runShapes() {
	shapeList := []shapes.Shape{
		shapes.Rectangle{Width: 3, Height: 4},
		shapes.Circle{Radius: 1},
		shapes.Square{Side: 2},
		shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	for _, shape := range shapeList {
		name := "Shape"
		switch shape.(type) {
		case shapes.Rectangle:
			name = "Rectangle"
		case shapes.Circle:
			name = "Circle"
		case shapes.Square:
			name = "Square"
		case shapes.Triangle:
			name = "Triangle"
		}
		fmt.Printf("%-10s area: %5.2f  perimeter: %5.2f\n",
			name, shape.Area(), shape.Perimeter())
	}
}

func runCompany(input *bufio.Scanner) {
	companySystem := company.NewCompany()
	for {
		fmt.Println("\n=== Company ===")
		fmt.Println("1. Add full-time employee")
		fmt.Println("2. Add part-time employee")
		fmt.Println("3. List employees")
		fmt.Println("0. Back")
		fmt.Print("> ")

		choice, ok := readChoice(input)
		if !ok {
			return
		}

		switch choice {
		case 1:
			id, ok := readUint64(input, "ID: ")
			if !ok {
				continue
			}
			fmt.Print("Name: ")
			name := readLine(input)
			fmt.Print("Monthly salary: ")
			salary, ok := readFloat64(input)
			if !ok {
				continue
			}
			err := companySystem.AddEmployee(id, company.FullTimeEmployee{
				ID: id, Name: name, MonthlySalary: salary,
			})
			printEmployeeError(err)
		case 2:
			id, ok := readUint64(input, "ID: ")
			if !ok {
				continue
			}
			fmt.Print("Name: ")
			name := readLine(input)
			fmt.Print("Hourly rate: ")
			rate, ok := readFloat64(input)
			if !ok {
				continue
			}
			fmt.Print("Hours worked: ")
			hours, ok := readFloat64(input)
			if !ok {
				continue
			}
			err := companySystem.AddEmployee(id, company.PartTimeEmployee{
				ID: id, Name: name, HourlyRate: rate, HoursWorked: hours,
			})
			printEmployeeError(err)
		case 3:
			companySystem.ListEmployees()
		case 0:
			return
		default:
			fmt.Println("Please enter a number from 0 to 3.")
		}
	}
}

func printEmployeeError(err error) {
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Employee added.")
	}
}

func runBank(input *bufio.Scanner) {
	account := bank.NewBankAccount("0001", "Account Holder", 0)
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("> ")

		choice, ok := readChoice(input)
		if !ok {
			return
		}

		switch choice {
		case 1:
			fmt.Print("Amount: ")
			amount, ok := readFloat64(input)
			if !ok {
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case 2:
			fmt.Print("Amount: ")
			amount, ok := readFloat64(input)
			if !ok {
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}
		case 3:
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case 4:
			history := account.Transactions()
			if len(history) == 0 {
				fmt.Println("No transactions.")
			} else {
				for _, transaction := range history {
					fmt.Printf("%s: %.2f, balance %.2f\n",
						transaction.Kind, transaction.Amount, transaction.BalanceAfter)
				}
			}
		case 0:
			return
		default:
			fmt.Println("Please enter a number from 0 to 4.")
		}
	}
}

func readLine(input *bufio.Scanner) string {
	if input.Scan() {
		return strings.TrimSpace(input.Text())
	}
	return ""
}

func readFloat64(input *bufio.Scanner) (float64, bool) {
	if !input.Scan() {
		return 0, false
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(input.Text()), 64)
	if err != nil {
		fmt.Println("Please enter a valid number.")
		return 0, false
	}
	return value, true
}

func readUint64(input *bufio.Scanner, prompt string) (uint64, bool) {
	fmt.Print(prompt)
	if !input.Scan() {
		return 0, false
	}
	value, err := strconv.ParseUint(strings.TrimSpace(input.Text()), 10, 64)
	if err != nil {
		fmt.Println("Please enter a valid employee ID.")
		return 0, false
	}
	return value, true
}
