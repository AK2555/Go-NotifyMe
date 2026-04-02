package main

import (
	"fmt"
	"notify_me/customer"
	"notify_me/observer"
)

func main(){
	fmt.Println("Ayush")

    observable := observer.NewIphoneObservable()

	observer1 := observer.NewEmailObserver(observable)
	observer2 := observer.NewSmsObserver(observable)

	cust1 := customer.NewCustomer(1,"Ayush")

	cust2 := customer.NewCustomer(2,"Piyush")

	cust3 := customer.NewCustomer(3, "Pratyush")

	observer1.AddSubscriber(cust1)
	observer1.AddSubscriber(cust2)
	observer2.AddSubscriber(cust3)
	observer2.AddSubscriber(cust1)
	observer2.AddSubscriber(cust2)

	observable.AddObserver(observer1)
	observable.AddObserver(observer2)

	observable.SetStockData(5)

}