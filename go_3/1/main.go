package main

import (
	"log"
	"os"
)

type Order struct {
	OrderNumber  int
	CustomerName string
	OrderAmount  float64
}

type OrderLogger struct{}

func NewOrderLogger() *OrderLogger {
	return &OrderLogger{}
}

func (logger *OrderLogger) AddOrder(order Order) {
	logOut := log.New(os.Stdout, "", 0)
	logOut.Printf("Добавлен заказ #%d, Имя клиента: %s, Сумма заказа: $%.2f\n",
		order.OrderNumber, order.CustomerName, order.OrderAmount)
}
