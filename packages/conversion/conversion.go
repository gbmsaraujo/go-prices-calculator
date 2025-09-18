package conversion

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func ConvertFloatToString(value float64, decimalPlaces int) string {
	return strconv.FormatFloat(value, 'f', decimalPlaces, 64)
}
func ConvertStringSliceToFloatSlice(stringValues string) ([]float64, error) {
	var pricesData []float64
	stringLines := strings.Split(strings.TrimSpace(stringValues), "\n")

	for _, value := range stringLines {

		priceData, err := strconv.ParseFloat(value, 64)

		if err != nil {
			return nil, errors.New("error to convert string to float64")
		}

		pricesData = append(pricesData, priceData)

	}

	return pricesData, nil
}

func ConvertSprintln(value any) string {
	return fmt.Sprintln(value)
}

func ConvertToJson(data any) ([]byte, error) {

	result, err := json.Marshal(data)

	if err != nil {
		return nil, errors.New("error to convert to json")
	}

	return result, nil

}
