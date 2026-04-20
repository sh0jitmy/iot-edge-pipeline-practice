package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Input struct {
	DeviceID string  `json:"device_id"`
	Metric   string  `json:"metric"`
	Value    float64 `json:"value"`
	TS       int64   `json:"ts"`
}

type Inputs []Input

type Agg struct {
	Sum   float64
	Count int
	Max   float64
	Min   float64
}

var (
	store = make(map[string]*Agg)
	mu    sync.Mutex
)

func main() {

	go flushLoop()
	http.HandleFunc("/ingest", handler)
	log.Println("start :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}

func handler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var inputs Inputs
	if err := json.NewDecoder(r.Body).Decode(&inputs); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	for _, input := range inputs {
		k := makeKey(input.DeviceID, input.Metric, input.TS)
		mu.Lock()
		defer mu.Unlock()
		if _, ok := store[k]; !ok {
			store[k] = &Agg{
				Sum:   input.Value,
				Count: 1,
				Max:   input.Value,
				Min:   input.Value,
			}
			return
		} else {
			a := store[k]
			a.Sum += input.Value
			a.Count++
			if input.Value > a.Max {
				a.Max = input.Value
			}
			if input.Value < a.Min {
				a.Min = input.Value
			}
		}
	}
}

func flushLoop() {

	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		flush()
	}

}

func flush() {
	mu.Lock()
	defer mu.Unlock()
	now := time.Now().UTC().Truncate(time.Minute).Unix()
	var batch []map[string]interface{}
	for k, v := range store {
		device, metric, ts := parseKey(k)
		if ts >= now {
			continue
		}
		batch = append(batch, map[string]interface{}{
			"device_id": device,
			"metric":    metric,
			"avg":       v.Sum / float64(v.Count),
			"max":       v.Max,
			"min":       v.Min,
			"ts":        ts,
		})
		delete(store, k)
	}
	if len(batch) > 0 {
		upload(batch)
	}

}

const keySep = "|"

func makeKey(device, metric string, ts int64) string {
	t := time.Unix(ts, 0).UTC().Truncate(time.Minute)
	return strings.Join([]string{
		url.PathEscape(device),
		url.PathEscape(metric),
		strconv.FormatInt(t.Unix(), 10),
	}, keySep)
}

func parseKey(k string) (string, string, int64) {
	parts := strings.SplitN(k, keySep, 3)
	if len(parts) != 3 {
		return "", "", 0
	}

	device, err := url.PathUnescape(parts[0])
	if err != nil {
		device = parts[0]
	}

	metric, err := url.PathUnescape(parts[1])
	if err != nil {
		metric = parts[1]
	}

	ts, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return device, metric, 0
	}

	return device, metric, ts
}

func upload(data []map[string]interface{}) {
	body, _ := json.Marshal(data)

	ctx := context.Background()

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(os.Getenv("AWS_REGION")),
	)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.Region = os.Getenv("AWS_REGION")
		o.BaseEndpoint = aws.String(os.Getenv("AWS_ENDPOINT"))
		o.UsePathStyle = true
	})

	key := fmt.Sprintf("device_%s/date_%s/%d.json",
		data[0]["device_id"],
		time.Now().Format("2006-01-02"),
		time.Now().Unix(),
	)

	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(os.Getenv("S3_BUCKET")),
		Key:    aws.String(key),
		Body:   bytes.NewReader(body),
	})

	if err != nil {
		log.Println("upload error:", err)
	}
}
