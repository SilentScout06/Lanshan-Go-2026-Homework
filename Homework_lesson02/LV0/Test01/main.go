package main

import (
	"fmt"
)

type Appliance interface {
	// 方法
	TurnOn()
	Name() string
}

// Lamp 是具体的"台灯"，它有自己的数据（亮度）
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

// 电风扇
type Fan struct {
	Speed int32
}

func (f *Fan) TurnOn() {
	f.Speed = 2
	fmt.Println("风扇转起来了，档位", f.Speed)
}
func (f *Fan) Name() string {
	return "电风扇"
}

// 电热杯
type Heater struct {
	Temp int
}

func (h *Heater) TurnOn() {
	h.Temp = 60
	fmt.Println("电热杯烧水了，温度: ", h.Temp)
}
func (h *Heater) Name() string {
	return "电热杯"
}

// 测试
type FakeDevice struct {
}

func (f *FakeDevice) TurnOn() {
	fmt.Println("测试成功")
}

func (f *FakeDevice) Name() string {
	return "测试电器"
}
func TurnOnAll(devices []Appliance) {
	for _, d := range devices {
		fmt.Print(d.Name(), " -> ")
		d.TurnOn()
	}
}
func main() {
	devices := []Appliance{
		&Lamp{Brightness: 0},
		&Fan{Speed: 0},
		&Heater{},
		&FakeDevice{},
	}
	TurnOnAll(devices)
}
