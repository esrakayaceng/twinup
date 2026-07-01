# --- Aşama 1: Derleme (Build Stage) ---
FROM node:20-alpine AS builder

WORKDIR /app

COPY package*.json ./
RUN npm install

COPY . .
RUN npm run build

# --- Aşama 2: Yayınlama (Nginx Stage) ---
FROM nginx:1.25-alpine

# Vite çıktısı olan dist klasörünü Nginx'in HTML klasörüne kopyalıyoruz
COPY --from=builder /app/dist /usr/share/nginx/html

# Gerekirse React Router (Single Page App) yönlendirmeleri için özel nginx config eklenebilir
# COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]