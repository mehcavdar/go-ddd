package simulate

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	nethttp "net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var hour int

func init() {
	hour = 0
}
func CreateProducts(productCode string, price int, stock int) {

	type Payload struct {
		ProductCode string `json:"ProductCode"`
		Price       int    `json:"Price"`
		Stock       int    `json:"Stock"`
	}

	data := Payload{productCode, price, stock}
	var payloadBytes, err = json.Marshal(data)
	if err != nil {
		// handle err
	}
	body := bytes.NewReader(payloadBytes)
	var req *nethttp.Request
	req, err = nethttp.NewRequest("POST", "http://localhost:8080/api/v1/products", body)
	if err != nil {
		// handle err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	res, err := nethttp.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("client: error making http request: %s\n", err)
		os.Exit(1)
	}
	fmt.Printf("client: got response!\n")
	fmt.Printf("client: status code: %d\n", res.StatusCode)

	resBody, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("client: could not read response body: %s\n", err)
		os.Exit(1)
	}
	fmt.Printf("client: response body: %s\n", resBody)
	fmt.Printf("Product created; code %s, price %d, stock %d\n", productCode, price, stock)

	time.Sleep(time.Millisecond * 3000)
}
func GetProductInfo(productCode string) {

	req, err := nethttp.NewRequest("GET", "http://localhost:8080/api/v1/products/"+productCode, nil)
	if err != nil {
		// handle err
	}
	req.Header.Set("Accept", "application/json")

	res, err := nethttp.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("client: could not read response body: %s\n", err)
		os.Exit(1)
	}
	body, err := io.ReadAll(res.Body)
	fmt.Printf("client: response body: %v\n", string(body))
	time.Sleep(time.Millisecond * 3000)
}
func CreateOrder(productCode string, quantity int) {

	type Payload struct {
		ProductID string `json:"ProductID"`
		Quantity  int    `json:"Quantity"`
	}

	data := Payload{productCode, quantity}
	payloadBytes, err := json.Marshal(data)
	if err != nil {
		// handle err
	}
	body := bytes.NewReader(payloadBytes)

	req, err := nethttp.NewRequest("POST", "http://localhost:8080/api/v1/orders", body)
	if err != nil {
		// handle err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	res, err := nethttp.DefaultClient.Do(req)
	if err != nil {
		// handle err
	}
	defer res.Body.Close()
	fmt.Printf("Order created; product %s, quantity %d\n", productCode, quantity)
	time.Sleep(time.Millisecond * 3000)

}
func CreateCampaign(campaignCode string, productCode string, duration int, PriceManipulationLimit int,
	TargetSalesCount int) {

	type Payload struct {
		CampaignCode           string `json:"CampaignCode"`
		ProductCode            string `json:"ProductCode"`
		Duration               int    `json:"Duration"`
		PriceManipulationLimit int    `json:"PriceManipulationLimit"`
		TargetSalesCount       int    `json:"TargetSalesCount"`
	}

	data := Payload{
		// fill struct
	}
	payloadBytes, err := json.Marshal(data)
	if err != nil {
		// handle err
	}
	body := bytes.NewReader(payloadBytes)

	req, err := nethttp.NewRequest("POST", "http://localhost:8080/api/v1/campaigns", body)
	if err != nil {
		// handle err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	res, err := nethttp.DefaultClient.Do(req)
	if err != nil {
		// handle err
	}
	defer res.Body.Close()

	fmt.Printf("Campaign created; name %s, product %s, duration %d,\n\nlimit %d, target sales count %d\n", campaignCode,
		productCode, duration, PriceManipulationLimit, TargetSalesCount)
	time.Sleep(time.Millisecond * 3000)

}

func GetCampaignInfo(campaignCode string) {
	req, err := nethttp.NewRequest("GET", "http://localhost:8080/api/v1/campaigns/"+campaignCode, nil)
	if err != nil {
		// handle err
	}
	req.Header.Set("Accept", "application/json")

	res, err := nethttp.DefaultClient.Do(req)
	if err != nil {
		// handle err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)

	fmt.Printf("client: response body: %s\n", string(body))
	time.Sleep(time.Millisecond * 3000)
}

func IncreaseTime(add int) {

	fmt.Printf("%d:%d:%d", hour+add, 0, 0)
}

func ReadCommandFile(filesOpen string) {
	// open the file using Open() function from os library
	file, err := os.Open(filesOpen)
	if err != nil {
	}

	var commands = map[string]interface{}{
		"create_product":    CreateProducts,
		"get_product_info":  GetProductInfo,
		"create_order":      CreateOrder,
		"create_campaign":   CreateCampaign,
		"get_campaign_info": GetCampaignInfo,
		"increase_time":     IncreaseTime,
	}
	// read the file line by line using a scanner
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		//Print the line
		fmt.Println(scanner.Text())

		command := strings.Split(scanner.Text(), " ")
		switch command[0] {
		case "create_product":
			price, _ := strconv.Atoi(command[2])
			stock, _ := strconv.Atoi(command[3])
			commands[command[0]].(func(string, int, int))(command[1], price, stock)
		case "get_product_info":
			commands[command[0]].(func(string))(command[1])
		case "create_order":
			quantity, _ := strconv.Atoi(command[2])
			commands[command[0]].(func(string, int))(command[1], quantity)
		case "create_campaign":
			duration, _ := strconv.Atoi(command[2])
			priceManipulation, _ := strconv.Atoi(command[3])
			targetSalesCount, _ := strconv.Atoi(command[4])
			commands[command[0]].(func(string, string, int, int, int))(command[1], command[2], duration, priceManipulation, targetSalesCount)
		case "get_campaign_info":
			commands[command[0]].(func(string))(command[1])
		case "increase_time":
			time, _ := strconv.Atoi(command[1])
			commands[command[0]].(func(int))(time)
		}

	}
	// check for the error that occurred during the scanning

	if err := scanner.Err(); err != nil {

	}

	// Close the file at the end of the program
	file.Close()

}
