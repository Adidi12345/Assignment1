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

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | Name: %s | Type: Full-Time | Monthly Salary: %.2f",
		e.ID, e.Name, e.MonthlySalary,
	)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | Name: %s | Type: Part-Time | Hourly Rate: %.2f | Hours Worked: %.2f | Total: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked,
		e.HourlyRate*e.HoursWorked,
	)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees found.")
		return
	}

	// 1. Собираем все ключи (ID) в слайс
	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}

	// 2. Сортируем слайс по возрастанию
	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})

	fmt.Println("\nEmployee List:")

	// 3. Выводим сотрудников в отсортированном порядке
	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}
