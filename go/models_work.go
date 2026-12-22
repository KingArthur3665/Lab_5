package main

import "time"

type Product struct {
	Name     string
	Price    float64
	Quantity int
}

type Address struct {
	City   string
	Street string
	House  string
}

type User struct {
	Name             string
	Age              int
	Address          Address
	Products         []Product
	RegistrationDate time.Time
}
