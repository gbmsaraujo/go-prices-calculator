package main

import (
	"fmt"
	"price_calculator/packages/filemanager"
	"price_calculator/packages/prices"
)

func main() {
	taxRates := []float64{0, 0.07, 0.1, 0.15}
	for index, tax := range taxRates {
		fm := filemanager.NewFileManager("prices.txt", fmt.Sprintf("./results/result_0%v.json", index))
		taxJobCalculator := prices.NewTaxIncludedPriceJob(tax, *fm)
		err :=taxJobCalculator.Process(index)

		if err != nil {
			fmt.Println("Could not process job: ")
			fmt.Println(err)
		}

	}

}
