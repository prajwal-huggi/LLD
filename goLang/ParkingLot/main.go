package main

// infuture I'll add a feature that I want to allocate the vehicles based on the prices they're willing to pay{normal, premium}

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"
)

// enum for the vehicle
type VehicleType int
const(
	Bike VehicleType= iota // 0
	Car //1
	Truck
)
func(v VehicleType) String()string{
	switch v{
	case Bike:
		return  "BIKE"
	case Car:
		return "CAR"
	case Truck:
		return "TRUCK"
	default:
		return "UNKNOWN"
	}
}

// enum for slot
type SlotSize int
const(
	Small SlotSize= iota
	Big
)
func(s SlotSize) String()string{
	switch s{
	case Small:
		return "SMALL"
	case Big:
		return "BIG"
	default:
		return "UNKNOWN"
	}
}

// vehicle
type Vehicle struct{
	plate string
	vehicle VehicleType
}

//ticket
type Ticket struct{
	id string
	vehicle VehicleType
	slotId string
	entryTime time.Time
}

// enum for the slot size

type Slot struct{
	id string
	floor int
	size SlotSize
	occupied bool
}

type IPricingStrategy interface{
	Fee(v VehicleType, d time.Duration) (float64, error)
}

type HourlyPricing struct{
	rates map[VehicleType]float64
}

func(h HourlyPricing) Fee(v VehicleType, d time.Duration)(float64, error){
	rate, ok:= h.rates[v]; if !ok{
		return 0.0, fmt.Errorf("pricing not found for vehicle type: %s", v)
	}

	hours:= math.Ceil(d.Hours())
	if hours< 1{ hours= 1}

	return rate* hours, nil
}

type ParkingLot struct{
	mu sync.Mutex

	slots []*Slot
	byId map[string]*Slot
	tickets map[string] *Ticket
	pricing IPricingStrategy
	now func() time.Time
	nextId int
}
func NewParkingLot(slots []*Slot, pricing IPricingStrategy) *ParkingLot{
	byId:= make(map[string]*Slot, len(slots))
	for _, s:= range slots{
		byId[s.id]= s
	}
	return &ParkingLot{
		slots: slots,
		byId: byId,
		tickets: map[string]*Ticket{},
		pricing: pricing,
		now: time.Now,
	}
}

func fits(v VehicleType, s SlotSize) bool{
	switch v{
	case Bike:
		return true
	case Car, Truck:
		return s== Big
	}

	return false
}
func(p *ParkingLot) Park(v Vehicle)(*Ticket, error){
	p.mu.Lock()
	defer p.mu.Unlock()
	// first of all get the valid slot
	for _, s:= range p.slots{
		if s.occupied== true || !fits(v.vehicle, s.size){
			continue
		}

		s.occupied= true
		p.nextId++
		t:= &Ticket{
			id: fmt.Sprintf("T%d", p.nextId),
			vehicle: v.vehicle,
			slotId: s.id,
			entryTime: p.now(),
		}

		p.tickets[t.id]= t
		return t, nil
		
	}

	return nil, errors.New("no free slot for this vehicle")
}
func(p *ParkingLot) UnPark(ticketId string)(float64, error){
	p.mu.Lock()
	defer p.mu.Unlock()
	// get the slot from ticket
	// calculate the fee through IPricingStrategy
	// unblock that slot

	t, ok:= p.tickets[ticketId]; if !ok{
		return 0, errors.New("Invalid ticket")
	}

	fee, err:= p.pricing.Fee(t.vehicle, p.now().Sub(t.entryTime))
	if err!= nil{
		return 0, err
	}
	p.byId[t.slotId].occupied= false
	delete(p.tickets, ticketId)
	return fee, nil
}
func raceTest() {
	slots := make([]*Slot, 0, 100)
	for i := 0; i < 100; i++ {
		slots = append(slots, &Slot{id: fmt.Sprintf("B%d", i), floor: 1, size: Big})
	}
	lot := NewParkingLot(slots, HourlyPricing{rates: map[VehicleType]float64{Car: 20}})

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lot.Park(Vehicle{plate: "X", vehicle: Car})
		}()
	}
	wg.Wait()

	fmt.Println("tickets issued:", len(lot.tickets)) // expect 50
}

func main(){
	// fmt.Println("Hello world")
		slots := []*Slot{
		{id: "S1", floor: 1, size: Small},
		{id: "B1", floor: 1, size: Big},
	}
	lot := NewParkingLot(slots, HourlyPricing{rates: map[VehicleType]float64{Bike: 10, Car: 20}})

	clock := time.Now()
	lot.now = func() time.Time { return clock }

	car, err := lot.Park(Vehicle{plate: "MH12", vehicle: Car})
	fmt.Println("car  ->", car.slotId, err)

	bike, err := lot.Park(Vehicle{plate: "MH14", vehicle: Bike})
	fmt.Println("bike ->", bike.slotId, err)

	_, err = lot.Park(Vehicle{plate: "MH99", vehicle: Car})
	fmt.Println("third car ->", err)

	clock = clock.Add(2*time.Hour + 10*time.Minute)

	fee, err := lot.UnPark(car.id)
	fmt.Println("car fee ->", fee, err)

	_, err = lot.UnPark(car.id)
	fmt.Println("scan again ->", err)

	raceTest()
}
