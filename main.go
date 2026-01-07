package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/joho/godotenv"

	"github.com/fogleman/gg"
	"golang.org/x/sys/windows"
)

type WalletBalanceCoin struct {
	CoinID   string  `json:"coinId"`
	Amount   float64 `json:"amount"`
	Price    float64 `json:"price"`
	Name     string  `json:"name"`
	Symbol   string  `json:"symbol"`
	Chain    string  `json:"chain"`
	ImgURL   string  `json:"imgUrl"`
	Rank     int     `json:"rank"`
	Volume   float64 `json:"volume"`
	PCh24h   float64 `json:"pCh24h"`
	Decimals int     `json:"decimals"`
}

type WalletBalancesResponse struct {
	Blockchain   string              `json:"blockchain"`
	Address      string              `json:"address"`
	ConnectionID string              `json:"connectionId"`
	Balances     []WalletBalanceCoin `json:"balances"`
}
type StarType int

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procGetSystemMetrics = user32.NewProc("GetSystemMetrics")
)

const (
	EmptyStar StarType = iota
	YellowStar
	RedStar
	PurpleStar
)

const SPI_SETDESKWALLPAPER = 0x0014

func GetScreenSize() (width, height int) {
	const SM_CXSCREEN = 0
	const SM_CYSCREEN = 1

	w, _, _ := procGetSystemMetrics.Call(uintptr(SM_CXSCREEN))
	h, _, _ := procGetSystemMetrics.Call(uintptr(SM_CYSCREEN))

	return int(w), int(h)
}

func setWallpaper(path string) error {
	user32 := windows.NewLazySystemDLL("user32.dll")
	proc := user32.NewProc("SystemParametersInfoW")

	pathPtr, _ := windows.UTF16PtrFromString(path)
	r, _, err := proc.Call(
		SPI_SETDESKWALLPAPER,
		0,
		uintptr(unsafe.Pointer(pathPtr)),
		0,
	)
	if r == 0 {
		return err
	}
	return nil
}

func generateNetworthImg(networth int, drawStars string) string {
	screenWidth, screenHeight := GetScreenSize()

	// Lines of text
	lines := []struct {
		text string
		size float64
	}{
		{"Networth ", 200},
		{formatUSD(networth), 200},
	}

	dc := gg.NewContext(screenWidth, screenHeight)

	// Background black
	dc.SetColor(color.Black)
	dc.Clear()

	// Text color green
	dc.SetRGB(0, 1, 0)

	// Calculate total text height for vertical centering
	totalHeight := 0.0
	for _, line := range lines {
		totalHeight += line.size * 1.2
	}

	y := float64(screenHeight)/2 - totalHeight/2
	for _, line := range lines {
		if err := dc.LoadFontFace("BebasNeue-Regular.ttf", line.size); err != nil {
			log.Fatalf("Could not load font: %v", err)
		}
		dc.DrawStringAnchored(line.text, float64(screenWidth)/2, y+line.size/2, 0.5, 0.5)
		y += line.size * 1.2
	}

	if drawStars == "true" {
		// Draw stars in top-right corner
		starSize := 20.0
		padding := 10.0
		stars := calculateStars(networth)
		for i, s := range stars {
			x := float64(screenWidth) - padding - starSize - float64(i%10)*(starSize+5)
			y := padding + float64(i/10)*(starSize+5)
			drawColoredStar(dc, x, y, starSize, s)
		}
	}

	outputFile := "output.png"
	if err := dc.SavePNG(outputFile); err != nil {
		log.Fatalf("Could not save image: %v", err)
	}

	absPath, err := filepath.Abs(outputFile)
	if err != nil {
		panic("Image not found")
	}
	return absPath
}

// Determine which stars to draw based on networth
func calculateStars(networth int) []StarType {
	stars := []StarType{}

	// Empty star if between 1k and 10k
	if networth >= 1000 && networth < 10000 {
		stars = append(stars, EmptyStar)
	}

	// Yellow stars for each 10k if below 100k
	if networth >= 10000 && networth < 100000 {
		count := networth / 10000
		for i := 0; i < count; i++ {
			stars = append(stars, YellowStar)
		}
	}

	// Red stars for each 100k if below 1M
	if networth >= 100000 && networth < 1000000 {
		count := networth / 100000
		for i := 0; i < count; i++ {
			stars = append(stars, RedStar)
		}
	}

	// Purple stars for each 1M if 1M or more
	if networth >= 1000000 {
		count := networth / 1000000
		for i := 0; i < count; i++ {
			stars = append(stars, PurpleStar)
		}
	}

	return stars
}

func drawColoredStar(dc *gg.Context, x, y, size float64, t StarType) {
	switch t {
	case EmptyStar:
		dc.SetRGB(1, 1, 0) // yellow outline
		dc.SetLineWidth(2)
		drawStarPath(dc, x, y, size)
		dc.Stroke()
	case YellowStar:
		dc.SetRGB(1, 1, 0)
		drawStarPath(dc, x, y, size)
		dc.Fill()
	case RedStar:
		dc.SetRGB(1, 0, 0)
		drawStarPath(dc, x, y, size)
		dc.Fill()
	case PurpleStar:
		dc.SetRGB(0.8, 0, 0.8)
		drawStarPath(dc, x, y, size)
		dc.Fill()
	}
}

func drawStarPath(dc *gg.Context, x, y, size float64) {
	dc.MoveTo(x, y-size/2)
	for i := 1; i <= 5; i++ {
		angle := float64(i) * 2 * gg.Radians(360/5)
		dx := size / 2 * math.Sin(angle)
		dy := size / 2 * math.Cos(angle)
		dc.LineTo(x+dx, y-dy)
	}
	dc.ClosePath()
}

func formatUSD(amount int) string {
	if amount == 0 {
		return "$0"
	}

	negative := false
	if amount < 0 {
		negative = true
		amount = -amount
	}

	parts := []string{}
	for amount > 0 {
		part := amount % 1000
		amount /= 1000
		if amount > 0 {
			parts = append([]string{fmt.Sprintf("%03d", part)}, parts...)
		} else {
			parts = append([]string{fmt.Sprintf("%d", part)}, parts...)
		}
	}

	result := strings.Join(parts, ",")
	if negative {
		result = "-" + result
	}

	return "$" + result
}

func getWalletNetWorth(apiKey string, wallet string, networks string) (float64, error) {
	client := &http.Client{}

	url := fmt.Sprintf("https://openapiv1.coinstats.app/wallet/balances?address=%s&networks=%s", wallet, networks)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Add("X-API-KEY", apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("API error: %s", string(body))
	}

	var data []WalletBalancesResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, err
	}

	// Calculate net worth
	netWorth := 0.0
	for _, wallet := range data {
		for _, coin := range wallet.Balances {
			netWorth += coin.Amount * coin.Price
		}
	}

	return netWorth, nil
}

func run(apiKey, wallet, networks, drawStars string) {
	netWorth, err := getWalletNetWorth(apiKey, wallet, networks)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	generateNetworthImg(int(netWorth), drawStars)
	//absPath := generateNetworthImg(int(netWorth), drawStars)
	//// Set as wallpaper
	//if err := setWallpaper(absPath); err != nil {
	//    log.Fatalf("Failed to set wallpaper: %v", err)
	//}

	fmt.Printf("Total net worth: $%.2f\n", netWorth)
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	apiKey := os.Getenv("API_KEY")
	wallet := os.Getenv("WALLET")
	drawStars := os.Getenv("DRAW_STARS")

	if apiKey == "" || wallet == "" {
		log.Fatal("API_KEY or WALLET not set in .env file")
	}
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	networks := "all"
	run(apiKey, wallet, networks, drawStars)

	for range ticker.C {
		run(apiKey, wallet, networks, drawStars)
	}
}
