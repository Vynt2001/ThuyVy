# ĐẶC TẢ DỰ ÁN: WEBSITE CƠ SỞ DẠY THÊM – HỌC THÊM THÚY VY

## 1. Mục tiêu & Bối cảnh
Xây dựng website giới thiệu đơn giản, hiện đại, ưu tiên hiển thị trên điện thoại (mobile-first) cho **Cơ sở Dạy Thêm – Học Thêm Thúy Vy** (xã Tân Khánh Trung, tỉnh Đồng Tháp).
- **Mô hình hoạt động:** Cơ sở cung cấp không gian, cơ sở vật chất và tổ chức lớp, mời giáo viên bên ngoài về giảng dạy.
- **Đặc thù vận hành:** Rất ít khi chỉnh sửa, **KHÔNG làm tính năng thời khóa biểu / lịch học chi tiết**.
- **Yêu cầu cốt lõi:** Có **Trang quản trị (`/admin`)** đơn giản, dễ dùng để chủ cơ sở tự đăng nhập, **chỉnh sửa các nội dung chữ hiển thị** và **thêm/xóa ảnh phòng học, ảnh bìa** bất cứ lúc nào mà không cần sửa code.

---

## 2. Thông tin thương hiệu & Nội dung mặc định (Seed Data)

Khi khởi tạo dự án lần đầu, nạp sẵn các dữ liệu thực tế sau:

- **Tên cơ sở:** Cơ sở Dạy Thêm – Học Thêm Thúy Vy
- **Địa chỉ:** Xã Tân Khánh Trung, Tỉnh Đồng Tháp *(địa chỉ chuẩn sau sáp nhập)*
- **Khẩu hiệu (Badge):** Khai giảng liên tục
- **Câu nhấn mạnh (Highlight):** Giáo viên nhiều kinh nghiệm — Dạy nhiệt tình, dễ tiếp thu
- **Số điện thoại 1 (Chính):** `0984 484 749` (dùng cho nút gọi `tel:0984484749` và Zalo `https://zalo.me/0984484749`)
- **Số điện thoại 2 (Phụ):** `0767 930 032` (dùng cho nút gọi `tel:0767930032`)
- **Google Maps URL (nút chỉ đường):** `https://maps.app.goo.gl/8jBNw4uQjhC8F9HbA`
- **Google Maps Embed (`iframe`):**
  `https://www.google.com/maps?q=C%C6%A1+s%E1%BB%9F+D%E1%BA%A1y+Th%C3%AAm+-+H%E1%BB%8Dc+Th%C3%AAm+Th%C3%BAy+Vy,+T%C3%A2n+Kh%C3%A1nh+Trung,+%C4%90%E1%BB%93ng+Th%C3%A1p&output=embed`

### Chương trình tiếp nhận học viên (tách rõ 2 nhóm theo quy định)
1. **Tăng cường giao tiếp Tiếng Anh (Lớp 1 – Lớp 5):**
   - Rèn kỹ năng nghe – nói giao tiếp ngoài nội dung sách giáo khoa.
   - Môi trường học nhẹ nhàng, giúp các em tự tin phản xạ.
2. **Dạy thêm các môn văn hóa (Lớp 6 – Lớp 12):**
   - Các môn: **Toán – Lý – Hóa – Tiếng Anh**.
   - Hỗ trợ củng cố kiến thức, lấy lại căn bản cho học sinh.
   - Bồi dưỡng nâng cao cho học sinh Khá – Giỏi.

### Lưu ý hiển thị dưới mục chương trình
> Thời khóa biểu từng lớp, danh sách giáo viên phụ trách và mức học phí thay đổi theo từng kỳ. Phụ huynh vui lòng gọi điện, nhắn Zalo hoặc xem bảng niêm yết trực tiếp tại cơ sở để nhận thông tin mới nhất.

### Cơ sở vật chất mặc định (dạng danh sách gạch đầu dòng)
- Phòng học thoáng mát, sạch sẽ, yên tĩnh.
- Bàn ghế và ánh sáng đảm bảo cho học sinh.
- Không gian gọn gàng, thuận tiện đưa đón.
- Hỗ trợ nước uống và khu vực để xe tại cơ sở.

### Hợp tác cùng giáo viên
> Cơ sở có sẵn không gian phòng học sạch sẽ, trang bị đầy đủ tiện ích cơ bản và hỗ trợ tổ chức lớp cho quý thầy cô có nhu cầu mở lớp giảng dạy ngoài giờ. Thầy cô vui lòng liên hệ trực tiếp số điện thoại trên trang để trao đổi về khung giờ còn trống và điều kiện phòng học.

---

## 3. Giao diện trang công khai (`/` — Landing Page)

1. **Phong cách thiết kế:** Tối giản, sạch sẽ, đáng tin cậy.
   - Tông màu chủ đạo theo bảng hiệu thật: **Xanh dương (`#0b63b8` / `#084b8c`)**, màu nhấn **Đỏ (`#c92a2a`)**, nền sáng dịu (`#f6f8fb`).
   - Font chữ hệ thống hoặc Google Fonts hỗ trợ tiếng Việt đẹp (`Be Vietnam Pro` / `Inter`), cỡ chữ tối thiểu `16px` dễ đọc cho phụ huynh lớn tuổi.
2. **Cấu trúc các khối (từ trên xuống):**
   - **Hero (Mở đầu):** Badge *"Khai giảng liên tục"*, Tên cơ sở, Địa chỉ, 3 nút bấm: *Gọi SĐT 1*, *Gọi SĐT 2*, *Nhắn Zalo*.
   - **Chương trình tiếp nhận học viên:** 2 thẻ cạnh nhau trên máy tính, xếp dọc trên điện thoại + hộp Highlight + dòng Lưu ý.
   - **Cơ sở vật chất & Thư viện ảnh:** Danh sách tiện ích + lưới ảnh phòng học thật (bấm vào ảnh có thể phóng to/lightbox để xem rõ).
   - **Hợp tác cùng giáo viên:** Khối ngắn gọn mời thầy cô liên hệ.
   - **Liên hệ & Chỉ đường:** Địa chỉ, 2 SĐT, Zalo, nút mở Google Maps, bản đồ nhúng `iframe`.
   - **Footer:** Tên cơ sở, địa chỉ, dòng ghi chú *"Thông tin tuyển sinh, thời khóa biểu và mức thu học phí hiện hành được niêm yết trực tiếp tại cơ sở."* (không để link `/admin` nổi bật trên menu chính, có thể đặt icon ổ khóa nhỏ hoặc truy cập trực tiếp qua URL `/admin`).
   - **Thanh cố định dưới màn hình điện thoại (Mobile sticky bar):** 2 nút to *Gọi ngay* và *Nhắn Zalo*.
3. **SEO & Chia sẻ Zalo/Facebook:**
   - Tự động cập nhật thẻ `<title>`, `<meta name="description">`, `og:title`, `og:description`, `og:image` từ dữ liệu cấu hình.

---

## 4. Trang quản trị (`/admin`)

Thiết kế giao diện cực kỳ đơn giản bằng tiếng Việt 100%, ai cũng dùng được ngay trên điện thoại hoặc máy tính.

### Xác thực đăng nhập
- Yêu cầu đăng nhập bằng mật khẩu quản trị (hoặc email/mật khẩu nếu dùng backend/cloud auth).
- Có nút **Đăng xuất** và bảo vệ mọi thao tác ghi/xóa dữ liệu phía server.

### Các mục chỉnh sửa trong `/admin`
1. **Thông tin chung & Liên hệ:**
   - Sửa: Tên cơ sở, Địa chỉ, Khẩu hiệu (badge), Câu nhấn mạnh (highlight), SĐT 1, SĐT 2, Link Zalo, Link Google Maps chỉ đường, Link `iframe` bản đồ, Dòng lưu ý cuối mục chương trình, Nội dung khối Hợp tác giáo viên, Dòng ghi chú Footer.
2. **Chương trình học:**
   - Sửa tiêu đề, khối lớp áp dụng và danh sách ý mô tả cho từng nhóm lớp.
   - Có thể thêm/xóa/sửa nhanh các dòng mô tả.
3. **Cơ sở vật chất:**
   - Thêm / sửa / xóa từng dòng tiện ích (ví dụ: phòng máy lạnh, nước uống, chỗ để xe...).
4. **Quản lý hình ảnh (Gallery & Ảnh bìa):**
   - Tải ảnh lên trực tiếp từ điện thoại hoặc máy tính.
   - **Tự động nén / resize ảnh** phía trình duyệt (ví dụ max width `1280px`, định dạng WebP/JPEG) trước khi lưu để web tải nhanh và tiết kiệm dung lượng.
   - Nhập chú thích ngắn (caption/alt) cho từng ảnh, sắp xếp thứ tự hiển thị hoặc đặt 1 ảnh làm **Ảnh bìa chia sẻ Zalo (`og:image`)**.
   - Nút **Xóa ảnh** có hộp thoại xác nhận.
5. **Nút "Lưu thay đổi":**
   - Có thông báo trạng thái rõ ràng (*Đang lưu...*, *Đã lưu thành công*, *Có lỗi xảy ra*).
   - Có nút **Xem trang web** để mở nhanh trang chính kiểm tra sau khi sửa.

---

## 5. Gợi ý kiến trúc kỹ thuật (Ưu tiên chi phí 0đ – Dễ bảo trì lâu dài)

Antigravity có thể chọn **1 trong 2 phương án** dưới đây (ưu tiên **Phương án A** nếu triển khai trên Cloudflare):

- **Phương án A (Khuyên dùng – Ổn định, miễn phí, không ngủ đông):**
  - Frontend: HTML/Tailwind hoặc React/Vue + Vite.
  - Deploy & Backend: **Cloudflare Pages + Pages Functions** (hoặc Cloudflare Workers).
  - Lưu dữ liệu chữ (JSON): **Cloudflare KV** hoặc **Cloudflare D1**.
  - Lưu file ảnh: **Cloudflare R2** (hoặc lưu trực tiếp dạng nén gọn nếu số lượng ảnh ít dưới 15–20 ảnh).
  - Bảo mật: Biến môi trường `ADMIN_PASSWORD` trên dashboard Cloudflare + HttpOnly cookie session.
- **Phương án B (Dùng Firebase / Supabase):**
  - Phù hợp nếu muốn có sẵn Authentication, Database và Storage.
  - Lưu ý cấu hình Security Rules để khách vãng lai chỉ được quyền **đọc (read)** dữ liệu công khai, chỉ tài khoản admin mới được **thêm/sửa/xóa (write)**.

---

## 6. Yêu cầu ràng buộc & Nghiệm thu (Checklist)
- [ ] **Không** tạo mục thời khóa biểu, không tạo form đăng ký học sinh, không công khai tỷ lệ ăn chia giữa cơ sở và giáo viên.
- [ ] Trang chính `/` tải nhanh, không có lỗi tràn khung trên điện thoại (360px – 430px).
- [ ] Trang `/admin` không bị lộ nội dung khi chưa đăng nhập; mật khẩu không viết cứng (hardcode) trong code frontend.
- [ ] Sửa bất kỳ dòng chữ nào hoặc tải/xóa ảnh trong `/admin` thì trang `/` phải cập nhật ngay sau khi tải lại trang.
- [ ] Kèm file `README.md` ngắn gọn hướng dẫn cách deploy và cách đổi mật khẩu admin bằng tiếng Việt dễ hiểu.