package main

import (
	"fmt"
)

// OrderState — интерфейс состояния заказа.
type OrderState interface {
	Name() string
	Confirm(o *Order) error
	StartPreparation(o *Order) error
	FinishPreparation(o *Order) error
	Pickup(o *Order) error
	Cancel(o *Order) error
}

// Order — контекст.
type Order struct {
	id    int
	state OrderState
}

// Конструктор нового заказа (состояние: Новый).
func NewOrder(id int) *Order {
	o := &Order{id: id}
	o.setState(&NewOrderState{})
	return o
}

// Смена состояния с логированием.
func (o *Order) setState(s OrderState) {
	o.state = s
	fmt.Printf("Order %d: состояние -> %s\n", o.id, s.Name())
}

// Публичные методы контекста — делегирование текущему состоянию.
func (o *Order) Confirm() error {
	fmt.Printf("Order %d: confirm()\n", o.id)
	return o.state.Confirm(o)
}

func (o *Order) StartPreparation() error {
	fmt.Printf("Order %d: start_preparation()\n", o.id)
	return o.state.StartPreparation(o)
}

func (o *Order) FinishPreparation() error {
	fmt.Printf("Order %d: finish_preparation()\n", o.id)
	return o.state.FinishPreparation(o)
}

func (o *Order) Pickup() error {
	fmt.Printf("Order %d: pickup()\n", o.id)
	return o.state.Pickup(o)
}

func (o *Order) Cancel() error {
	fmt.Printf("Order %d: cancel()\n", o.id)
	return o.state.Cancel(o)
}

// Общий helper для ошибочных переходов.
func invalidTransition(action string, o *Order, s OrderState) error {
	err := fmt.Errorf("Order %d: нельзя выполнить '%s' в состоянии '%s'",
		o.id, action, s.Name())
	fmt.Println(err)
	return err
}

//
// Конкретные состояния
//

// Новый заказ.
type NewOrderState struct{}

func (s *NewOrderState) Name() string { return "Новый" }

func (s *NewOrderState) Confirm(o *Order) error {
	fmt.Printf("Order %d: подтверждаем новый заказ.\n", o.id)
	o.setState(&ConfirmedState{})
	return nil
}

func (s *NewOrderState) StartPreparation(o *Order) error {
	return invalidTransition("start_preparation", o, s)
}

func (s *NewOrderState) FinishPreparation(o *Order) error {
	return invalidTransition("finish_preparation", o, s)
}

func (s *NewOrderState) Pickup(o *Order) error {
	return invalidTransition("pickup", o, s)
}

func (s *NewOrderState) Cancel(o *Order) error {
	fmt.Printf("Order %d: отменяем новый заказ.\n", o.id)
	o.setState(&CancelledState{})
	return nil
}

// Подтверждённый заказ.
type ConfirmedState struct{}

func (s *ConfirmedState) Name() string { return "Подтверждён" }

func (s *ConfirmedState) Confirm(o *Order) error {
	return invalidTransition("confirm", o, s)
}

func (s *ConfirmedState) StartPreparation(o *Order) error {
	fmt.Printf("Order %d: начинаем приготовление.\n", o.id)
	o.setState(&InPreparationState{})
	return nil
}

func (s *ConfirmedState) FinishPreparation(o *Order) error {
	return invalidTransition("finish_preparation", o, s)
}

func (s *ConfirmedState) Pickup(o *Order) error {
	return invalidTransition("pickup", o, s)
}

func (s *ConfirmedState) Cancel(o *Order) error {
	fmt.Printf("Order %d: отменяем подтверждённый заказ.\n", o.id)
	o.setState(&CancelledState{})
	return nil
}

// Заказ в приготовлении.
type InPreparationState struct{}

func (s *InPreparationState) Name() string { return "Готовится" }

func (s *InPreparationState) Confirm(o *Order) error {
	return invalidTransition("confirm", o, s)
}

func (s *InPreparationState) StartPreparation(o *Order) error {
	return invalidTransition("start_preparation", o, s)
}

func (s *InPreparationState) FinishPreparation(o *Order) error {
	fmt.Printf("Order %d: приготовление завершено, заказ готов к выдаче.\n", o.id)
	o.setState(&ReadyForPickupState{})
	return nil
}

func (s *InPreparationState) Pickup(o *Order) error {
	return invalidTransition("pickup", o, s)
}

func (s *InPreparationState) Cancel(o *Order) error {
	fmt.Printf("Order %d: отменяем заказ во время приготовления.\n", o.id)
	o.setState(&CancelledState{})
	return nil
}

// Заказ готов к выдаче.
type ReadyForPickupState struct{}

func (s *ReadyForPickupState) Name() string { return "Готов к выдаче" }

func (s *ReadyForPickupState) Confirm(o *Order) error {
	return invalidTransition("confirm", o, s)
}

func (s *ReadyForPickupState) StartPreparation(o *Order) error {
	return invalidTransition("start_preparation", o, s)
}

func (s *ReadyForPickupState) FinishPreparation(o *Order) error {
	return invalidTransition("finish_preparation", o, s)
}

func (s *ReadyForPickupState) Pickup(o *Order) error {
	fmt.Printf("Order %d: выдаём заказ гостю.\n", o.id)
	o.setState(&CompletedState{})
	return nil
}

func (s *ReadyForPickupState) Cancel(o *Order) error {
	fmt.Printf("Order %d: отменяем заказ, который уже был готов к выдаче.\n", o.id)
	o.setState(&CancelledState{})
	return nil
}

// Выданный заказ (завершён).
type CompletedState struct{}

func (s *CompletedState) Name() string { return "Выдан (завершён)" }

func (s *CompletedState) Confirm(o *Order) error {
	return invalidTransition("confirm", o, s)
}

func (s *CompletedState) StartPreparation(o *Order) error {
	return invalidTransition("start_preparation", o, s)
}

func (s *CompletedState) FinishPreparation(o *Order) error {
	return invalidTransition("finish_preparation", o, s)
}

func (s *CompletedState) Pickup(o *Order) error {
	return invalidTransition("pickup", o, s)
}

func (s *CompletedState) Cancel(o *Order) error {
	return invalidTransition("cancel", o, s)
}

// Отменённый заказ.
type CancelledState struct{}

func (s *CancelledState) Name() string { return "Отменён" }

func (s *CancelledState) Confirm(o *Order) error {
	return invalidTransition("confirm", o, s)
}

func (s *CancelledState) StartPreparation(o *Order) error {
	return invalidTransition("start_preparation", o, s)
}

func (s *CancelledState) FinishPreparation(o *Order) error {
	return invalidTransition("finish_preparation", o, s)
}

func (s *CancelledState) Pickup(o *Order) error {
	return invalidTransition("pickup", o, s)
}

func (s *CancelledState) Cancel(o *Order) error {
	return invalidTransition("cancel", o, s)
}

//
// Демо
//

func main() {
	// 1. Создать 3 заказа.
	order1 := NewOrder(1)
	order2 := NewOrder(2)
	order3 := NewOrder(3)

	fmt.Println("\n=== Нормальный поток (все этапы) ===")
	order1.Confirm()
	order1.StartPreparation()
	order1.FinishPreparation()
	order1.Pickup()

	fmt.Println("\n=== Отмена на подтверждении ===")
	order2.Confirm()
	order2.Cancel()

	fmt.Println("\n=== Отмена при готовке ===")
	order3.Confirm()
	order3.StartPreparation()
	order3.Cancel()

	fmt.Println("\n=== Ошибочный переход ===")
	// Пробуем сразу забрать новый заказ, минуя предыдущие этапы.
	order4 := NewOrder(4)
	order4.Pickup()
}
