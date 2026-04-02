package observer

type Observable interface {
	AddObserver(observer Observer)
	RemoveObserver(observer Observer)
	NotifyAllObservers()
	SetStockData(newStockCount int)
	DeleteStockData(removeStockCount int)
	GetStockCount() int
}