package main

import (
	"fmt"
	"net/http"
	"time"
)

func checkSites() {

	sites := []string{
		"google.com", "amazon.com", "facebook.com", "golang.org",
	}

	// create the channel
	c := make(chan string)
	for _, link := range sites {
		//create different threads
		go checkLink("http://"+link, c)

	}

	for l := range c {
		go func(link string) {
			time.Sleep(5 * time.Second)
			checkLink(link, c)
		}(l)
	}

}

func checkLink(link string, channel chan string) {
	//the blocking code. Please use Go routines
	_, err := http.Get(link)

	if err != nil {
		fmt.Println(link + " is DOWN ")
		channel <- link
	} else {
		fmt.Println(link + " is UP ")
		channel <- link
	}

}
