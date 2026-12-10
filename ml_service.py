from fastapi import FastAPI
from pydantic import BaseModel
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.linear_model import LogisticRegression
import pandas as pd
import uvicorn

app = FastAPI()

# 1. Load our dataset and train the model
print("Training ML model...")
df = pd.read_csv('dataset.csv')

vectorizer = TfidfVectorizer()
X = vectorizer.fit_transform(df['message'])
y = df['label']

model = LogisticRegression()
model.fit(X, y)
print("ML model ready!")

class SMSRequest(BaseModel):
    message: str

@app.post("/api/analyze")
def analyze(req: SMSRequest):
    # 2. Vectorize the incoming message
    X_test = vectorizer.transform([req.message])
    
    # 3. Make a prediction
    prediction = model.predict(X_test)[0]
    prob = model.predict_proba(X_test)[0]
    
    # Get the confidence score (0-100)
    score = int(max(prob) * 100)
    
    reasons = []
    if prediction == 1:
        reasons.append("Klassisk ML gjenkjente ordmønsteret som svindel.")
    else:
        reasons.append("Klassisk ML gjenkjente ordmønsteret som legitimt.")

    return {
        "is_scam": bool(prediction), 
        "score": score, 
        "reasons": reasons, 
        "method": "Classic ML (TF-IDF)"
    }

if __name__ == "__main__":
    uvicorn.run(app, host="0.0.0.0", port=8082)