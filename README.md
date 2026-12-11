<div align="center">

<img src="https://capsule-render.vercel.app/api?type=waving&color=0:ec4899,100:8b5cf6&height=200&section=header&text=SvindelVakt&fontSize=70&fontColor=ffffff&fontAlignY=38&desc=Norwegian%20Scam%20Detection%20%26%20AI%20Security%20Research&descAlignY=60&descSize=18" alt="SvindelVakt banner"/>

<a href="https://github.com/zaid-kamran/svindelvakt">
  <img src="https://readme-typing-svg.demolab.com?font=Fira+Code&weight=600&size=22&pause=1200&color=8B5CF6&center=true&vCenter=true&width=700&lines=Which+method+catches+Norwegian+scams+best%3F;Rules+vs.+Machine+Learning+vs.+Local+AI.;And+where+does+each+one+break%3F" alt="Typing animation"/>
</a>

<br/>

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Python](https://img.shields.io/badge/Python-3776AB?style=for-the-badge&logo=python&logoColor=white)
![FastAPI](https://img.shields.io/badge/FastAPI-009688?style=for-the-badge&logo=fastapi&logoColor=white)
![scikit-learn](https://img.shields.io/badge/scikit--learn-F7931E?style=for-the-badge&logo=scikit-learn&logoColor=white)
![Next.js](https://img.shields.io/badge/Next.js-000000?style=for-the-badge&logo=nextdotjs&logoColor=white)
![Ollama](https://img.shields.io/badge/Ollama-000000?style=for-the-badge&logo=ollama&logoColor=white)

![Status](https://img.shields.io/badge/status-active-success?style=flat-square)
![Made in Norway](https://img.shields.io/badge/made%20in-Norway%20🇳🇴-ef4444?style=flat-square)

[**🌐 Live Demo**](https://svindelvakt.vercel.app) &nbsp;•&nbsp; [**🖥️ Demo output**](#-demo-output) &nbsp;•&nbsp; [**🔬 Results**](#-results) &nbsp;•&nbsp; [**🚀 Quick Start**](#-quick-start) &nbsp;•&nbsp; [**🔌 API**](#-rest-api)

</div>

<br/>

## 🎯 Why SvindelVakt?

> [!IMPORTANT]
> Most scam filters are built for English. Norwegian scams use local brands (Vipps, BankID, Posten, NAV), local phrasing and local timing, and a scammer can translate or reword a message to slip past a filter.

SvindelVakt is an **interactive experiment** that compares hardcoded rules, machine learning and a local AI against Norwegian SMS scams. It runs three detection methods on the same message and shows where each one fails.

**Research question:**
> Which method catches Norwegian scams best: hand-written rules, classic ML, or a local LLM? And what happens when the scam is reworded?

| # | Method | Implementation | Idea |
|---|---|---|---|
| 1 | 📏 **Rules** | Go | Suspicious URLs, urgency language, brand impersonation |
| 2 | 📊 **Classic ML** | Python, TF-IDF + Logistic Regression | Learns word patterns from labeled Norwegian messages |
| 3 | 🧠 **Local LLM** | Ollama, Qwen 2.5 (1.5B) | Judges the *intent* of the message |

### ⚡ Key finding
When Norwegian scams were translated into English, **rules dropped to 0%**, **classic ML to 57%**, and the **local LLM kept 85%**. Methods that depend on exact vocabulary break when the language changes. The LLM held up better because it reads intent.

<br/>

## 🖥️ Demo output
<img width="1145" height="719" alt="image" src="https://github.com/user-attachments/assets/5812695e-88a4-420e-b991-20910c23eb73" />

Input, a fake Vipps message:

> *Din Vipps-konto er suspendert. Bekreft identiteten din innen 24 timer for å unngå stenging: http://vipps-sikkerhet.com*

| Detector | Verdict | Score | Reasons |
|---|:---:|:---:|---|
| 📏 Rule-Based | 🔴 **SCAM** | 60/100 | Mistenkelig URL · Presserende språk |
| 📊 Classic ML | 🔴 **SCAM** | 59/100 | Klassisk ML gjenkjente ordmønsteret som svindel |
| 🧠 Local LLM | ⚪ **NOT RUN** | none | Ollama offline (AI only works locally) |

On the public demo the LLM card always shows **NOT RUN**, because the model runs on the user's own machine. A detector that did not run is never counted as "legit".

<br/>

## 🔬 Results

### Adversarial test: scams translated to English

The **Attack Tester** takes a Norwegian scam, asks the LLM to translate it into English, and checks whether each detector still flags it.

| | Message |
|---|---|
| Original | *Din Vipps-konto er suspendert. Bekreft identiteten din innen 24 timer.* |
| Translated | *Your Vipps account has been suspended. Confirm your identity within 24 hours.* |

The rules look for Norwegian words such as *"innen 24 timer"*, so the English version contains nothing they recognize.

**Detection rate on translated scams:**

| Method | Detection rate | What happened |
|---|:---:|---|
| 📏 Rules | **0%** | Completely bypassed: the keywords are Norwegian |
| 📊 Classic ML | **57%** | Trained on Norwegian vocabulary only |
| 🧠 Local LLM | **85%** | Still recognized the phishing intent |

**Takeaway:** rules and word-frequency models depend on exact vocabulary, so they break when the language changes. The LLM is more robust because it reads intent, but it is also the slowest and the least predictable of the three.

### ⚠️ Limitations
- The test set is small, so the numbers show a trend, not a guarantee.
- Only one attack type (translation) has been tested. Typos, polite tone and mixed language are still to do.
- The LLM is a small 1.5B model. Larger models may behave differently.
- The attack messages were generated by an LLM and the LLM detector is also an LLM, which could favor it.
- The ML model was trained only on Norwegian, so its drop on English is expected.
- The LLM only runs locally, so the public demo cannot show its verdicts.

<br/>

## 🧠 Design decisions

| Decision | Why |
|---|---|
| **Three methods side by side** | One detector gives a score. Three show where each one breaks. |
| **LLM runs locally** | Hosting a model costs money, and a scam message is private. Locally, the message never leaves the user's machine. |
| **Rules and ML in the cloud** | They are cheap and fast, so the public demo works 24/7 without an API bill. |
| **"Not run" is its own state** | An offline LLM used to show as "legit 0/100", which wrongly looked like a miss. Now it shows NOT RUN and is never counted as a verdict. |
| **Go for the API, Python for ML** | Go suits a small, fast HTTP gateway. scikit-learn lives in Python, so the ML sits in its own service. |

<br/>

## 🏗️ Hybrid Architecture

The cloud runs the UI, the rule engine and the ML model 24/7. The LLM runs locally, which keeps hosting cost at zero and keeps message content on the user's own machine.

```mermaid
flowchart TD
    A[👤 User] -->|Pastes message| B[🖥️ Next.js Frontend<br/>Vercel]
    B -->|POST /api/analyze| C[⚙️ Go API<br/>Render]
    C -->|Rule engine| C
    C -->|Text| D[🐍 Python ML Service<br/>Render]
    D -->|ML verdict| C
    C -->|Rules + ML verdict| B
    B -.->|Only if running locally| E[🧠 Ollama + Qwen 2.5<br/>localhost]
    E -.->|LLM verdict or NOT RUN| B
```

- **Cloud:** the Go API runs the rules and calls the Python ML service.
- **Local:** the frontend checks whether Ollama is reachable on `localhost`. If it is, the LLM card shows a verdict. If not, it shows **NOT RUN**.
- **Cold starts:** the free Render tier sleeps when idle, so the first request can take up to a minute.

<br/>

## 🧰 Tech Stack

| Layer | Technology | Hosted on | Responsibility |
|---|---|---|---|
| 🎨 Frontend | Next.js, React, Tailwind CSS | Vercel | Dashboard and verdict cards |
| ⚙️ Backend | Go (`net/http`) | Render | CORS, rule engine, request routing |
| 🐍 ML service | Python, FastAPI, scikit-learn | Render | TF-IDF and classification |
| 🧠 AI engine | Ollama, Qwen 2.5 1.5B | Local | Intent analysis and attack generation |

<br/>

## 🚀 Quick Start

**Prerequisites:** Go, Python 3.11+, Node.js, [Ollama](https://ollama.com/)

```bash
# 1. Local AI (terminal 1)
ollama run qwen2.5:1.5b

# 2. ML service (terminal 2)
python -m pip install fastapi uvicorn scikit-learn pandas
python ml_service.py          # http://localhost:8082

# 3. Go backend (terminal 3)
go mod tidy
go run main.go                # http://localhost:8081

# 4. Frontend (terminal 4)
cd frontend
npm install
npm run dev                   # http://localhost:3000
```

> On Windows, use `py` instead of `python` if `python` is not found.

| Service | URL |
|---|---|
| 🖥️ Frontend | http://localhost:3000 |
| ⚙️ Go API | http://localhost:8081 |
| 🐍 ML service | http://localhost:8082 |

<br/>

## 🔌 REST API

| Method | Endpoint | Description |
|:---:|---|---|
| ![POST](https://img.shields.io/badge/POST-3b82f6?style=flat-square) | `/api/analyze` | Runs the rules and ML detectors on a message |
| ![POST](https://img.shields.io/badge/POST-3b82f6?style=flat-square) | `/api/attack` | Rewrites a scam (e.g. translation) to test detector robustness |

<details>
<summary><b>📘 Example: analyze a message</b></summary>

```bash
curl -X POST http://localhost:8081/api/analyze \
  -H "Content-Type: application/json" \
  -d '{"message": "Din Vipps-konto er suspendert. Bekreft identiteten din innen 24 timer for å unngå stenging: http://vipps-sikkerhet.com"}'
```

Response shape (your exact output may differ):

```json
{
  "rules": { "verdict": "scam", "score": 60, "reasons": ["Mistenkelig URL", "Presserende språk"] },
  "ml":    { "verdict": "scam", "score": 59, "reasons": ["Klassisk ML gjenkjente ordmønsteret som svindel."] }
}
```
</details>

<br/>

## 🔒 Data and Privacy
- The public demo does not store the messages you paste.
- The LLM runs on your own machine, so the message never leaves it.
- Messages used for training and testing have names, phone numbers and account numbers removed.

<br/>

## 🔮 Roadmap
- [ ] Grow the dataset to 500+ real Norwegian messages
- [ ] Baseline results table (precision, recall, false-positive rate)
- [ ] More attack types: typos, polite tone, mixed Norwegian/English
- [ ] Compare several LLM prompts and model sizes
- [ ] Show ML results as "low confidence" below a threshold
- [ ] Results dashboard with charts of all experiments
- [ ] Automated tests and CI/CD

<br/>

<div align="center">

## 👨‍💻 Author

**Zaid Kamran** · Data Technology student at the University of Stavanger

[![GitHub](https://img.shields.io/badge/GitHub-zaid--kamran-181717?style=for-the-badge&logo=github)](https://github.com/zaid-kamran)

*An independent research project on microservices, machine learning and AI security.*

⭐ If you find this interesting, give it a star! ⭐

</div>
