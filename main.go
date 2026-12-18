package main

import (
	"time"
	"fmt"
)

func main() {


	currentTime := time.Now()
	fmt.Println("current time :", currentTime)
	fmt.Println("weird truncaete :", time.Now().Truncate(5 * time.Minute))
}
