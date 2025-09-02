package main

import "fmt"

// Interface
type Computer interface {
	Run()
}

// Notebook Computer struct
type NotebookComputer struct {
	Brand       string
	CPU         string
	RAM         string
	OS          string
	BatteryLife string
}

// Desktop Computer struct
type DesktopComputer struct {
	Brand    string
	CPU      string
	GPU      string
	RAM      string
	OS       string
	CaseType string
}

// Implement interface
func (n NotebookComputer) Run() {
	fmt.Printf("Running Notebook [%s, %s CPU, %s RAM, %s, Battery: %s]\n",
		n.Brand, n.CPU, n.RAM, n.OS, n.BatteryLife)
}

func (d DesktopComputer) Run() {
	fmt.Printf("Running Desktop [%s, %s CPU, %s GPU, %s RAM, %s, Case: %s]\n",
		d.Brand, d.CPU, d.GPU, d.RAM, d.OS, d.CaseType)
}

func main() {
	// สร้างคอมพิวเตอร์แต่ละประเภท
	notebook := NotebookComputer{
		Brand:       "Dell XPS",
		CPU:         "Intel Core i7",
		RAM:         "16GB",
		OS:          "Windows 11",
		BatteryLife: "10 hours",
	}

	desktop := DesktopComputer{
		Brand:    "Custom Build",
		CPU:      "AMD Ryzen 9",
		GPU:      "NVIDIA RTX 4080",
		RAM:      "32GB",
		OS:       "Windows 11 Pro",
		CaseType: "Mid Tower",
	}

	// ใช้ interface
	var computers []Computer
	computers = append(computers, notebook, desktop)

	// รันคอมพิวเตอร์แต่ละเครื่อง
	for _, c := range computers {
		c.Run()
	}
}
