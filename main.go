package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/nbilic22/weather-cli/weather"
)

func main() {
	godotenv.Load()

	apiKey := os.Getenv("OWM_API_KEY")
	if apiKey == "" {
		log.Fatal("Nedostaje OWM_API_KEY.")
	}

	// Definiraj --forecast flag
	forecast := flag.Bool("forecast", false, "Prikaži prognozu za 5 dana")
	flag.Parse()

	// Ostatak argumenata je ime grada
	args := flag.Args()
	if len(args) == 0 {
		fmt.Println("Korištenje: weather [--forecast] <grad>")
		fmt.Println("Primjer:   weather Zagreb")
		fmt.Println("           weather --forecast Zagreb")
		os.Exit(1)
	}
	city := strings.Join(args, " ")

	if *forecast {
		showForecast(city, apiKey)
	} else {
		showCurrent(city, apiKey)
	}
}

func showCurrent(city, apiKey string) {
	data, err := weather.Fetch(city, apiKey)
	if err != nil {
		log.Fatalf("Greška: %v", err)
	}

	if len(data.Weather) == 0 {
		log.Fatal("API nije vratio podatke o vremenu.")
	}

	fmt.Printf("\n📍 %s\n", data.Name)
	fmt.Printf("🌤  %s\n", data.Weather[0].Description)
	fmt.Printf("🌡  %.1f°C  (osjet: %.1f°C)\n", data.Main.Temp, data.Main.FeelsLike)
	fmt.Printf("💧 Vlaga: %d%%\n", data.Main.Humidity)
	fmt.Printf("💨 Vjetar: %.1f m/s\n\n", data.Wind.Speed)
}

func showForecast(city, apiKey string) {
	data, err := weather.FetchForecast(city, apiKey)
	if err != nil {
		log.Fatalf("Greška: %v", err)
	}

	fmt.Printf("\n📍 Prognoza za %s\n", data.City.Name)
	fmt.Println(strings.Repeat("─", 45))

	// API vraća podatke svakih 3h — prikaži samo podne svakog dana
	seen := map[string]bool{}
	for _, item := range data.List {
		// DtTxt format: "2024-01-15 12:00:00"
		day := item.DtTxt[:10]    // "2024-01-15"
		hour := item.DtTxt[11:16] // "12:00"

		if hour != "12:00" {
			continue
		}
		if seen[day] {
			continue
		}
		seen[day] = true

		// Formatiraj datum u čitljivi oblik
		t, _ := time.Parse("2006-01-02", day)
		dayName := t.Format("Mon 02.01.")

		desc := ""
		if len(item.Weather) > 0 {
			desc = item.Weather[0].Description
		}

		fmt.Printf("%-14s %5.1f°C  💧%d%%  💨%.1f m/s  %s\n",
			dayName,
			item.Main.Temp,
			item.Main.Humidity,
			item.Wind.Speed,
			desc,
		)
	}
	fmt.Println()
}
