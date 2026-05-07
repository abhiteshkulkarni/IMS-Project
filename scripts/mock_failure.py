#!/usr/bin/env python3
"""
Mock data script to simulate RDBMS (PostgreSQL) outage followed by MCP (MongoDB) failure.
Generates signals, then kills the DB services in Docker to test resilience.
"""

import requests
import time
import json
import signal
import sys

API_BASE = "http://localhost:8080"
COMPONENT_ID = "comp-failure-test"

def generate_signals(count, component_id):
    """Send count signals to the ingestion API."""
    url = f"{API_BASE}/ingest"
    for i in range(count):
        payload = {
            "component_id": component_id,
            "payload": f"error signal {i}"
        }
        try:
            resp = requests.post(url, json=payload, timeout=2)
            if resp.status_code != 200:
                print(f"Signal {i}: status {resp.status_code}")
        except Exception as e:
            print(f"Signal {i} failed: {e}")
    print(f"Sent {count} signals for component {component_id}")

def simulate_rdbms_outage():
    """Stop the PostgreSQL container to simulate outage."""
    print("\n--- Simulating RDBMS (PostgreSQL) outage ---")
    # Stop the postgres container
    import subprocess
    result = subprocess.run(["docker", "stop", "ims-postgres"], capture_output=True, text=True)
    print(result.stdout if result.stdout else result.stderr)
    print("PostgreSQL container stopped. System should degrade gracefully.")
    # Wait a bit
    time.sleep(5)
    # Try to send signals; they should still be stored in MongoDB (Data Lake)
    generate_signals(10, COMPONENT_ID + "-after-pg-outage")
    print("Signals sent during outage. Check backend logs for errors.")

def simulate_mcp_failure():
    """Stop the MongoDB container to simulate MCP (NoSQL store) failure."""
    print("\n--- Simulating MCP (MongoDB) failure ---")
    import subprocess
    result = subprocess.run(["docker", "stop", "ims-mongo"], capture_output=True, text=True)
    print(result.stdout if result.stdout else result.stderr)
    print("MongoDB container stopped. System should rely on cache or reject ingestion.")
    time.sleep(5)
    generate_signals(10, COMPONENT_ID + "-after-mongo-outage")
    print("Signals sent after MongoDB down. Check backend behavior.")

def restore_services():
    """Restart the stopped services."""
    print("\n--- Restoring services ---")
    import subprocess
    subprocess.run(["docker", "start", "ims-postgres"], capture_output=True)
    subprocess.run(["docker", "start", "ims-mongo"], capture_output=True)
    print("Services restarted.")

def main():
    print("Mock Failure Script for IMS")
    print("============================")
    print("This script assumes Docker Compose stack is running.")
    print("It will generate signals, then simulate PostgreSQL outage, then MongoDB outage.")
    print("Press Ctrl+C to abort at any time.\n")

    # Phase 1: Normal operation
    print("Phase 1: Normal signal ingestion")
    generate_signals(100, COMPONENT_ID)
    time.sleep(2)

    # Phase 2: RDBMS outage
    simulate_rdbms_outage()

    # Phase 3: MCP failure (after RDBMS maybe restored or not)
    # First restore RDBMS to see effect of MCP failure alone
    print("\nRestoring RDBMS before simulating MCP failure...")
    import subprocess
    subprocess.run(["docker", "start", "ims-postgres"], capture_output=True)
    time.sleep(5)

    simulate_mcp_failure()

    # Restore all
    restore_services()

    print("\n--- Test complete ---")
    print("Check the backend logs for:")
    print(" - Errors when PostgreSQL is down (should still accept signals into MongoDB)")
    print(" - Errors when MongoDB is down (should still create WorkItems if possible)")
    print(" - Health endpoint behavior during outages")

if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        print("\nAborted by user.")
        sys.exit(1)
