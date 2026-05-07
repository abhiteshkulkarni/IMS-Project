#!/usr/bin/env python3
"""
Send mock signals to the ingestion API to populate the dashboard.
"""
import requests
import time
import random

API = "http://localhost:8080/ingest"
COMPONENTS = ['auth-service', 'payment-gateway', 'cache-server', 'db-primary', 'api-gateway']
ERRORS = ['timeout exceeded', 'connection refused', 'memory limit exceeded', 'disk full', 'permission denied', 'invalid input']

def send_signal(component_id, error=None):
    payload = {
        "component_id": component_id,
        "payload": {
            "error": error or random.choice(ERRORS),
            "severity": random.choice(["low", "medium", "high", "critical"]),
            "details": "Simulated error for testing purposes"
        }
    }
    try:
        resp = requests.post(API, json=payload, timeout=2)
        if resp.status_code != 202:
            print(f"Failed {component_id}: {resp.status_code}")
            return False
        print(f"Signal sent for {component_id}")
        return True
    except Exception as e:
        print(f"Error sending signal: {e}")
        return False

def generate_debounce_test():
    """Generate 100 signals for the same component to test debouncing."""
    print("\n--- Debounce Test: Sending 100 signals for 'debounce-test-component' ---")
    for i in range(100):
        send_signal('debounce-test-component', error='debounce test')
    print("Debounce test complete. Check dashboard for a single Work Item with 100 linked signals.")

def generate_various_signals(count=20):
    """Generate a mix of signals for different components."""
    print(f"\n--- Generating {count} various signals ---")
    for i in range(count):
        component = random.choice(COMPONENTS)
        send_signal(component)
        time.sleep(0.1)  # small delay to avoid overwhelming
    print("Various signals sent.")

def main():
    print("Mock Data Generator for IMS Dashboard")
    print("=" * 40)

    # Test 1: Debounce scenario
    generate_debounce_test()
    time.sleep(2)

    # Test 2: Mixed signals
    generate_various_signals(20)

    print("\n" + "=" * 40)
    print("All mock data sent!")
    print("Refresh your dashboard at http://localhost:3000 to see the data.")

if __name__ == "__main__":
    main()
