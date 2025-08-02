package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter Text: ")
	inputText, _ := reader.ReadString('\n')
	inputText = strings.TrimSpace(inputText)

	fmt.Println("Enter '1' to Encode or '2' to decode: ")
	option, _ := reader.ReadString('\n')
	option = strings.TrimSpace(strings.ToLower(option))

	switch option {
	case "1":
		encodedData := base64.StdEncoding.EncodeToString([]byte(inputText))
		fmt.Println("Encoded:", encodedData)
	case "2":
		decodedData, err := base64.StdEncoding.DecodeString(inputText)
		if err != nil {
			fmt.Println("Error decoding:", err)
			return
		}
		fmt.Println("Decoded: ", string(decodedData))
	default:
		fmt.Println("Invalid option. Key in either '1' or '2'.")
	}
}
