package main

import (
	"fmt"
	"strings"
)

type Payable interface {
	fmt.Stringer
	CalculatePay() float64
}

// Annualy Employee
type SalariedEmployee struct {
	Name         string
	AnnualSalary float64
}

func (se SalariedEmployee) CalculatePay() float64 {
	return se.AnnualSalary / 12
}

func (se SalariedEmployee) String() string {
	return fmt.Sprintf("Salaried: %s (Annual: $%.2f)", se.Name, se.AnnualSalary)
}

// Hourly employee
type HourlyEmployee struct {
	Name       string
	HourlyRate float64
	HourWorked float64
}

func (he HourlyEmployee) CalculatePay() float64 {
	return he.HourlyRate * he.HourWorked
}

func (he HourlyEmployee) String() string {
	return fmt.Sprintf("Hourly: %s (Rate: $%.2f/hr, hours: %.1f)", he.Name, he.HourlyRate, he.HourWorked)
}

//commision

type Commision struct {
	Name           string
	BaseSalary     float64
	CommissionRate float64
	SalesAmount    float64
}

func (co Commision) CalculatePay() float64 {
	return co.BaseSalary + (co.CommissionRate * co.SalesAmount)
}

func (co Commision) String() string {
	return fmt.Sprintf("Commision: %s (Baseslary :%.2f,CommisionRate: %.2f, Sales: %.2f)", co.Name, co.BaseSalary, co.CommissionRate, co.SalesAmount)
}

//print employee summary

func PrintEmployeeSummary[P fmt.Stringer](employee P) {
	fmt.Printf("\n - Processing: %s\n", employee)
}

//Process payroll iterates over a list of payable entities and prints the payroll summary

func ProcessPayroll(employees []Payable) {
	fmt.Println("---Generating Payroll Summary---")
	totalPayroll := 0.0

	for _, emp := range employees {
		PrintEmployeeSummary(emp)
		pay := emp.CalculatePay()
		fmt.Printf("     Calculated Monthly Pay: $%.2f\n", pay)
		totalPayroll += pay

	}
	fmt.Printf("\nAggregated Monthly Liability: $%.2f\n", totalPayroll)
	fmt.Printf(strings.Repeat("-", 50))

}

func main() {
	fmt.Println("===Case Study: Payroll Processor ===")
	fmt.Println()

	//heterogenous Data
	salEmp := SalariedEmployee{Name: "Alice Wanjiru", AnnualSalary: 72000.00}
	hrEmp := HourlyEmployee{Name: "Bob Theuri", HourWorked: 160.0, HourlyRate: 25.0}

	comEmp := Commision{Name: "Charlie Wangu", BaseSalary: 2000.00, CommissionRate: 0.10, SalesAmount: 15000.00}

	//uniform Treatment
	//storing a single list and procees them using the same logic above
	payRollList := []Payable{
		salEmp,
		hrEmp,
		comEmp,
		HourlyEmployee{Name: "Diana Princess", HourlyRate: 30.00, HourWorked: 150.00},
	}

	ProcessPayroll(payRollList)

}
