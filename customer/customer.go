package customer


type Customer struct {
   ID int
   Name string
}

func NewCustomer(id int,name string) Customer {
	return Customer{
		ID :id,
		Name: name,
	}
}

func (c *Customer) GetId() int{
	return c.ID
}

func (c *Customer) GetName() string {
	return c.Name
}