package main

import (
    "fmt"
    "os"
)

func main() {
    path := "messages.txt"
    fh, err := os.Open(path)
    if err != nil {
        fmt.Errorf("unable to open file: %v", err)
        return
    }
    defer fh.Close()
    chunk := make([]byte, 8)
    var readBytes int
    for ;; {
        readBytes, err = fh.Read(chunk)
        if err != nil {
            fmt.Errorf("error during file read: %v", err)
            return
        }
        if readBytes == 0 {
            break
        }
        fmt.Printf("read: %s\n", string(chunk))
    }
}
