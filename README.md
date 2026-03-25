# weather-cli

CLI alat za provjeru trenutnog vremena i 5-dnevne prognoze, napisan u Go-u.

## Demo

```
$ weather Zagreb
📍 Zagreb
🌤  vedro
🌡  17.8°C  (osjet: 16.5°C)
💧 Vlaga: 32%
💨 Vjetar: 5.1 m/s

$ weather --forecast Zagreb
📍 Prognoza za Zagreb
─────────────────────────────────────────────
Wed 25.03.      19.9°C  💧31%  💨3.3 m/s  vedro
Thu 26.03.       5.2°C  💧90%  💨7.4 m/s  umjerena kiša
Fri 27.03.       3.8°C  💧91%  💨8.3 m/s  umjerena kiša
Sat 28.03.      10.2°C  💧63%  💨3.9 m/s  oblačno
Sun 29.03.      14.0°C  💧38%  💨5.5 m/s  raštrkani oblaci
```

## Instalacija

### Preduvjeti

- Go 1.21+
- Besplatni API ključ s [openweathermap.org](https://openweathermap.org/api)

### Koraci

```bash
git clone https://github.com/nbilic22/weather-cli
cd weather-cli
```

Napravi `.env` fajl:

```
OWM_API_KEY=tvoj_api_kljuc
```

Build:

```bash
go build -o weather.exe .   # Windows
go build -o weather .        # Linux / macOS
```

Ili instaliraj globalno:

```bash
go install github.com/nbilic22/weather-cli@latest
```

## Korištenje

```bash
# Trenutno vrijeme
weather <grad>

# 5-dnevna prognoza (podne svakog dana)
weather --forecast <grad>

# Primjeri
weather Zagreb
weather --forecast "New York"
weather London
```

## Struktura projekta

```
weather-cli/
├── main.go              # CLI logika, flag parsing
├── weather/
│   ├── client.go        # HTTP pozivi prema OpenWeatherMap API-ju
│   ├── client_test.go   # Unit testovi s mock HTTP serverom
│   └── types.go         # Struct-ovi za JSON parsiranje
├── .env                 # API ključ (nije u repozitoriju)
├── .gitignore
└── go.mod
```

## Testovi

```bash
go test ./... -v
```

```
=== RUN   TestFetch_Success
--- PASS: TestFetch_Success (0.00s)
=== RUN   TestFetch_CityNotFound
--- PASS: TestFetch_CityNotFound (0.00s)
=== RUN   TestFetch_ServerDown
--- PASS: TestFetch_ServerDown (0.01s)
PASS
ok      github.com/nbilic22/weather-cli/weather
```

Testovi koriste `httptest` mock server — pravi API se ne poziva.

## Tehnologije

- [Go](https://golang.org/) — jezik
- [OpenWeatherMap API](https://openweathermap.org/api) — izvor podataka
- [godotenv](https://github.com/joho/godotenv) — učitavanje `.env` fajla
- `net/http` — HTTP klijent (standardna biblioteka)
- `net/http/httptest` — mock server za testove (standardna biblioteka)

## Licenca

MIT
