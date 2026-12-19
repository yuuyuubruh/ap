package company

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Pay: %.2f",
		e.ID, e.Name, e.HourlyRate*e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}

func Run() {
	in := bufio.NewReader(os.Stdin)
	c := NewCompany()
	for {
		fmt.Println("\n=== Company ===")
		fmt.Println("1. Add full-time  2. Add part-time  3. List employees  0. Back")
		fmt.Print("> ")
		choice, _ := in.ReadString('\n')
		switch strings.TrimSpace(choice) {
		case "1":
			var id uint64
			var salary float64
			fmt.Print("ID: ")
			fmt.Fscan(in, &id)
			fmt.Print("Name: ")
			name, _ := in.ReadString('\n')
			name = strings.TrimSpace(name)
			fmt.Print("Monthly salary: ")
			fmt.Fscan(in, &salary)
			_, _ = in.ReadString('\n')
			if err := c.AddEmployee(id, FullTimeEmployee{ID: id, Name: name, MonthlySalary: salary}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}
		case "2":
			var id uint64
			var rate, hours float64
			fmt.Print("ID: ")
			fmt.Fscan(in, &id)
			fmt.Print("Name: ")
			name, _ := in.ReadString('\n')
			name = strings.TrimSpace(name)
			fmt.Print("Hourly rate: ")
			fmt.Fscan(in, &rate)
			fmt.Print("Hours worked: ")
			fmt.Fscan(in, &hours)
			_, _ = in.ReadString('\n')
			if err := c.AddEmployee(id, PartTimeEmployee{ID: id, Name: name, HourlyRate: rate, HoursWorked: hours}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}
		case "3":
			c.ListEmployees()
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
