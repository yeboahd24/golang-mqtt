package main

import (
	"fmt"
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	fmt.Println("Starting dashboard")
	opts := mqtt.NewClientOptions().AddBroker("tcp://localhost:1883").SetClientID("dashboard")
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}
	fmt.Println("Dashboard connected to broker")
	defer client.Disconnect(250)

	messageHandler := func(client mqtt.Client, msg mqtt.Message) {
		fmt.Println(msg.Topic() + ": " + string(msg.Payload()))
	}
	client.Subscribe("temperature", 1, messageHandler)

	for {
		token := client.Subscribe("temperature", 1, nil)
		if token.Wait() && token.Error() != nil {
			log.Fatal(token.Error())
			// panic(token.Error())
		}
	}
}
