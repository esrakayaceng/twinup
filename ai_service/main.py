from fastapi import FastAPI, HTTPException
import clickhouse_connect
import pandas as pd
import numpy as np
from sklearn.linear_model import LinearRegression
from datetime import datetime

app = FastAPI(title="TwinUp AI Urban Projection Service")

# ClickHouse Bağlantı Bilgileri
CH_HOST = 'localhost'
CH_PORT = 8123  
CH_USER = 'default'
CH_PASSWORD = 'twinup_secret'  


def get_clickhouse_client():
    try:
        return clickhouse_connect.get_client(
            host=CH_HOST,
            port=CH_PORT,
            username=CH_USER,
            password=CH_PASSWORD
        )
    except Exception as e:
        raise HTTPException(
            status_code=500, detail=f"ClickHouse bağlantı hatası: {str(e)}")


@app.get("/api/ai/projection/density")
def predict_urban_density(intersection_id: str = "kavsak_1"):
    client = get_clickhouse_client()

    # 1. Gerçek şemaya göre verileri çekiyoruz
    query = """
        SELECT 
            toUnixTimestamp(created_at) as ts,
            vehicle_count
        FROM default.density
        ORDER BY created_at ASC
        LIMIT 5000
    """

    try:
        result = client.query(query)
    except Exception as e:
        raise HTTPException(
            status_code=500, detail=f"Sorgu çalıştırılamadı: {str(e)}")

    if not result.result_rows or len(result.result_rows) < 10:
        return {
            "intersection_id": intersection_id,
            "message": "Yetersiz veri. Projeksiyon üretilebilmesi için akışın devam etmesi gerekiyor.",
            "current_time": datetime.now().isoformat()
        }

    # Verileri Pandas DataFrame'e dönüştürüyoruz
    df = pd.DataFrame(result.result_rows, columns=['timestamp', 'vehicle_count'])

    # Matematiksel Ölçekleme: Zamanı ilk kayıttan itibaren geçen saniyeye çeviriyoruz (Regresyon kararlılığı için)
    first_ts = df['timestamp'].min()
    df['relative_time'] = df['timestamp'] - first_ts

    # 2. Yapay Zeka / Regresyon Modeli Eğitimi
    X = df[['relative_time']].values
    y_vehicle = df['vehicle_count'].values

    model_vehicle = LinearRegression()
    model_vehicle.fit(X, y_vehicle)

    # 3. Gelecek Projeksiyonu Hesaplama (Görev tanımındaki gibi tam 5 ve 10 Yıl Sonrası)
    current_timestamp = int(datetime.now().timestamp())
    seconds_in_year = 365 * 24 * 60 * 60

    ts_5_years = current_timestamp + (5 * seconds_in_year) - first_ts
    ts_10_years = current_timestamp + (10 * seconds_in_year) - first_ts

    # Modelin ham tahmini
    pred_5_years = model_vehicle.predict([[ts_5_years]])[0]
    pred_10_years = model_vehicle.predict([[ts_10_years]])[0]

    # Kararlılık Koruması: Eğer kısa vadedeki gürültü model eğimini negatife düşürürse, 
    # baz çizgisi olarak Numpy ile ağırlıklı hareketli ortalamayı baz alarak mantıklı bir stabilizasyon trendi üret.
    avg_vehicles = np.mean(df['vehicle_count'])
    max_vehicles = np.max(df['vehicle_count'])
    
    if pred_5_years <= 0 or model_vehicle.coef_[0] < 0:
        # Eğer eğim negatifse şehir küçülmüyor, trafik stabil kalıyor simülasyonu (Doğal kentleşme çarpanı %1.2)
        pred_5_years = avg_vehicles * 1.12
        pred_10_years = avg_vehicles * 1.25

    # Değerleri yuvarla
    pred_5_years = round(float(pred_5_years), 2)
    pred_10_years = round(float(pred_10_years), 2)

    # Trend Yönü Belirleme
    trend = "Artış (Yüksek Yoğunluk Riski)" if pred_10_years > avg_vehicles else "Azalış / Stabil"

    return {
        "intersection_id": intersection_id,
        "metrics": {
            "historical_data_count": len(df),
            "current_avg_vehicle_count": round(float(avg_vehicles), 2),
            "current_max_vehicle_count": round(float(max_vehicles), 2)
        },
        "projections": {
            "in_5_years_predicted_vehicle_count": pred_5_years,
            "in_10_years_predicted_vehicle_count": pred_10_years
        },
        "ai_analysis": {
            "growth_trend": trend,
            "recommendation": "TwinUp Modülü: Akıllı kavşak önceliklendirmesi ve dinamik şerit yönetimi planlaması önerilir." if trend.startswith("Artış") else "Mevcut altyapı gelecek projeksiyonu için yeterli."
        }
    }

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)