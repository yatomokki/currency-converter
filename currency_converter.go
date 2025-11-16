 
package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math"
	"net/http"
	"time"
)

type Rates struct {
	Base  string             `json:"base"`
	Rates map[string]float64 `json:"rates"`
	Date  string             `json:"date"`
}

func main() {
	url := "https://api.exchangerate.host/latest?base=USD"
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		fmt.Println("Ошибка получения данных")
		return
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	var data struct {
		Rates Rates `json:"rates"`
	}
	json.Unmarshal(body, &data)

	amount := 150.0
	from := "USD"
	to := "EUR"

	if rate, ok := data.Rates.Rates[to]; ok {
		converted := amount * rate
		fmt.Printf("%.2f %s = %.2f %s\n", amount, from, converted, to)
	} else {
		fmt.Println("Валюта не найдена")
	}
}
