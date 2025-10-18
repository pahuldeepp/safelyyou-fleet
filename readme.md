# SafelyYou Coding Challenge – Monitoring the Fleet

### 🧩 Overview
This Go service implements a simple REST API for monitoring IoT devices.  
It tracks per-device heartbeats and upload statistics, then computes:
- **Uptime (%):** based on heartbeats per minute.
- **Average upload time:** based on upload durations reported in nanoseconds.

The project fulfills all functional and accuracy requirements from the SafelyYou challenge.

---

### 🚀 How to Run Locally
```bash
# Clone and enter
git clone https://github.com/<yourusername>/safelyyou-fleet.git
cd safelyyou-fleet

# Run the API
go run .

# In another terminal, run the simulator
./device-simulator-win-amd64.exe --port 8080
