package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type SensorData struct {
	DeviceID string  `json:"device_id"`
	Metric   string  `json:"metric"`
	Value    float64 `json:"value"`
	TS       int64   `json:"ts"`
}

func main() {
	opts := mqtt.NewClientOptions().AddBroker("tcp://localhost:1883")
	opts.SetClientID("sensor-simulator")

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	metrics := []string{"temperature", "voltage", "airflow", "contact"}

	for {
		for _, m := range metrics {
			data := SensorData{
				DeviceID: "dev01",
				Metric:   m,
				Value:    generateValue(m),
				TS:       time.Now().Unix(),
			}

			payload, _ := json.Marshal(data)
			topic := fmt.Sprintf("factory/%s/%s", data.DeviceID, data.Metric)

			client.Publish(topic, 1, false, payload)
		}

		time.Sleep(2 * time.Second)
	}
}

func generateValue(metric string) float64 {
	switch metric {
	case "temperature":
		return 20 + rand.Float64()*10
	case "voltage":
		return 100 + rand.Float64()*10
	case "airflow":
		return rand.Float64() * 5
	case "contact":
		if rand.Intn(2) == 0 {
			return 0
		}
		return 1
	default:
		return 0
	}
}
