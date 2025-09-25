package prices

import (
	"errors"
	"price_calculator/packages/conversion"
	"price_calculator/packages/filemanager"
)

type taxIncludedPricesType map[string]string

type taxIncludedPriceJob struct {
	IOManager         filemanager.FileManager `json:"-"`
	InputPrices       []float64               `json:"input_prices"`
	TaxRate           float64                 `json:"tax_rate"`
	TaxIncludedPrices taxIncludedPricesType   `json:"tax_included_price"`
}

func (job *taxIncludedPriceJob) Process(doneChan chan bool, errorChan chan error) {
	err := job.LoadData()

	if err != nil {
		errorChan <- err
		return 
	}

	result := make(taxIncludedPricesType)

	for _, price := range job.InputPrices {
		priceStrConv := conversion.ConvertFloatToString(price, 2)
		result[priceStrConv] = conversion.ConvertFloatToString(price*(1+job.TaxRate), 2)
	}

	job.TaxIncludedPrices = result

	jsonFile, err := conversion.ConvertToJson(job)

	if err != nil {
		errorChan <- err
		return 
	}

	errorChan <- job.IOManager.WriteFile(jsonFile)
	doneChan <- true

}

func (job *taxIncludedPriceJob) LoadData() error {

	file, err := job.IOManager.ReadFile()

	if err != nil {
		return err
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
		TaxRate:   taxRate,
		IOManager: fm,
	}
}
