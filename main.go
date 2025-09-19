package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
)

func countBytes(filename string) (int64, error) {
	//open the file
	file, err := os.Open(filename)
	if err != nil {
		return 0, fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	bytes, err := io.Copy(io.Discard, file)
	if err != nil {
		return 0, fmt.Errorf("error reading file: %w", err)
	}

	return bytes, nil
}

func countLines(filename string) (int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return 0, fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	var lines int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines++
	}
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("error reading file: %w", err)
	}

	return lines, nil
}

func wordCount(filename string) (int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return 0, fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	var words int
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		words++
	}
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("error reading file: %w", err)
	}

	return words, nil
}

func countChars(filename string) (int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanRunes)

	charCount := 0
	for scanner.Scan() {
		charCount++
	}

	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return charCount, nil
}

func main() {
	byteCountFile := flag.String("c", "", "count bytes of a files")
	lineCountFile := flag.String("l", "", "count lines of a file")
	wordCountFile := flag.String("w", "", "count words of a file")
	charCountFile := flag.String("m", "", "count characters of a file")

	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Println("Usage: go run main.go [-c | -l | -m] <file>")
		flag.PrintDefaults()
		os.Exit(1)
	}

	filename := args[0]

	if *byteCountFile != "" {
		bytes, err := countBytes(filename)
		if err != nil {
			log.Fatal("error counting bytes: ", err)
		}
		fmt.Printf("File %s has %d bytes\n", filename, bytes)
	} else if *lineCountFile != "" {
		lines, err := countLines(filename)
		if err != nil {
			log.Fatal("error counting lines: ", err)
		}
		fmt.Printf("File %s has %d lines\n", filename, lines)
	} else if *wordCountFile != "" {
		words, err := wordCount(filename)
		if err != nil {
			log.Fatal("error counting words: ", err)
		}
		fmt.Printf("File %s has %d words\n", filename, words)
	} else if *charCountFile != "" {
		chars, err := countChars(*charCountFile)
		if err != nil {
			log.Fatal("error counting characters: ", err)
		}
		fmt.Printf("File %s has %d characters\n", filename, chars)
	} else {
		lines, err := countLines(filename)
		if err != nil {
			log.Fatal("error counting lines: ", err)
		}
		//fmt.Printf("File %s has %d lines\n", filename, lines)

		words, err := wordCount(filename)
		if err != nil {
			log.Fatalf("error counting words: %v", err)
		}
		//fmt.Printf("File %s has %d words\n", filename, words)

		chars, err := countChars(filename)
		if err != nil {
			log.Fatalf("error counting characters: %v", err)
		}
		//fmt.Printf("File %s has %d characters\n", filename, chars)
		fmt.Printf("%8d %8d %8d %s\n", lines, words, chars, filename)
	}
}
