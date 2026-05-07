#!/usr/bin/env bash
# Simple script to generate random signals for testing the IMS dashboard.
# Run in background: nohup ./scripts/generate_signals.sh &> /dev/null &

COMPONENTS="web-service api-service database redis-cache auth-service"
SIGNAL_TYPES="error latency memory cpu"
SLEEP_INTERVAL=0.1

echo "Starting signal generator at $(date)..."

count=0
while true; do
  # Pick random component
  set -- $COMPONENTS
  shift $((RANDOM % $# + 1))
  COMPONENT=$1

  # Pick random type
  set -- $SIGNAL_TYPES
  shift $((RANDOM % $# + 1))
  TYPE=$1

  TIMESTAMP=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  PAYLOAD="{\"component_id\":\"$COMPONENT\",\"signal_type\":\"$TYPE\",\"details\":{\"msg\":\"auto signal $count at $TIMESTAMP\"}}"

  curl -s -X POST http://localhost:8080/ingest \
    -H "Content-Type: application/json" \
    -d "$PAYLOAD" >/dev/null 2>&1

  count=$((count + 1))

  # Print progress every 50 signals
  if [ $((count % 50)) -eq 0 ]; then
    echo "[$(date +%H:%M:%S)] Sent $count signals"
  fi

  sleep $SLEEP_INTERVAL
done
