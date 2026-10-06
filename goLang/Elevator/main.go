package elevator

import (
	"container/heap"
	"fmt"
)

/*

Core entities:
Lift,
Lift Service,
Outside button,
inside panel
interface of IliftAlgo
enum Direction
*/

/*
type MinHeap []int
func(h MinHeap) Less(i, j int) bool{ // Decides the min heap of max heap
	return h[i]< h[j]
}
func(h MinHeap) Len() int{
	return len(h)
}
func(h MinHeap) Swap(i, j int){
	h[i], h[j]= h[j], h[i]
}
func(h *MinHeap) Push(val any){
	*h= append(*h, val.(int))
}
func(h *MinHeap) Pop()any{
	old:= *h
	n:= len(old)

	x:= old[n- 1]
	*h= old[:n- 1]
	return x
}
func(h MinHeap) Peek()(int, bool){
	if len(h)== 0{
		return 0, false
	}
	return h[0], true
}
*/

// Heap
type Heap struct{
	data []int
	minHeap bool
}

func(h Heap) Less(i, j int)bool{
	if h.minHeap== true{
		return h.data[i]< h.data[j]
	}
	return h.data[i]> h.data[j]
}

func(h *Heap) Push(x any){
	h.data= append(h.data, x.(int))
}
func(h *Heap) Pop() any{
	old:= h.data
	len:= len(old)

	x:= old[len- 1]
	h.data= old[:len-1]

	return x
}
func(h Heap) Swap(i, j int){
	h.data[i], h.data[j]= h.data[j], h.data[i]
}
func(h Heap) Len()int{
	return len(h.data)
}


type Direction string
const(
	Idle Direction= "IDLE"
	Up Direction= "UP"
	Down Direction= "DOWN"
)

type ILiftAlgo interface{
	getLift(lifts []*Lift, floor int)(*Lift, error)
}
// function need to be complete and return the best appropriate lift
type ShortestPathAlgo struct{}
func(s ShortestPathAlgo) getLift(lifts []*Lift, floor int)(*Lift, error){
	return &Lift{}, nil
}

type Lift struct{
	id int
	currentDirection Direction
	currentFloor int

	minHeap Heap//min-heap for going up
	maxHeap Heap//max-heap for going down
}
func(l *Lift) Step(){
	// if going up or idle
	if l.currentDirection== Idle{
		return
	}
	if l.currentDirection== Up{
		maxQ:= l.maxHeap.data
		for len(maxQ)> 0{
			target:= maxQ.Pop()
			for target!= l.currentFloor{
				fmt.Println("CurrentFloor: ", l.currentFloor)
				l.currentFloor++
			}
		}
		minQ:= l.minHeap.data
		if len(minQ)> 0{
			l.currentDirection= Down
		}
		for len(minQ)> 0{
			target:= minQ.Pop()
			for target!= l.currentFloor{
				fmt.Println("CurrentFloor: ", l.currentFloor)
				l.currentFloor--
			}
		}
	}

	// if going down
	if l.currentDirection== Down{
		minQ:= l.minHeap.data
		for len(minQ)> 0{
			target:= minQ.Pop()
			for target!= l.currentFloor{
				fmt.Println("CurrentFloor: ", l.currentFloor)
				l.currentFloor--
			}
		}

		maxQ:= l.maxHeap.data
		if len(maxQ)> 0{
			l.currentDirection= Down
		}
		for len(maxQ)> 0{
			target:= maxQ.Pop()
			for target!= l.currentFloor{
				fmt.Println("CurrentFloor: ", l.currentFloor)
				l.currentFloor++
			}
		}
	}
}

type LiftService struct{
	lifts []*Lift
	algo ILiftAlgo

}
func(l LiftService) RequestLift(floor int, direction Direction)(*Lift, error){
	l.algo.getLift(l.lifts, floor)// the direction has been provided by the outsidebutton
	return &Lift{}, nil
}

type OutsideButton struct{
	currentFloor int
	direction Direction
	liftService *LiftService
}
func(o OutsideButton) goUp(){
	lift, err:= o.liftService.RequestLift(o.currentFloor, o.direction)
	if err!= nil{
		fmt.Println("Something went wrong")
	}

	lift.Step()
}
func(o OutsideButton) goDown(){}

type InsidePanel struct{
	liftId int
	floor int
}
func(i InsidePanel) SelectFloor(floor int){}
func(i InsidePanel) CancelFloor(floor int){}


func main(){

}