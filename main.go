package main

import (
	"fmt"
	"price_calculator/packages/filemanager"
	"price_calculator/packages/prices"
)

func main() {
	taxRates := []float64{0, 0.07, 0.1, 0.15}
	doneChans := make([]chan bool, len(taxRates))
	errorChans := make([]chan error, len(taxRates))

	for index, tax := range taxRates {
		doneChans[index] = make(chan bool)
		errorChans[index] = make(chan error)
		fm := filemanager.NewFileManager("prices.txt", fmt.Sprintf("./results/result_0%v.json", index))
		taxJobCalculator := prices.NewTaxIncludedPriceJob(tax, *fm)
		go taxJobCalculator.Process(doneChans[index], errorChans[index])

		fmt.Println("finishing...")

		// if err != nil {
		// 	fmt.Println("Could not process job: ")
		// 	fmt.Println(err)
		// }

	}

	for index := range taxRates {

		select {
		case err := <-errorChans[index]:
			if err != nil {
				fmt.Println("Could not process job: ")
				fmt.Println(err)
			}
		case <-doneChans[index]:
			fmt.Println("Done!")
		}

	}

	fmt.Println("Finished Job Procces!")


}
