package main

import (
	"financialExchange/storage"
	"financialExchange/enum"
	"financialExchange/modifier" 
	"errors"
	"fmt"
	"log/slog"
	"os"
	"uuid"
	"time"
)

var (
	ErrNotFound = errors.New("заявка не найдена в хранилище")
	ErrSymbolMismatch = errors.New("несовпадение валют заявок")
	ErrOrderCompleted = errors.New("одна или обе заявки уже завершены")
	ErrPriceMismatch = errors.New("цена покупки ниже цены продажи")
	ErrInvalidQty = errors.New("некорректный объём сделки")
)


func main(){
	options := slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	handler := slog.NewJSONHandler(os.Stdout, &options)
	logger := slog.New(handler)

	orderBook := storage.NewStore[uuid.UUID, enum.Order](10)
	tradeStore := storage.NewStore[uuid.UUID, enum.Trade](10)

	uuidOrder1 := uuid.NewV7()
	uuidOrder2 := uuid.NewV7()

	now := time.Now().UTC()

	orderBuy := 	enum.Order{
						ID: uuidOrder1,
						TraderID: uuid.NewV4(),
						Side: enum.SideBuy,
						Type: enum.OrderTypeLimit,
						Symbo: "USD",
						Price: 1000.00,
						Quantity: 2.00,
						Filled: 0.00,
						Status: enum.OrderStatusNew,
						CreatedAt: now,
						UpdatedAt: now,
							}

	orderSell := 	enum.Order{
						ID: uuidOrder2,
						TraderID: uuid.NewV4(),
						Side: enum.SideSell,
						Type: enum.OrderTypeLimit,
						Symbo: "USD",
						Price: 1000.00,
						Quantity: 1.00,
						Filled: 0.00,
						Status: enum.OrderStatusNew,
						CreatedAt: now,
						UpdatedAt: now,
						}

	fmt.Scanln()

	logger.Info("Заявки созданы", "buy_order", orderBuy, "sell_order", orderSell)
	orderBook.Put(uuidOrder1, orderBuy)
	orderBook.Put(uuidOrder2, orderSell)

	fmt.Scanln()

	trade, err := matchOrders(orderBook, tradeStore, orderBuy.ID, orderSell.ID, logger)
	if err != nil {
		if errors.Is(err, ErrPriceMismatch) || errors.Is(err, ErrSymbolMismatch) || errors.Is(err, ErrOrderCompleted) {
			logger.Warn("Сделка не выполнена", "error", err)
		} else {
			logger.Error("Ошибка при сведении заявок", "error", err)
		}
	} else {
		logger.Info("Сделка сохранена в хранилище", "trade", trade)
	}


	// logger.Info("Зарегистрирована сделка",
	// 		slog.String("Type", orderBuy.Type.String()),
	// 		slog.Float64("Value:", orderBuy.Price),
	// 		slog.Float64("Quantity", orderBuy.Quantity),
	// 		slog.String("Symbo", orderBuy.Symbo),
	// 		slog.String("TraderID", orderBuy.TraderID.String()))
					

	fmt.Scanln()

}

// matchOrders сопоставляет заявки на покупку и продажу, создаёт Trade и сохраняет его в tradeStore.
func matchOrders(storage *storage.Store[uuid.UUID, enum.Order], tradeStore *storage.Store[uuid.UUID, enum.Trade], buyID uuid.UUID, sellID uuid.UUID, logger *slog.Logger) (enum.Trade, error) {
	// Получаем заявки на покупку и продажу из хранилища
	buyOrder, buyOk := storage.Get(buyID)
	if !buyOk {
		return enum.Trade{}, fmt.Errorf("buyID %s: %w", buyID, ErrNotFound)
	}

	sellOrder, sellOk := storage.Get(sellID)
	if !sellOk {
		return enum.Trade{}, fmt.Errorf("sellID %s: %w", sellID, ErrNotFound)
	}

	// Проверяем совпадение валюты заявок
	if buyOrder.Symbo != sellOrder.Symbo {
		return enum.Trade{}, fmt.Errorf("%w: %s != %s", ErrSymbolMismatch, buyOrder.Symbo, sellOrder.Symbo)
	}

	// Проверяем, что заявки ещё не завершены
	if buyOrder.Status == enum.OrderStatusFilled || sellOrder.Status == enum.OrderStatusFilled {
		return enum.Trade{}, ErrOrderCompleted
	}

	// Проверяем, что цена покупки не ниже цены продажи
	if buyOrder.Price < sellOrder.Price {
		return enum.Trade{}, fmt.Errorf("%w: buy %.2f < sell %.2f", ErrPriceMismatch, buyOrder.Price, sellOrder.Price)
	}

	// Вычисляем объём сделки как минимум из оставшихся объёмов обеих заявок
	quantityTrade := min(buyOrder.Remaining(), sellOrder.Remaining())
	if quantityTrade <= 0 {
		return enum.Trade{}, ErrInvalidQty
	}

	// Атомарно обновляем обе заявки
	if err := storage.UpdatePair(sellID, buyID, modifiers.Mutate(quantityTrade)); err != nil {
		return enum.Trade{}, fmt.Errorf("ошибка обновления заявок: %w", err)
	}

	updatedBuyOrder, _ := storage.Get(buyID)
	updatedSellOrder, _ := storage.Get(sellID)

	logger.Info("Заявки обновлены", "buy_order", updatedBuyOrder, "sell_order", updatedSellOrder)

	// Формируем сделку Trade и сохраняем её в отдельное хранилище
	trade := enum.Trade{
		ID:          uuid.NewV7(),
		BuyOrderID:  buyOrder.ID,
		SellOrderID: sellOrder.ID,
		Symbol:      buyOrder.Symbo,
		Price:       sellOrder.Price,
		Quantity:    quantityTrade,
		ExecutedAt:  time.Now().UTC(),
	}
	tradeStore.Put(trade.ID, trade)

	logger.Info("Сделка успешно проведена",
		slog.Float64("quantity", quantityTrade),
		slog.Any("trade", trade),
		slog.Any("buy_order", updatedBuyOrder),
		slog.Any("sell_order", updatedSellOrder),
	)

	

	return trade, nil
}







	// currencies := storage.NewStorage[string](5)
	// currencies.Add("BTC-RUB")
	// currencies.Add("ETH-RUB")
	// currencies.Add("USD-RUB")
	// currencies.Add("USD-RUB")

	// lengthOfCurrencies := currencies.Length()
	// logger.Info("Работа с валютами:",
	//  slog.Int("Количество уникальных комбинаций", lengthOfCurrencies))

	// traderStore := storage.NewStore[uuid.UUID, float64](10)
	// traderID := uuid.NewV7()

	// traderStore.Put(traderID, 50000.0004)
	// logger.Info("Новый трейдер добавлен в хранилище:",
	//  slog.String("UUID", traderID.String()),
	// slog.Float64("Начальный баланс", 50000.0004))


	// if balance, ok := traderStore.Get(traderID); ok{
	// 	logger.Info("поиск в хранилище:",
	//  	slog.String("найден трейдер с UUID", traderID.String()),
	// 	slog.Float64("его текущий баланс", balance))
	// }else{
	// 	logger.Error("элемент не найден в хранилище:",
	//  	slog.String("проверьте UUID", traderID.String()),)
	// }