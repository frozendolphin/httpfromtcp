package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main(){
	file, err := os.Open("./messages.txt")
	if err != nil {
		fmt.Errorf("Error: %v", err)
		os.Exit(1)
	}
	defer file.Close()

	eight := make([]byte, 8)
	var cline string

	for {

		_, err := file.Read(eight)
		if err == io.EOF {
			os.Exit(0)
		}
		if err != nil {
			fmt.Errorf("Error: %v", err)
			os.Exit(1)
		}

		newstr := string(eight)
		list := strings.Split(newstr, "\n")
		cline += list[0]
		if len(list) >= 2{
			fmt.Printf("read: %v\n", cline)
			cline = list[1]
		}
	}
}