package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	links := []string{
		"http://google.com",
		"http://amazon.com",
		"http://facebook.com",
		"http://golang.org",
	}
	c := make(chan string)
	for _, link := range links {
		// time.Sleep(5 * time.Second)
		go checkLink(link, c)
	}
	// for i := 0; i < len(links); i++ {
	// for {
	// 	// fmt.Println(<-c)
	// 	go checkLink(<-c, c)
	// }
	for l := range c {
		// go checkLink(l, c)
		// function literal in golang
		go func(link string) {
			time.Sleep(5 * time.Second)
			checkLink(link, c)
		}(l)
	}
	// fmt.Println(<-c)
	// fmt.Println(<-c)
	// fmt.Println(<-c)
	// fmt.Println(<-c)
	// fmt.Println(<-c)
	// fmt.Println(<-c)
}
func checkLink(link string, c chan string) {
	// time.Sleep(5*time.Second)
	_, err := http.Get(link)
	if err != nil {
		fmt.Println(link, " might be down")
		// c <- "Might be down I think"
		c <- link
		return
	}
	fmt.Println(link, " is up")
	// c <- "Yep its up"
	c <- link
}
