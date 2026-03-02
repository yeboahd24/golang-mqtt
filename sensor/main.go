package main

import (
	"fmt"
	"math/rand"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Simulate temperature sensor
//  Note: QOS = Quality of Service
//        0 = At most once
//        1 = At least once
//        2 = Exactly once

func main() {
	fmt.Println("Starting sensor")
	opts := mqtt.NewClientOptions().AddBroker("tcp://localhost:1883").SetClientID("temperature-sensor")
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}
	fmt.Println("Sennsor connected to broker")
	defer client.Disconnect(250)

	for {
		temp := 20 + rand.Intn(10)
		message := fmt.Sprintf("Temperature is %d", temp)
		token := client.Publish("temperature", 1, false, message)
		if token.Wait() && token.Error() != nil {
			panic(token.Error())
		}
		time.Sleep(time.Duration(temp) * time.Second)
	}
}
