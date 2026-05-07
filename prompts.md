# Master Prompt

Act as a Senior Staff Engineer. Your task is to build a mission-critical Incident Management System (IMS) with a React/HTMX frontend and an async backend. The system must handle high-volume signal ingestion of up to 10,000 signals/sec.

## Core Requirements to Implement

### Ingestion & Debouncing
- Create an API with a rate-limiter
- Implement logic where if 100 signals for the same 'Component ID' arrive within 10 seconds, only one Work Item is created, but all 100 signals are linked in a NoSQL store

### Data Architecture
- Use a NoSQL store as a 'Data Lake' for raw error payloads
- Use a Transactional RDBMS for structured Work Items and RCA records
- Implement a Redis/Hot-Path cache for the Real-time Dashboard state

### Design Patterns
- Strategy Pattern: Use this to swap alerting logic (e.g., P0 for RDBMS failure, P2 for Cache failure)
- State Pattern: Manage the incident lifecycle: OPEN → INVESTIGATING → RESOLVED → CLOSED

### Business Logic
- Mandatory RCA: Reject any attempt to move a Work Item to 'CLOSED' if the RCA object (Start/End times, Category, Fix Applied, Prevention Steps) is missing
- MTTR Calculation: Automatically calculate Mean Time To Repair based on the first signal's timestamp and the RCA submission time

### Observability
- Expose a /health endpoint and print throughput metrics (Signals/sec) to the console every 5 seconds

## Deliverables

- Backend: Async processing engine with the patterns mentioned above
- Frontend: A responsive dashboard with a Live Feed and an Incident Detail view
- Deployment: A docker-compose.yaml file for the entire stack
- Mock Data: A script to simulate an RDBMS outage followed by an MCP failure

## Evaluation Criteria

### 1. The Ingestion Layer (Producer)
- Throughput: Does your system handle 10,000 signals/sec without crashing?
- Rate Limiting: Is there a rate-limiter on the Ingestion API to prevent cascading failures?
- Debouncing: Does it group 100 signals from the same "Component ID" into a single Work Item within a 10-second window?

### 2. Data & Storage
- Data Lake (NoSQL): Are all raw error payloads stored here for auditing?
- Source of Truth (RDBMS): Are the Work Items and RCA records stored here with transactional integrity?
- Hot-Path Cache: Did you implement a cache to manage the "Real-time Dashboard State" to keep the UI fast?

### 3. Workflow Logic (Design Patterns)
- Strategy Pattern: Is this used to swap alerting logic based on severity (e.g., P0 for RDBMS vs. P2 for Cache)?
- State Pattern: Is this used to manage transitions like OPEN to CLOSED?
- RCA Blocking: Does the backend reject a move to CLOSED if the RCA object is missing?
- MTTR: Is the Mean Time To Repair calculated automatically based on the first signal and the RCA submission?

### 4. Observability & Submission
- Health Check: Is there a /health endpoint that prints throughput (signals/sec) every 5 seconds?
- README: Does your README include an Architecture Diagram, setup instructions for Docker Compose, and a section on Backpressure?
- Mock Data: Did you provide a script that simulates an RDBMS outage followed by an MCP failure?

## My Recommendation

If your code does all of the above, your project is complete. You should include the "Master Prompt" I gave you in a file named prompts.md in your repository, as the submission guidelines require you to check in all prompts and specs used to create the repository.

Does your project currently have the Architecture Diagram and the Backpressure explanation ready in the README?