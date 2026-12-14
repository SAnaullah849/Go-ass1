package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (employee FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		employee.ID, employee.Name, employee.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (employee PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Hourly rate: %.2f | Hours worked: %.2f",
		employee.ID, employee.Name, employee.HourlyRate, employee.HoursWorked)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{Employees: make(map[uint64]Employee)}
}

func (company *Company) AddEmployee(id uint64, employee Employee) error {
	if _, exists := company.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	company.Employees[id] = employee
	return nil
}

func (company *Company) ListEmployees() {
	if len(company.Employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	for _, employee := range company.Employees {
		fmt.Println(employee.GetDetails())
	}
}
