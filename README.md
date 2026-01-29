# ASCII Art Generator (Go)

This project converts a text string into ASCII art using a banner file (such as `standard`). Each character in the input is mapped to a block of ASCII art stored in the banner file and rendered line by line.

---

## Project Structure

```
.
├── main.go        # Program entry point
├── asciiart.go    # ASCII art rendering logic
├── standard       # Banner file (ASCII art font)
```

---

## How It Works (High Level)

1. The program reads a **banner file** that contains ASCII art representations of characters.
2. Each printable ASCII character (from space `32` to `~ 126`) occupies **9 lines** in the banner file:

   * 1 empty separator line
   * 8 lines of visible ASCII art
3. The input string is split into lines using `\\n`.
4. For each character in each line:

   * Its ASCII value is calculated
   * The corresponding block is extracted from the banner
   * Characters are printed side-by-side, row by row

---

## The `AsciiArt` Function

### Purpose

The `AsciiArt` function converts a string into ASCII art using a specified banner file.

### Function Signature

```go
func AsciiArt(input string, bannerFile string) string
```

### Parameters

* `input` – The text to convert into ASCII art. New lines are represented as `\\n`.
* `bannerFile` – Path to the banner file (e.g. `standard`).

### Return Value

* A `string` containing the ASCII art result.
* Returns an empty string if the banner file cannot be read.

---

### Implementation

```go
func AsciiArt(input string, bannerFile string) string {
	// Read banner file
	data, err := os.ReadFile(bannerFile)
	if err != nil {
		return ""
	}

	result := ""

	// Split banner file into lines
	lines := strings.Split(string(data), "\n")

	// Split input text by newline
	inputLines := strings.Split(input, "\\n")

	for _, textLine := range inputLines {
		// Handle empty lines
		if textLine == "" {
			result += "\n"
			continue
		}

		// Each character is 8 lines tall
		for row := 0; row < 8; row++ {
			for _, char := range textLine {
				asciiIndex := int(char) - 32
				bannerLine := asciiIndex*9 + row
				result += lines[bannerLine]
			}
			result += "\n"
		}
	}

	return result
}
```

---

## The `main` Function

### Purpose

The `main` function:

* Reads command-line arguments
* Validates input
* Calls `AsciiArt`
* Prints the generated ASCII art

---

### Implementation

```go
func main() {
	args := os.Args[1:]

	// Expect exactly one argument
	if len(args) != 1 {
		return
	}

	input := os.Args[1]

	output := AsciiArt(input, "standard")
	fmt.Println(output)
}
```

---

## Usage

### Run the Program

```bash
go run . "Hello"
```

### Example Output (shortened)

```
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
```

---

## Notes & Assumptions

* The banner file must follow the standard ASCII-art format (9 lines per character).
* Only printable ASCII characters (32–126) are supported.
* Invalid or missing banner files result in empty output.

---

## Testing

This project includes a dedicated test file to validate the behavior of the `AsciiArt` function under different conditions. The tests focus on **expected behavior**, not internal implementation details.

### Test File Purpose

The test file ensures that:

* Edge cases (empty input, invalid banner) are handled correctly
* Normal inputs (characters, words, numbers, symbols) produce output
* Newline handling works as intended

---

### Empty Input Test

```go
func TestAsciiArtEmptyInput(t *testing.T)
```

**What it checks:**

* Passing an empty string should still produce a newline
* Confirms graceful handling of empty input

---

### Single Character Test

```go
func TestAsciiArtSingleCharacter(t *testing.T)
```

**What it checks:**

* A single printable character (e.g. `A`) generates ASCII art
* Ensures the function does not return an empty string

---

### Word Input Test

```go
func TestAsciiArtWord(t *testing.T)
```

**What it checks:**

* Multiple characters are rendered side-by-side correctly
* Validates standard word rendering

---

### Input With Newline

```go
func TestAsciiArtWithNewLine(t *testing.T)
```

**What it checks:**

* Input containing `\\n` is split into multiple ASCII-art lines
* Ensures line breaks are preserved in output

---

### Multiple Newlines Test

```go
func TestAsciiArtMultipleNewLines(t *testing.T)
```

**What it checks:**

* Consecutive newlines are handled correctly
* Confirms empty lines are rendered as blank output lines

---

### Numbers and Symbols Test

```go
func TestAsciiArtNumbersAndSymbols(t *testing.T)
```

**What it checks:**

* Non-letter characters (digits and symbols) are supported
* Verifies correct ASCII index calculation

---

### Invalid Banner File Test

```go
func TestAsciiArtInvalidBanner(t *testing.T)
```

**What it checks:**

* If the banner file cannot be read, the function returns an empty string
* Confirms proper error handling without panic

---


 🚀
