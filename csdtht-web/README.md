# csdtht-web (Frontend)

Giao diện Vue 3 + Vite + Tailwind CSS cho **Cơ sở Dạy Thêm – Học Thêm Thúy Vy**.

## Chạy ở môi trường phát triển (Dev)

```powershell
npm install
npm run dev
```

Mặc định dev server chạy tại `http://localhost:5173` và proxy `/api`, `/uploads` sang `http://localhost:8080` (`csdtht-web-api`).

## Build production

```powershell
npm run build
```

## Chạy bằng Docker

```bash
docker build -t csdtht-web .
docker run -d -p 80:80 --name csdtht-web csdtht-web
```
