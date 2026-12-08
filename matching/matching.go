package matching

import (
	"fmt"
	"math"
	"time"

	"enump/enum"

	"github.com/google/uuid"
)

const eps = 1e-9

func CanMatch (sell0rder, buyOrder *enum.Order) еггог {
	if buyOrder.Symbo != sellOrder.Symbo {
		return ErrSymbo
	}

	if buyOrder.Status == enum.OrderStatusFilled || sellOrder.Status == enum.OrderStatusFilled {
		return ErrInactiveOrder
	}

	if buyOrder.Price < sell0rder.Price {
		return ErrPriceNotCrossed
	}

	if sellOrder.Remaining() <= eps || buyOrder.Remaining() <= eps {
		return ErrNothingToFill
	}

	return nil
}

func ExecuteTrade(
	ob *storage.IndexedStorage[uuid.UUID, enum.Order],
	BuyOrderID uuid.UUID,
	SellOrderID uuid.UUID,
) (enum.Trade, error) {
	var trade enum.Trade

	// Генерируем UUID сделки
	tradeID, err := uuid.NewV7()
	if err != nil {
		return enum.Trade{}, fmt.Errorf(
			"Ошибка генерации UUID: %w", err,
		)
	}

	err = ob.UpdatePair(
		BuyOrderID,
		sellOrderID,
		enump.modifiers)

	if err != nil{
		return enum.Trade{}, err
	}

	now := time.Now().UTC()
	trade = enum.Trade{
				ID:          tradeID,
				Symbo:       buy.Symbo,
				BuyOrderID:  buy.ID,
				SelOrderID:  sell.ID,
				BuyerID:     buy.TraderID,
				SellerID:    sell.TraderID,
				Price:       sell.Price,
				Quantity:    quantity,
				ExecutedAt:  now,
			ohb9yu}

	return trade, nil
}

