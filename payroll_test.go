package main

import (
	"math"
	"testing"
)


func TestSalariedEmployeePay(t *testing.T){
	emp := SalariedEmployee{Name: "Alice", AnnualSalary: 120000}
	got := emp.CalculatePay()
	want := 10000.0

	if got != want{
		t.Errorf("SalariedEmployee.CalculatePay() = %.2f, want %.2f",got,want)
	}
}

func TestHourlyEmployeePay(t *testing.T){
	emp := HourlyEmployee{Name: "Bob", HourlyRate: 25.0,HourWorked: 160}
	got := emp.CalculatePay()
	want := 4000.0
	if got != want{
		t.Errorf("HourlyEmployee.CalculatePay()= %2.f, want %.2f, ",got, want)
	}
}

func TestCommissionEmployeePay(t *testing.T){
	emp := Commision{Name: "Charlie", BaseSalary: 3000,CommissionRate: 0.05,SalesAmount: 50000}
	got := emp.CalculatePay()
	want := 5500.0

	if got !=want{
		t.Errorf("CommisionEmployee.CalculatePay()= %.2f, want %.2f",got,want)
	}
}



func TestPayableInterface(t *testing.T){
	employees := []Payable{
		SalariedEmployee{Name: "A",AnnualSalary: 60000},
		HourlyEmployee{Name: "B",HourlyRate: 20,HourWorked: 80},
		Commision{Name: "C",BaseSalary: 2000, CommissionRate: 0.10, SalesAmount: 10000},

	}

	expectedPays := []float64{5000.0,1600.0,3000.0}

	for i, emp := range employees{
		got := emp.CalculatePay()
		if math.Abs(got-expectedPays[i])>0.01{
			t.Errorf("Employee[%d].CalculatePay() = %.2f, want %.2f",i,got,expectedPays[i])
		}
	}



}