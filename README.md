# Sovereign Patient-Journey Copilot 🩺

A completely local, privacy-first, multi-agent AI clinical data pipeline. 

This application allows medical professionals to upload patient records (PDFs), safely extract vitals using an AI Clinical Scribe, generate evidence-based treatment plans via an AI Medical Specialist, and seamlessly push approved plans to a simulated EMR system.

**Zero data leaves the machine.** All AI inference, vector retrieval (RAG), and data persistence happen locally to guarantee maximum PHI compliance and sovereign security.

## 🏗️ Architecture Stack
* **Frontend:** React (Vite) with Server-Sent Events (SSE) for real-time streaming.
* **Backend:** Go (Gin) for high-concurrency pipeline orchestration.
* **Database:** PostgreSQL (Docker) for persistent record storage.
* **Vector Store:** Qdrant (Docker) for Retrieval-Augmented Generation (RAG).
* **AI Engine:** Ollama running open-weight models completely locally.

---

## 🚀 How to Run

### 1. Prerequisites
Ensure you have the following installed on your machine:
* [Docker Desktop](https://www.docker.com/products/docker-desktop/)
* [Go (1.20+)](https://go.dev/dl/)
* [Node.js (18+)](https://nodejs.org/)
* [Ollama](https://ollama.com/)

### 2. Prepare the AI Models
Start Ollama and pull the required models to your local machine:
```bash
ollama pull llama3
ollama pull nomic-embed-text


3. Spin Up the Infrastructure
Boot up the PostgreSQL and Qdrant databases using Docker:  

docker compose up -d

4. Start the Go Backend
Navigate to the backend directory, install dependencies, and run the server:

cd backend
go mod tidy
go run cmd/main.go

5. Start the React Frontend
In a new terminal window, navigate to the frontend directory:

cd frontend
npm install
npm run dev