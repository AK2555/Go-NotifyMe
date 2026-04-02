package observer

import "notify_me/customer"

type Observer interface {
	Update()
	AddSubscriber(customer customer.Customer)
	RemoveSubscriber(customer customer.Customer)
}