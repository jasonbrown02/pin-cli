package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Pin struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

type PinStore struct {
	Pins   []Pin `json:"pins"`
	NextID int   `json:"next_id"`
}

const (
	reset   = "\033[0m"
	bold    = "\033[1m"
	dim     = "\033[2m"
	yellow  = "\033[33m"
	cyan    = "\033[36m"
	green   = "\033[32m"
	red     = "\033[31m"
	magenta = "\033[35m"
)

func storeFile() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".pins.json")
}

func loadStore() PinStore {
	data, err := os.ReadFile(storeFile())
	if err != nil {
		return PinStore{NextID: 1}
	}
	var store PinStore
	if err := json.Unmarshal(data, &store); err != nil {
		return PinStore{NextID: 1}
	}
	return store
}

func saveStore(store PinStore) {
	data, _ := json.MarshalIndent(store, "", "  ")
	os.WriteFile(storeFile(), data, 0644)
}

func addPin(text string) {
	store := loadStore()
	pin := Pin{
		ID:        store.NextID,
		Text:      text,
		CreatedAt: time.Now(),
	}
	store.Pins = append(store.Pins, pin)
	store.NextID++
	saveStore(store)
	fmt.Printf("%s+%s pinned #%d: %s\n", green, reset, pin.ID, pin.Text)
}

func listPins() {
	store := loadStore()
	if len(store.Pins) == 0 {
		fmt.Printf("%sno pins%s\n", dim, reset)
		return
	}
	fmt.Printf("%s%s PINS %s%s\n", bold, yellow, reset, "")
	fmt.Println(strings.Repeat("─", 50))
	for _, p := range store.Pins {
		age := time.Since(p.CreatedAt)
		var ageStr string
		switch {
		case age < time.Minute:
			ageStr = "just now"
		case age < time.Hour:
			ageStr = fmt.Sprintf("%dm ago", int(age.Minutes()))
		case age < 24*time.Hour:
			ageStr = fmt.Sprintf("%dh ago", int(age.Hours()))
		default:
			ageStr = fmt.Sprintf("%dd ago", int(age.Hours()/24))
		}
		fmt.Printf(" %s#%d%s  %s  %s%s%s\n", cyan, p.ID, reset, p.Text, dim, ageStr, reset)
	}
	fmt.Println(strings.Repeat("─", 50))
}

func removePin(idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("%serror:%s not a valid pin number: %s\n", red, reset, idStr)
		os.Exit(1)
	}
	store := loadStore()
	found := false
	for i, p := range store.Pins {
		if p.ID == id {
			fmt.Printf("%s-%s unpinned #%d: %s\n", red, reset, p.ID, p.Text)
			store.Pins = append(store.Pins[:i], store.Pins[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		fmt.Printf("%serror:%s pin #%d not found\n", red, reset, id)
		os.Exit(1)
	}
	saveStore(store)
}

func clearPins() {
	store := PinStore{NextID: 1}
	saveStore(store)
	fmt.Printf("%scleared all pins%s\n", dim, reset)
}

func showPin(idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("%serror:%s not a valid pin number: %s\n", red, reset, idStr)
		os.Exit(1)
	}
	store := loadStore()
	for _, p := range store.Pins {
		if p.ID == id {
			fmt.Println(p.Text)
			return
		}
	}
	fmt.Printf("%serror:%s pin #%d not found\n", red, reset, id)
	os.Exit(1)
}

func printUsage() {
	fmt.Printf(`%spin%s - pin things in your terminal

%susage:%s
  pin <text>          save a pin
  pin list            show all pins
  pin show <id>       print just the pin text (for piping)
  pin rm <id>         remove a pin
  pin clear           remove all pins
  pin help            show this help
`, bold, reset, yellow, reset)
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		listPins()
		return
	}

	switch args[0] {
	case "list", "ls":
		listPins()
	case "rm", "remove", "del":
		if len(args) < 2 {
			fmt.Printf("%serror:%s provide a pin id to remove\n", red, reset)
			os.Exit(1)
		}
		removePin(args[1])
	case "clear":
		clearPins()
	case "show", "get":
		if len(args) < 2 {
			fmt.Printf("%serror:%s provide a pin id\n", red, reset)
			os.Exit(1)
		}
		showPin(args[1])
	case "help", "--help", "-h":
		printUsage()
	default:
		// Everything else is treated as text to pin
		text := strings.Join(args, " ")
		addPin(text)
	}
}
