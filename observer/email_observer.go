package observer

import (
	"fmt"
	"notify_me/customer"
)

type EmailObserver struct {
	observable Observable
	emailSubscribers map[int]customer.Customer
}

func NewEmailObserver(Observable Observable) *EmailObserver {
	return &EmailObserver{
      observable: Observable,
	  emailSubscribers: make(map[int]customer.Customer),
	}
}

func (e *EmailObserver) Update() {
   for _,val := range e.emailSubscribers {
      if e.observable.GetStockCount() > 0 {
		fmt.Printf("Stock Alert! Email to Customer: %s \n",val.Name)
	  }
   }
}

func (e *EmailObserver) AddSubscriber(customer customer.Customer) {
    e.emailSubscribers[customer.GetId()]=customer
}

func (e *EmailObserver) RemoveSubscriber(customer customer.Customer) {
    delete(e.emailSubscribers,customer.GetId())
}