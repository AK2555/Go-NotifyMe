package observer

import (
	"fmt"
	"notify_me/customer"
)

type SmsObserver struct {
	observable Observable
	smsSubscribers map[int]customer.Customer
}

func NewSmsObserver(Observable Observable) *SmsObserver {
	return &SmsObserver{
      observable: Observable,
	  smsSubscribers: make(map[int]customer.Customer),
	}
}

func (e *SmsObserver) Update() {
   for _,val := range e.smsSubscribers {
      if e.observable.GetStockCount() > 0 {
		fmt.Printf("Stock Alert! SMS to Customer: %s \n",val.Name)
	  }
   }
}

func (e *SmsObserver) AddSubscriber(customer customer.Customer) {
    e.smsSubscribers[customer.GetId()]=customer
}

func (e *SmsObserver) RemoveSubscriber(customer customer.Customer) {
    delete(e.smsSubscribers,customer.GetId())
}