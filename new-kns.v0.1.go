package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"
)
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Enter namespace")
	scanner.Scan()

	bublik := scanner.Text()

	clean := strings.TrimSpace(bublik)
	fmt.Print("Ebatorya", clean)
	
}