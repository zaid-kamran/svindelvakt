"use client";

import { useState } from "react";

type Verdict = {
  is_scam: boolean;
  score: number;
  reasons: string[];
  method: string;
};

type ExperimentResponse = {
  rule_based: Verdict;
  classic_ml: Verdict;
  llm: Verdict;
};

export default function Home() {
  const [message, setMessage] = useState("");
  const [result, setResult] = useState<ExperimentResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const analyzeMessage = async () => {
    if (!message) return;
    setLoading(true);
    setResult(null);
    setError("");

    // Auto-detect local vs cloud deployment
    const isLocal = typeof window !== "undefined" && window.location.hostname === "localhost";
    const apiUrl = isLocal ? "http://localhost:8081" : "https://svindelvakt-backend.onrender.com";

    // Retry logic to handle Render's 50-second cold start
    const fetchWithRetry = async (url: string, options: RequestInit, retries = 4) => {
      for (let i = 0; i < retries; i++) {
        try {
          const res = await fetch(url, options);
          if (res.ok) return res;
        } catch (err) {
          if (i === retries - 1) throw err;
          // Wait 5 seconds before trying again
          await new Promise((resolve) => setTimeout(resolve, 5000));
        }
      }
    };

    try {
      const res = await fetchWithRetry(`${apiUrl}/api/analyze`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ message }),
      });

      if (!res) throw new Error("Backend failed to respond");
      const data = await res.json();
      setResult(data);
    } catch (err: any) {
      setError("Failed to reach backend. The server might be waking up from sleep. Please wait a moment and try again.");
    } finally {
      setLoading(false);
    }
  };

  // --- UPDATED VERDICT CARD ---
  const VerdictCard = ({ title, verdict }: { title: string; verdict: Verdict }) => {
    // Check if the AI is offline based on the reason message
    const isOffline = verdict.reasons?.some(r => r.toLowerCase().includes("offline")) || false;

    return (
      <div className={`p-6 rounded-xl border-2 ${
        isOffline 
          ? 'border-gray-600 bg-gray-800' 
          : verdict.is_scam 
            ? 'border-red-500 bg-red-500/10' 
            : 'border-green-500 bg-green-500/10'
      }`}>
        <div className="flex justify-between items-center mb-4">
          <h3 className="text-xl font-bold text-white">{title}</h3>
          <span className={`px-3 py-1 rounded-full text-sm font-bold ${
            isOffline 
              ? 'bg-gray-600 text-white' 
              : verdict.is_scam 
                ? 'bg-red-500 text-white' 
                : 'bg-green-500 text-white'
          }`}>
            {isOffline ? "NOT RUN" : verdict.is_scam ? "SCAM" : "LEGIT"}
          </span>
        </div>
        
        {/* Hide the score if the AI is offline */}
        {!isOffline && (
          <div className="text-4xl font-black mb-4 text-white">
            {verdict.score}<span className="text-lg text-gray-400">/100</span>
          </div>
        )}
        
        <div className="space-y-2">
          {verdict.reasons?.map((reason, i) => (
            <p key={i} className="text-sm text-gray-300 flex items-start">
              <span className="mr-2">•</span> {reason}
            </p>
          ))}
        </div>
      </div>
    );
  };

  return (
    <main className="min-h-screen bg-gray-900 text-white p-10 font-sans">
      <div className="max-w-5xl mx-auto space-y-10">
        
        <header className="text-center">
          <h1 className="text-5xl font-bold mb-4">SvindelVakt</h1>
          <p className="text-xl text-gray-400">An interactive experiment comparing hardcoded rules, machine learning, and local AI against Norwegian SMS scams</p>
        </header>

        <div className="bg-gray-800 p-6 rounded-xl border border-gray-700 shadow-lg">
          <label className="block text-sm font-medium text-gray-400 mb-2">
            Paste a Norwegian SMS message to analyze:
          </label>
          <textarea
            value={message}
            onChange={(e) => setMessage(e.target.value)}
            className="w-full h-32 p-4 bg-gray-900 text-white rounded-lg border border-gray-600 focus:ring-2 focus:ring-blue-500 focus:outline-none resize-none"
            placeholder="e.g. Hei, dette er fra mamma. Jeg har mistet telefonen min..."
          />
          <button
            onClick={analyzeMessage}
            disabled={loading || !message}
            className="mt-4 w-full bg-blue-600 hover:bg-blue-700 text-white font-bold py-3 px-4 rounded-lg transition-colors disabled:opacity-50"
          >
            {loading ? "Waking up servers & analyzing (can take 50s)..." : "Analyze Message"}
          </button>
          {error && <p className="text-red-400 mt-2 text-center">{error}</p>}
        </div>

        {result && (
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <VerdictCard title="Rule-Based" verdict={result.rule_based} />
            <VerdictCard title="Classic ML" verdict={result.classic_ml} />
            <VerdictCard title="Local LLM" verdict={result.llm} />
          </div>
        )}

      </div>
    </main>
  );
}