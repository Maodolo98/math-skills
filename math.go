package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strconv"
)

func main() {
	ma := os.Args[1:]
	if len(ma) != 1 {
		return
	} else {
		s := ma[0]
		t := Open_Read_File(s)
		numbers := String_to_Float64(t)
		average := Round(Average(numbers))
		median := Round(Median(numbers))
		variance := Round(Variance(numbers))
		standard_dev := Round(Standard_Dev(numbers))
		fmt.Println("Average: ", average)
		fmt.Println("Median: ", median)
		fmt.Println("Variance: ", variance)
		fmt.Println("Standard Deviation: ", standard_dev)
	}
}
func Open_Read_File(s string) []string {

	readFile, err := os.Open(s)
	if err != nil {
		log.Fatal(err)
	}
	fileScanner := bufio.NewScanner(readFile)
	fileScanner.Split(bufio.ScanLines)
	var tab []string
	for fileScanner.Scan() {
		tab = append(tab, fileScanner.Text())
	}
	if len(tab) == 0 {
		fmt.Println("le fichier est vide")
		os.Exit(0)
	}

	return tab
}
func String_to_Float64(s []string) []float64 {
	var tabfloat64 []float64
	for _, val := range s {
		nbr, err := strconv.Atoi(val)
		if err != nil {
			fmt.Println(err.Error())
			os.Exit(0)
		}
		if err == nil {
			tabfloat64 = append(tabfloat64, float64(nbr))

		}
	}
	return tabfloat64
}
func Average(tab []float64) float64 {
	somme := Sum(tab)
	Average := somme / float64(len(tab))
	return Average
}
func Sum(tab []float64) float64 {
	sum := 0.0
	for i := 0; i < len(tab); i++ {
		sum += tab[i]
	}
	return sum
}
func Median(tab []float64) float64 {
	sort.Float64s(tab)
	var median float64
	if len(tab)%2 == 1 {
		i := len(tab) / 2
		median = tab[i]
	} else {
		i := len(tab) / 2
		median = (tab[i-1] + tab[i]) / 2

	}
	return median
}
func Variance(tab []float64) float64 {
	sum_des_dif := 0.0
	moyenne := Average(tab)

	for _, val := range tab {
		n := val - moyenne
		sum_des_dif += math.Pow(n, 2)
	}
	variance := sum_des_dif / float64(len(tab))
	if variance < 0 {
		return 0
	}
	return variance
}
func Standard_Dev(tab []float64) float64 {
	vari := Variance(tab)
	return math.Sqrt(vari)
}
func Round(val float64) int {
	mod := math.Mod(val, 1)
	if mod <= 0.5 {
		return int(val - mod)
	} else {
		return int(val - mod + 1)
	}
}
