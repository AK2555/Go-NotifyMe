package observer


type IphoneObservable struct {
	StockCount int
	Observers []Observer
}

func NewIphoneObservable() *IphoneObservable {
	return &IphoneObservable{
		StockCount: 0,
		Observers: make([]Observer, 0),
	}
}

func (io *IphoneObservable) AddObserver(observer Observer) {
    io.Observers = append(io.Observers, observer)
}

func (io *IphoneObservable) RemoveObserver(observer Observer) {
	for i, obs := range io.Observers {
		if obs == observer {
			io.Observers= append(io.Observers[0:i], io.Observers[i+1:len(io.Observers)]...)
			break;
		}
	}
}

func (io *IphoneObservable) NotifyAllObservers() {
	for _, obs := range io.Observers {
          obs.Update()
	}
}

func (io *IphoneObservable) SetStockData(newStockCount int) {
	io.StockCount += newStockCount
	io.NotifyAllObservers()
}

func (io *IphoneObservable) DeleteStockData(removeStockCount int) {
	io.StockCount -= removeStockCount
}

func (io *IphoneObservable) GetStockCount() int {
	return io.StockCount
}