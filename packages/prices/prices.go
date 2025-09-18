package prices

import (
	"errors"
	"fmt"
	"price_calculator/packages/conversion"
	"price_calculator/packages/filemanager"
)

type taxIncludedPricesType map[string]string

type taxIncludedPriceJob struct {
	IOManager         filemanager.FileManager
	InputPrices       []float64
	taxRate           float64
	TaxIncludedPrices taxIncludedPricesType
}

func (job *taxIncludedPriceJob) Process(index int) {
	err := job.LoadData()

	if err != nil {
		fmt.Println(err)
		return
	}

	result := make(taxIncludedPricesType)

	for _, price := range job.InputPrices {
		priceStrConv := conversion.ConvertFloatToString(price, 2)
		result[priceStrConv] = conversion.ConvertFloatToString(price*(1+job.taxRate), 2)
	}

	job.TaxIncludedPrices = result

	jsonFile, err := conversion.ConvertToJson(job)

	if err != nil {
		fmt.Println(err)
		return
	}

	job.IOManager.WriteFile(jsonFile)
}

func (job *taxIncludedPriceJob) LoadData() error {

	file, err := job.IOManager.ReadFile()

	if err != nil {
		fmt.Println(err)
		return nil
	}

	strFile := string(file)
	pricesData, err := conversion.ConvertStringSliceToFloatSlice(strFile)

	if err != nil {
		return errors.New(conversion.ConvertSprintln(err))
	}

	job.InputPrices = pricesData

	return nil

}
func NewTaxIncludedPriceJob(taxRate float64, fm filemanager.FileManager) *taxIncludedPriceJob {
	return &taxIncludedPriceJob{
		taxRate:   taxRate,
		IOManager: fm,
	}
}
