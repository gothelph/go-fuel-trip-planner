// Estimate fuel and its cost for one trip.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
)

func valid(value, lowest, highest float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= lowest && value <= highest
}

func main() {
	distance := flag.Float64("distance", -1, "trip length in km (0..1000000), required")
	consumption := flag.Float64("consumption", 7, "liters per 100 km (greater than 0, at most 1000)")
	price := flag.Float64("price", -1, "price per liter (0..1000000), required")
	reserve := flag.Float64("reserve", 10, "extra fuel percentage (0..100)")
	flag.Parse()
	if flag.NArg() != 0 || !valid(*distance, 0, 1e6) || !valid(*consumption, 0, 1000) || *consumption == 0 || !valid(*price, 0, 1e6) || !valid(*reserve, 0, 100) {
		fmt.Fprintln(os.Stderr, "Invalid parameters. Run with -h for ranges; -distance and -price are required.")
		os.Exit(1)
	}
	fuel := *distance * *consumption / 100
	extra := fuel * *reserve / 100
	total := fuel + extra
	pricePerLiter := *price
	fmt.Printf("Distance: %.2f km\nConsumption: %.2f L/100 km\n", *distance, *consumption)
	fmt.Printf("Trip fuel: %.2f L\nReserve: %.2f L\nTotal fuel: %.2f L\n", fuel, extra, total)
	fmt.Printf("Cost without reserve: %.2f\nCost with reserve: %.2f\n", fuel*pricePerLiter, total*pricePerLiter)
}
