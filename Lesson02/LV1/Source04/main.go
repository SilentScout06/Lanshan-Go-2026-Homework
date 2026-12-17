package main

import (
	"fmt"
)

type Application interface {
	TurnOn()
	Name() string
}

type Lamp struct {
	Brightness int32
}

func (l *Lamp) TurnOn() {
	l.Brightness = 100
	fmt.Println("台灯亮了,亮度: ", l.Brightness)
}
func (l *Lamp) Name() string {
	return "台灯"
}

type Smartphone struct {
	Battery int32
}

func (s *Smartphone) TurnOn() {
	s.Battery = 100
	fmt.Println("手机充满电了,电量: ", s.Battery)
}
func (s *Smartphone) Name() string {
	return "手机"
}
func TurnOnAll(devices []Application) {
	for i, d := range devices {
		// fmt.Println(i, d)
		_ = i
		fmt.Printf("%s -> ", d.Name())
		d.TurnOn()
	}
}
func main() {
	devices := []Application{
		&Lamp{
			Brightness: 100,
		},
		&Smartphone{
			Battery: 60,
		},
	}
	TurnOnAll(devices)
}
