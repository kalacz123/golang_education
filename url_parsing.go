package main

import (
	"fmt"
	"net/url"
)

func main() {

	// [schema://][userinfo@]host[:port][/path][?query][#fragment]

	// schema is the protocol of the URL
	// userinfo is the username and password of the URL
	// host is the domain name of the URL
	// port is the port number of the URL
	// path to the resource of the server
	// query is the query parameters of the URL
	// fragment is the fragment of the URL

	rawUrl := "https://example.com:8000/path?query=param#fragment"
	parsedUrl, err := url.Parse(rawUrl)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Scheme:", parsedUrl.Scheme)
	fmt.Println("Host:", parsedUrl.Host)
	fmt.Println("Port:", parsedUrl.Port())
	fmt.Println("Path:", parsedUrl.Path)
	fmt.Println("RawQuery:", parsedUrl.RawQuery)
	fmt.Println("Fragment:", parsedUrl.Fragment)

	rawUrl1 := "https://example.com/path?name=John&age=30#fragment"
	parsedUrl1, err := url.Parse(rawUrl1)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	queryParams := parsedUrl1.Query() // inside query we have a map of key-value pairs
	fmt.Println("QueryParams:", queryParams)
	fmt.Println("name:", queryParams.Get("name"))
	fmt.Println("age:", queryParams.Get("age"))

	//Building a URL
	baseUrl := &url.URL{
		Scheme: "https",
		Host: "example.com",
		Path: "/path",
	}
	query := baseUrl.Query()
	query.Set("name", "John")
	baseUrl.RawQuery = query.Encode()

	fmt.Println("BaseURL:", baseUrl.String())

	values := url.Values{}
	// add key-value pairs to the values map
	values.Add("name", "Jane")
	values.Add("age", "30")
	values.Add("city", "New York")
	values.Add("country", "USA")

	//Encode
	encodedQuery := values.Encode()

	fmt.Println("EncodedQuery:", encodedQuery)

	baseUrl2 := "https://example.com/search"
	fullUrl := baseUrl2 + "?" + encodedQuery
	fmt.Println("FullURL:", fullUrl)

}