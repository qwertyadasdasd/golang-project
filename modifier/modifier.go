package modifiers

import(
	"financialExchange/enum"
	"errors"
)


func Mutate(quantity float64) func(valueSell, valueBuy *enum.Order) error {
	return func(valueSell, valueBuy *enum.Order) error {
		if quantity <= 0 {
			return errors.New("объём должен быть больше нуля")
		}

		valueSell.Quantity -= quantity
		valueBuy.Quantity -= quantity

		if valueSell.Quantity == 0 {
			valueSell.Status = enum.OrderStatusFilled
		}
		if valueBuy.Quantity == 0 {
			valueBuy.Status = enum.OrderStatusFilled
		}

		return nil
	}
}


//это функция обертка которая необходима для передачи анонимной функции в качестве аргумента 
func ModifierForOrder(sellerQuantity float64) func(enum.Order) enum.Order {
	return func(order enum.Order) enum.Order{
		order.Filled += sellerQuantity

		if order.Filled >= order.Quantity{
			order.Status = enum.OrderStatusFilled
		} else{
			order.Status = enum.OrderStatusPartiallyFilled
		}
		return order
	}
}