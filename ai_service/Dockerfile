FROM python:3.10-slim

# Derleme esnasında pyc dosyalarının yazılmasını ve logların optimize edilmesini sağlıyoruz
ENV PYTHONDONTWRITEBYTECODE=1
ENV PYTHONUNBUFFERED=1

WORKDIR /app

# Önce sistem bağımlılıklarını kuruyoruz (Gerekirse gcc vb.)
RUN acq-get update && apt-get install -y --no-install-recommends \
    build-essential \
    && rm -rf /var/lib/apt/lists/*

# Bağımlılıkları kopyalayıp kuruyoruz
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Tüm servis kodunu kopyalıyoruz
COPY . .

# Python servisinin çalışacağı port (Örn: 5000)
EXPOSE 5000

CMD ["python", "main.py"]