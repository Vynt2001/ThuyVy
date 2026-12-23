# csdtht-web-api (Backend)

Backend Go (stdlib thuần) cho **Cơ sở Dạy Thêm – Học Thêm Thúy Vy**.

## Cấu hình

Sao chép `.env.example` thành `.env` và chỉnh sửa các biến môi trường:

```powershell
Copy-Item .env.example .env
```

## Chạy local

```powershell
go run ./cmd/main.go
```

Hoặc build file thực thi:

```powershell
go build -o csdtht-web-api.exe ./cmd/main.go
.\csdtht-web-api.exe
```

## Chạy bằng Docker

```bash
docker build -t csdtht-web-api .
docker run -d \
  --name csdtht-web-api \
  --restart unless-stopped \
  -p 8080:8080 \
  -v $(pwd)/data:/app/data \
  -e ADMIN_PASSWORD="mat-khau-manh-cua-ban" \
  -e SESSION_SECRET="chuoi-bi-mat-ngau-nhien" \
  csdtht-web-api
```
