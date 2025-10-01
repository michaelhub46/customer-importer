# Interview Task

Package ```customerimporter``` reads from a CSV file and returns a sorted (data
structure of your choice) of email domains along with the number of customers
with e-mail addresses for each domain. 

* Initialise a new git repository and commit your changes.
* Fix/Extend the project so that it runs from the CLI and output the sorted domains to the terminal or to a file. 
* Any errors should be logged and handled.
* Tests should pass.
* Performance matters (this is only ~3k lines, but could be 1m lines or run on a small machine).
* You are free to refactor/create anything the demonstrates how you build code.

## CLI Usage

```bash
# Build
go build -o customer-importer.exe

# Run (output to terminal)
./customer-importer.exe
./customer-importer.exe -path="data.csv"

# Run (output to file)
./customer-importer.exe -out="results.csv"
./customer-importer.exe -path="data.csv" -out="results.csv"

# Help
./customer-importer.exe -help
```

**Options:**
- `-path` - Input CSV file (default: "./customers.csv")  
- `-out` - Output file (default: terminal output)

## What I did

Based on the interview requirements, I implemented the following improvements:

- **CLI Implementation**: Corrected command-line interface with `-path` and `-out` flags
- **Buffered I/O**: Implemented buffered reader for improved I/O performance when processing large files
- **Error Handling**: Added comprehensive error logging and handling throughout the application
- **Email Validation**: Enhanced email validation to handle invalid and malformed email addresses
- **Memory Optimization**: Pre-allocated data structures with estimated capacity to reduce memory allocations
- **Concurrent Processing**: Added concurrent processing capabilities for better performance on large datasets
- **Comprehensive Test Suite**: Updated test cases to cover edge cases including invalid emails and malformed data
