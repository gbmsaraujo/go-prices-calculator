# Price Calculator 💰

A Go application that calculates tax-included prices from a list of base prices and generates JSON reports for different tax rates.

## 📋 Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Project Structure](#project-structure)
- [Installation](#installation)
- [Usage](#usage)
- [Input Format](#input-format)
- [Output Format](#output-format)
- [Example](#example)
- [Development](#development)
- [Contributing](#contributing)

## 🔍 Overview

This application reads a list of prices from a text file, applies different tax rates (0%, 7%, 10%, 15%), and generates JSON files containing both the original and tax-included prices for each tax rate.

## ✨ Features

- 📂 **File-based Input**: Reads prices from `prices.txt`
- 💸 **Multiple Tax Rates**: Calculates for 0%, 7%, 10%, and 15% tax rates
- 📊 **JSON Output**: Generates structured JSON reports
- 🏗️ **Modular Architecture**: Clean separation of concerns with dedicated packages
- 🛡️ **Error Handling**: Comprehensive error handling throughout the application

## 📁 Project Structure

```
price_calculator/
├── main.go                    # Application entry point
├── go.mod                     # Go module definition
├── prices.txt                 # Input file with base prices
├── packages/
│   ├── conversion/            # Data conversion utilities
│   │   └── conversion.go
│   ├── filemanager/           # File I/O operations
│   │   └── filemanager.go
│   └── prices/               # Price calculation logic
│       └── prices.go
└── results/                  # Generated JSON output files
    ├── result_00.json        # 0% tax rate
    ├── result_01.json        # 7% tax rate
    ├── result_02.json        # 10% tax rate
    └── result_03.json        # 15% tax rate
```

## 🚀 Installation

### Prerequisites

- Go 1.24.5 or higher
- Git (optional, for cloning)

### Setup

1. **Clone or download the project:**
   ```bash
   git clone <repository-url>
   cd price_calculator
   ```

2. **Initialize Go module (if needed):**
   ```bash
   go mod tidy
   ```

3. **Verify installation:**
   ```bash
   go version
   ```

## 🎯 Usage

### Basic Usage

1. **Prepare your input file:**
   Create or modify `prices.txt` with your base prices (one per line)

2. **Run the application:**
   ```bash
   go run main.go
   ```

3. **Check results:**
   The application will generate JSON files in the `results/` directory

### Advanced Usage

```bash
# Build executable
go build -o price_calculator main.go

# Run executable
./price_calculator
```

## 📝 Input Format

Create a `prices.txt` file in the project root with one price per line:

```txt
9.99
10.49
15.89
12.00
```

**Requirements:**
- One price per line
- Decimal numbers (use dot as decimal separator)
- No currency symbols
- Empty lines are ignored

## 📤 Output Format

The application generates JSON files with the following structure:

```json
{
  "IOManager": {
    "InputFilePath": "prices.txt",
    "OutputFilePath": "./results/result_01.json"
  },
  "InputPrices": [9.99, 10.49, 15.89, 12.00],
  "TaxIncludedPrices": {
    "9.99": "10.69",
    "10.49": "11.22",
    "15.89": "17.00",
    "12.00": "12.84"
  }
}
```

### Output Files

| File | Tax Rate | Description |
|------|----------|-------------|
| `result_00.json` | 0% | Original prices (no tax) |
| `result_01.json` | 7% | Prices with 7% tax |
| `result_02.json` | 10% | Prices with 10% tax |
| `result_03.json` | 15% | Prices with 15% tax |

## 💡 Example

### Input (`prices.txt`):
```txt
9.99
10.49
15.89
12.00
```

### Output (`result_01.json` - 7% tax):
```json
{
  "IOManager": {
    "InputFilePath": "prices.txt",
    "OutputFilePath": "./results/result_01.json"
  },
  "InputPrices": [9.99, 10.49, 15.89, 12.00],
  "TaxIncludedPrices": {
    "9.99": "10.69",
    "10.49": "11.22", 
    "15.89": "17.00",
    "12.00": "12.84"
  }
}
```

## 🛠️ Development

### Package Overview

#### `conversion`
- **Purpose**: Data type conversions and JSON marshaling
- **Key Functions**:
  - `ConvertFloatToString()`: Format floats with specific decimal places
  - `ConvertStringSliceToFloatSlice()`: Parse text file to float slice
  - `ConvertToJson()`: Marshal structs to JSON

#### `filemanager`
- **Purpose**: File I/O operations
- **Key Functions**:
  - `ReadFile()`: Read input price file
  - `WriteFile()`: Write JSON results to file

#### `prices`
- **Purpose**: Price calculation and processing logic
- **Key Functions**:
  - `Process()`: Main processing pipeline
  - `LoadData()`: Load and parse price data
  - `NewTaxIncludedPriceJob()`: Constructor for price calculator

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./packages/conversion
```

### Code Style

This project follows standard Go conventions:
- Use `gofmt` for formatting
- Follow effective Go guidelines
- Use meaningful variable names
- Add comments for exported functions

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines

- Write tests for new features
- Follow Go best practices
- Update documentation for significant changes
- Ensure all tests pass before submitting

## 📄 License

This project is part of a Go learning challenge. Feel free to use and modify for educational purposes.

## 🐛 Troubleshooting

### Common Issues

**Error: "no such file or directory"**
- Ensure `prices.txt` exists in the project root
- Check file permissions

**Error: "invalid price format"**
- Verify prices are valid decimal numbers
- Check for extra spaces or invalid characters

**Error: "failed to create results directory"**
- Ensure write permissions in project directory
- Create `results/` directory manually if needed

---

**Happy Calculating!** 🎉
