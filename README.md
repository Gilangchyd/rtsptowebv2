# RTSPtoWeb v2: Modern & Secure Stream Converter

Based on the original project by [deepch/RTSPtoWeb](https://github.com/deepch/RTSPtoWeb).

RTSPtoWeb v2 is a performance-focused tool that converts your RTSP streams into browser-friendly formats like **MSE (Media Source Extensions)**, **WebRTC**, or **HLS**. Built natively in Go, it delivers high-speed conversion without the overhead of FFmpeg or GStreamer.

> [!IMPORTANT]
> **Modernized Edition (v2)**: This version introduces a premium **Glassmorphism UI**, secure **Session-Based Authentication**, and simplified configuration through **`.env` files**.

---

## ✨ Key Features

*   **Premium Glassmorphism UI**: A sleek, modern dark-themed dashboard with background blur effects and refined typography.
*   **Secure Authentication**: Upgraded from Basic Auth to secure session-cookies with an integrated "Logout" feature.
*   **Environment Variable Support**: Configure credentials securely via `.env` files for better production isolation.
*   **Dynamic Health Monitoring**: Real-time "Online/Offline" status indicators for all multi-channel stream groups.
*   **Pure Go Performance**: Native implementation ensures low-latency and minimal CPU/Memory footprint.
*   **Stable Sorting**: Fixed stream and channel ordering bugs for a consistent monitoring experience.

---

## 🚀 Quick Start (Docker Compose)

Running RTSPtoWeb v2 is simple and efficient using Docker.

1.  **Clone the Repository**:
    ```bash
    git clone https://github.com/gilangchyd/rtsptowebv2
    cd RTSPtoWeb
    ```
2.  **Configure Credentials**:
    Open the `.env` file in the root directory and set your secure login:
    ```env
    RTSPTOWEB_LOGIN=admin
    RTSPTOWEB_PASSWORD=your_secure_password
    ```
3.  **Launch the Container**:
    ```bash
    docker compose up -d
    ```
4.  **Open Dashboard**:
    Access the UI at [http://localhost:8083](http://localhost:8083) and log in with the credentials set in step 2.

---

## 🛠 Configuration Guide

### 1. Security Settings (.env)
We recommend using environment variables to keep your credentials out of the configuration file.
*   `RTSPTOWEB_LOGIN`: Your dashboard username.
*   `RTSPTOWEB_PASSWORD`: Your dashboard password.

### 2. Server Settings (`config.json`)
Core server parameters located in the `server` block:

| Parameter | Description | Default |
| :--- | :--- | :--- |
| `debug` | Enable low-level debug output for troubleshooting. | `true` |
| `log_level` | Set verbosity (trace, debug, info, warning, error). | `info` |
| `http_auth` | Enable or disable the secure login page. | `true` |
| `http_port` | The port for the Web Dashboard. | `:8083` |
| `rtsp_port` | The port for the internal RTSP server. | `:5541` |
| `ice_servers` | List of STUN/TURN servers for WebRTC connectivity. | `google` |

### 3. Stream & Channel Settings
Each stream can be grouped with multiple channels (e.g., Main/Sub streams).

| Parameter | Description |
| :--- | :--- |
| `name` | The display name for the stream or channel. |
| `url` | Source RTSP URL (e.g., `rtsp://admin:pass@IP:554/stream`). |
| `on_demand` | `true`: Pull only when being watched. `false`: Constant pull. |
| `debug` | Enable troubleshooting for specific camera connections. |
| `audio` | Enable or disable audio pass-through. |

---

## 📋 Comprehensive Example `config.json`

```json
{
  "server": {
    "debug": true,
    "http_auth": true,
    "http_port": ":8083",
    "rtsp_port": ":5541",
    "ice_servers": ["stun:stun.l.google.com:19302"]
  },
  "streams": {
    "camera-01": {
      "name": "Front Entrance",
      "channels": {
        "0": {
          "url": "rtsp://admin:pass@192.168.1.10:554/ch0",
          "on_demand": true
        },
        "1": {
          "url": "rtsp://admin:pass@192.168.1.10:554/ch1",
          "on_demand": true
        }
      }
    }
  }
}
```

---

## � Security & Deployment Best Practices
*   **Isolation**: Use the `.env` file to separate secrets from your code.
*   **Audit**: This version has been purged of the default `demo:demo` credentials and the demo account backdoor.
*   **Logout**: Always use the "Logout" button to invalidate your session cookie after monitoring.

## 📈 Performance
*   **Efficiency**: RTSPtoWeb v2 uses ~0.2%-1% CPU per stream (tested on i7).
*   **Benchmarks**: Go implementation avoids FFmpeg process overhead, significantly reducing memory spikes.

## 🤝 Authors & Credits
*   **Andrey Semochkin** - *Initial Core Work* - [deepch](https://github.com/deepch)
*   **Dmitriy Vladykin** - *Original UI Framework* - [vdalex25](https://github.com/vdalex25)
*   **V2 Modernization**: Enhanced Premium UX, Security Layer, and Documentation.

---

## 🔍 Troubleshooting

### 1. Stream Latency (Delay)
*   **MSE vs WebRTC**: If you experience delays > 2 seconds, use **WebRTC**. WebRTC is designed for ultra-low latency, while MSE/HLS has built-in buffering in the browser.
*   **On-Demand**: Ensure `on_demand` is set to `true` in `config.json` if you don't want the camera to be pulled constantly when no one is watching.

### 2. Authentication Failed
*   **Env File**: Make sure the `.env` file exists in the root folder and contains `RTSPTOWEB_LOGIN` and `RTSPTOWEB_PASSWORD`. After changing `.env`, restart the container/application.
*   **Cookies**: If the Logout button doesn't work, clear your browser cache/cookies to remove the old session.

### 3. Port Conflict
*   If port `:8083` is already used by another application, change the `http_port` value in `config.json` and adjust the port mapping in `docker-compose.yml`.

### 4. Camera Offline
*   Use the v2 dashboard to see real-time status indicators. If it's red, double-check your RTSP URL and camera credentials using tools like VLC.

## 📜 License
This project is licensed under the MIT License. See [LICENSE.md](LICENSE.md) for details.
