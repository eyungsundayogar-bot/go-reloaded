# Go-reloaded Blue print
## main.go file

A simple Go command-line tool that reads an input file, processes its content through a transformation function, and writes the result to a specified output file.
How It Works

    Validation: Ensures exactly two command-line arguments are provided (input and output paths).
    Reading: Loads the content of the source file into memory.
    Transformation: Converts the file content to a string and passes it to a transform() function.
    Writing: Saves the transformed data to the destination file with 0644 permissions.

## Text Transformation Logic (process.go)

This process.go file contains the "brain" of the application, consisting of several functions designed to parse and clean up text strings based on specific tags and grammatical rules.

    Numerical Conversion (convertHexandBinToDecimal) Hex/Bin to Decimal: Scans for (hex) or (bin) tags. It takes the word immediately preceding the tag, converts it from base 16 or base 2 to a standard decimal string, and then removes the tag from the text.

    Case Formatting (applyCases) Single Word: Handles (up), (low), and (cap) to convert the previous word to uppercase, lowercase, or capitalized. Multiple Words: Handles specialized tags like (up, n). It looks at the number n provided and applies the casing change to the previous n words. The tags are deleted after the transformation is applied.

    Indefinite Articles (fixArticle) A vs. An: Automatically corrects "a" to "an" (or vice-versa) based on whether the following word starts with a vowel or the letter 'h'.

    Punctuation Cleanup (fixPunctuatio) Spacing: Uses Regex to find punctuation marks (like , . ! ?) that have spaces before them and moves them directly next to the preceding word.

    Quote Fixing (fixQuotes) Smart Quotes: Trims whitespace inside single quotes so that the content is hugged tightly by the quotation marks (e.g., ' word ' becomes 'word').

## The process_text.go

This transform function acts as the central pipeline that connects my CLI (main.go) to my logic (process.go).

## The process_test.go

This test.go file provides Unit Tests to ensure that every transformation rule works exactly as intended.

## The sample.txt

The sample.txt serves as the raw input file that contains the unformatted words my program is designed to "clean up."

## The result.txt

The result.txt is the final output words, cleaned up by my process.go file.

## Go Module Configuration (go.mod)

The go.mod file is the root manifest of the project. It defines the module's identity and ensures the Go toolchain treats all your .go files as a single, cohesive unit.