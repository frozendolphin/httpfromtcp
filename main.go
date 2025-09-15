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
	ch := getLinesChannel(file)
	for line := range ch {
		fmt.Printf("read: %v\n", line)
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {

	msgs := make(chan string)
	eight := make([]byte, 8)
	var cline string

	go func() {
		defer close(msgs)
		defer f.Close()
		for {
			n, err := f.Read(eight)
			if err == io.EOF {
				break
			}
			if err != nil {
				fmt.Errorf("Error: %v", err)
				break
			}

			newstr := string(eight[:n])
			list := strings.Split(newstr, "\n")
			for i := 0; i < len(list)-1; i++{
				msgs <- cline + list[i]
				cline = ""
			}
			cline += list[len(list) - 1]
		}
	}()
	return msgs
}