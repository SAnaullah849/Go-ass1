# Assignment 1 - Go Basics

## Requirements

Go 1.20 or newer.

## Run

```powershell
cd "D:\downloads\Assignment 1 go\assignment1"
go run .
```

The top menu opens the Library, Shapes, Company, and Bank exercises. Choose `0` to return to the previous menu or exit the program.

## Sample sessions

Each example starts at the top-level menu prompt.

### Shapes

```text
=== Assignment 1: Go Basics ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
> 2
Rectangle  area: 12.00  perimeter: 14.00
Circle     area:  3.14  perimeter:  6.28
Square     area:  4.00  perimeter:  8.00
Triangle   area:  6.00  perimeter: 12.00
```

### Library

```text
> 1
=== Library ===
1. Add book
2. Borrow
3. Return
4. List available
0. Back
> 1
ID: B1
Title: Go Basics
Author: A. Student
Book added.
=== Library ===
1. Add book
2. Borrow
3. Return
4. List available
0. Back
> 4
B1 - Go Basics by A. Student
```

### Company

```text
> 3
=== Company ===
1. Add full-time employee
2. Add part-time employee
3. List employees
0. Back
> 1
ID: 1
Name: Alex
Monthly salary: 3000
Employee added.
=== Company ===
1. Add full-time employee
2. Add part-time employee
3. List employees
0. Back
> 3
Full-time | ID: 1 | Name: Alex | Monthly salary: 3000.00
```

### Bank

```text
> 4
=== Bank ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 1
Amount: 50
Deposit successful.
=== Bank ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 2
Amount: 10
Withdrawal successful.
=== Bank ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 3
Balance: 40.00
=== Bank ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 4
Deposit: 50.00, balance 50.00
Withdrawal: 10.00, balance 40.00
```

Choose `0` in an exercise menu to return to the top-level menu. The Library menu manages books, the Company menu manages employees, and the Bank menu performs account transactions.
