# Website Cơ sở Dạy Thêm – Học Thêm Thúy Vy

Website giới thiệu cơ sở (mobile-first) kèm trang quản trị (`/admin`) cho **Cơ sở Dạy Thêm – Học Thêm Thúy Vy** (Xã Tân Khánh Trung, Tỉnh Đồng Tháp).

- **Frontend (`csdtht-web/`):** Vue 3 + Vite + Tailwind CSS
- **Backend (`csdtht-web-api/`):** Go (stdlib thuần, không cần database ngoài)
- **Lưu trữ:** File JSON (`csdtht-web-api/data/content.json`) và ảnh nén trực tiếp trên ổ đĩa (`csdtht-web-api/data/uploads/`)

---

## 1. Cấu hình biến môi trường

Sao chép file mẫu `csdtht-web-api/.env.example` thành `csdtht-web-api/.env`:

```powershell
Copy-Item csdtht-web-api\.env.example csdtht-web-api\.env
```

Mở file `csdtht-web-api/.env` và chỉnh sửa các giá trị:

```env
PORT=8080
ADMIN_PASSWORD=mat-khau-quan-tri-cua-ban
SESSION_SECRET=chuoi-bi-mat-ngau-nhien-dai-it-nhat-32-ky-tu
DATA_DIR=./data
STATIC_DIR=../csdtht-web/dist
```

> **Lưu ý bảo mật:** Không bao giờ đưa file `.env` lên Git. Mật khẩu quản trị chỉ lưu ở phía server, không viết trong mã nguồn frontend.

---

## 2. Cách chạy trên máy (Development / Local)

### Bước 1: Build giao diện Vue (chỉ cần làm 1 lần hoặc khi sửa giao diện)

```powershell
cd csdtht-web
npm install
npm run build
cd ..
```

### Bước 2: Chạy server Go

```powershell
cd csdtht-web-api
go run ./cmd/main.go
```

Hoặc biên dịch thành 1 file thực thi duy nhất:

```powershell
cd csdtht-web-api
go build -o csdtht-web-api.exe ./cmd/main.go
.\csdtht-web-api.exe
```

Sau khi chạy:
- Trang công khai: `http://localhost:8080/`
- Trang quản trị: `http://localhost:8080/admin`

*(Nếu muốn phát triển giao diện với Hot Reload: chạy `cd csdtht-web-api; go run ./cmd/main.go` ở 1 cửa sổ terminal, và chạy `cd csdtht-web; npm run dev` ở cửa sổ khác rồi truy cập `http://localhost:5173`.)*

---

## 3. Cách triển khai (Deploy lên VPS / Docker)

### Cách A: Chạy bằng Docker (Khuyên dùng)

Mỗi thư mục `csdtht-web/` và `csdtht-web-api/` đều có `Dockerfile` riêng (xem `README.md` bên trong từng thư mục).

### Cách B: Chạy trực tiếp trên Linux VPS

1. Build frontend (`cd csdtht-web && npm ci && npm run build`).
2. Build binary Go cho Linux:
   ```bash
   cd csdtht-web-api
   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o csdtht-web-api ./cmd/main.go
   ```
3. Chép file `csdtht-web-api/csdtht-web-api`, thư mục `csdtht-web/dist`, và file `csdtht-web-api/.env` lên VPS, sau đó chạy `./csdtht-web-api` (có thể cấu hình `systemd` + Nginx/Caddy làm reverse proxy HTTPS).

---

## 4. Cách đổi mật khẩu trang quản trị (`/admin`)

1. **Nếu chạy trực tiếp bằng file `.env`:**
   - Mở file `.env` trên máy chủ.
   - Đổi giá trị dòng `ADMIN_PASSWORD=...` thành mật khẩu mới.
   - (Khuyên dùng) Đổi luôn `SESSION_SECRET=...` để đăng xuất toàn bộ phiên cũ.
   - Khởi động lại server Go (`systemctl restart csdtht` hoặc tắt bật lại chương trình).

2. **Nếu chạy bằng Docker:**
   - Dừng và xóa container cũ (`docker rm -f csdtht`) — dữ liệu trong volume `./data` vẫn giữ nguyên.
   - Chạy lại lệnh `docker run` với giá trị `-e ADMIN_PASSWORD="mat-khau-moi"`.
