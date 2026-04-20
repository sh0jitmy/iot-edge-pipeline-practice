#!/bin/sh
curl -X DELETE http://localhost:9081/rules/passthrough || true
curl -X DELETE http://localhost:9081/streams/sensor_stream || true

curl -X POST http://localhost:9081/streams -d @streams.json
curl -X POST http://localhost:9081/rules -d @rules.json