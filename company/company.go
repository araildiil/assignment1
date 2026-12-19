package company

import (
	"fmt"
	"sort"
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

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		f.ID, f.Name, f.MonthlySalary)
}

func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Rate: %.2f/h | Hours: %.1f | Pay: %.2f",
		p.ID, p.Name, p.HourlyRate, p.HoursWorked, p.HourlyRate*p.HoursWorked)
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
	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}

func Run() {
	fmt.Println()
	fmt.Println("=== Company ===")
	comp := NewCompany()

	staff := []Employee{
		FullTimeEmployee{ID: 1, Name: "Aigerim", MonthlySalary: 450000},
		PartTimeEmployee{ID: 2, Name: "Daniyar", HourlyRate: 3000, HoursWorked: 40},
		FullTimeEmployee{ID: 3, Name: "Madina", MonthlySalary: 520000},
	}
	ids := []uint64{1, 2, 3}

	for i, e := range staff {
		if err := comp.AddEmployee(ids[i], e); err != nil {
			fmt.Println("Error:", err)
		}
	}

	duplicate := PartTimeEmployee{ID: 2, Name: "Timur", HourlyRate: 2500, HoursWorked: 20}
	if err := comp.AddEmployee(2, duplicate); err != nil {
		fmt.Println("Error:", err)
	}

	comp.ListEmployees()
}
