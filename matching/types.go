package matching


import (
	"errors"
)

var (
	ErrSymbo 			= errors.New("Сделка не может быть совершена в связи несовпадением")
	ErrInactiveOrder 	= errors.New("Заказы уже совершены")
	ErrPriceNotCrossed 	= errors.New("Сделка не может быть совершена из-за несовпадения цен")
	errNothingToFill 	= errors.New("Remaining слишком мал для исполнения")
)