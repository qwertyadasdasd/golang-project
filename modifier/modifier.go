package modifiers

import (
	"errors"
	"financialExchange/enum"
)

func Mutate(quantity float64) func(valueSell, valueBuy *enum.Order) error {
	return func(valueSell, valueBuy *enum.Order) error {
		if quantity <= 0 {
			return errors.New("объём должен быть больше нуля")
		}

		valueSell.Filled += quantity
		valueBuy.Filled += quantity

		if valueSell.Filled >= valueSell.Quantity {
			valueSell.Status = enum.OrderStatusFilled
		} else {
			valueSell.Status = enum.OrderStatusPartiallyFilled
		}

		if valueBuy.Filled >= valueBuy.Quantity {
			valueBuy.Status = enum.OrderStatusFilled
		} else {
			valueBuy.Status = enum.OrderStatusPartiallyFilled
		}

		return nil
	}
}

// это функция обертка которая необходима для передачи анонимной функции в качестве аргумента
func ModifierForOrder(sellerQuantity float64) func(enum.Order) enum.Order {
	return func(order enum.Order) enum.Order {
		order.Filled += sellerQuantity

		if order.Filled >= order.Quantity {
			order.Status = enum.OrderStatusFilled
		} else {
			order.Status = enum.OrderStatusPartiallyFilled
		}
		return order
	}
}
