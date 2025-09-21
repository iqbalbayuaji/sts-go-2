# Letter Counter Program

A simple Go program that counts the frequency of letters in text files.

## Features

- Reads all `.txt` files from the `inputs` folder
- Counts letter frequencies (case-insensitive)
- Ignores numbers, symbols, and special characters
- Displays results in a formatted output
- Includes comprehensive error handling

## How to Use

1. **Setup**: Make sure you have Go installed on your system
2. **Add text files**: Place your `.txt` files in the `inputs` folder
3. **Run the program**:
   ```bash
   go run main.go
   ```

## Output Format

For each file, the program displays:
```
filename.txt:
----------------
Statistik Huruf:
----------------
A:5
B:10
C:3
...
----------------
```

## Error Handling

The program handles various error scenarios:
- Missing `inputs` directory
- No `.txt` files found
- File reading errors
- Individual file processing errors (continues with other files)

## Sample Files

The repository includes sample text files in the `inputs` folder:
- `sample1.txt` - English text sample
- `sample2.txt` - Indonesian text sample  
- `numbers_and_symbols.txt` - Mixed content to test filtering

## Technical Details

- **Language**: Go 1.21+
- **Dependencies**: Standard library only
- **Letter counting**: Case-insensitive, alphabetically sorted output
- **File filtering**: Only processes `.txt` files
- **Unicode support**: Handles international characters properly
