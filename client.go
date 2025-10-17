package main

import (
	"fmt"
	"io"
	"net/http"
	"encoding/json"
)

func main() {

	// Create a new Http client
	client := &http.Client{}

	// response, err :=client.Get("https://jsonplaceholder.typicode.com/posts/1")
	response, err :=client.Get("https://swapi.dev/api/people/1")
	if err != nil {
		fmt.Println("Error making GET request:", err)
		return
	}
	defer response.Body.Close()

	// Read and print the response body
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return
	}

	var data map[string]interface{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		fmt.Println("Error unmarshalling response body:", err)
		return
	}
	fmt.Println("Name:", data["name"])
	fmt.Println("Height:", data["height"])
	fmt.Println("Mass:", data["mass"])
	fmt.Println("Hair Color:", data["hair_color"])
	fmt.Println("Skin Color:", data["skin_color"])
	fmt.Println("Eye Color:", data["eye_color"])
	fmt.Println("Birth Year:", data["birth_year"])
	fmt.Println("Gender:", data["gender"])
	fmt.Println("Homeworld:", data["homeworld"])
	fmt.Println("Films:", data["films"])
	fmt.Println("Species:", data["species"])
}