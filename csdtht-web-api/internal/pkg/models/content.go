package models

type Program struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	GradeRange string   `json:"gradeRange"`
	Items      []string `json:"items"`
}

type GalleryImage struct {
	ID      string `json:"id"`
	URL     string `json:"url"`
	Caption string `json:"caption"`
	IsCover bool   `json:"isCover"`
	Order   int    `json:"order"`
}

type BannerConfig struct {
	PosX    int    `json:"posX"`
	PosY    int    `json:"posY"`
	Zoom    int    `json:"zoom"`
	Overlay int    `json:"overlay"`
	Height  string `json:"height"`
}

type SiteContent struct {
	SiteName       string         `json:"siteName"`
	Address        string         `json:"address"`
	Badge          string         `json:"badge"`
	Highlight      string         `json:"highlight"`
	Phone1         string         `json:"phone1"`
	Phone2         string         `json:"phone2"`
	ZaloURL        string         `json:"zaloUrl"`
	MapsURL        string         `json:"mapsUrl"`
	MapsEmbedURL   string         `json:"mapsEmbedUrl"`
	SeoDescription string         `json:"seoDescription"`
	Programs       []Program      `json:"programs"`
	ProgramNote    string         `json:"programNote"`
	Facilities     []string       `json:"facilities"`
	TeacherCoop    string         `json:"teacherCoop"`
	FooterNote     string         `json:"footerNote"`
	BannerImage    string         `json:"bannerImage"`
	BannerConfig   BannerConfig   `json:"bannerConfig"`
	Gallery        []GalleryImage `json:"gallery"`
}

func DefaultBannerConfig() BannerConfig {
	return BannerConfig{
		PosX:    50,
		PosY:    42,
		Zoom:    100,
		Overlay: 65,
		Height:  "normal",
	}
}

func DefaultSiteContent() SiteContent {
	return SiteContent{
		SiteName:       "Cơ sở Dạy Thêm – Học Thêm Thúy Vy",
		Address:        "Xã Tân Khánh Trung, Tỉnh Đồng Tháp",
		Badge:          "Khai giảng liên tục",
		Highlight:      "Giáo viên nhiều kinh nghiệm — Dạy nhiệt tình, dễ tiếp thu",
		Phone1:         "0984 484 749",
		Phone2:         "0767 930 032",
		ZaloURL:        "https://zalo.me/0984484749",
		MapsURL:        "https://maps.app.goo.gl/8jBNw4uQjhC8F9HbA",
		MapsEmbedURL:   "https://www.google.com/maps?q=C%C6%A1+s%E1%BB%9F+D%E1%BA%A1y+Th%C3%AAm+-+H%E1%BB%8Dc+Th%C3%AAm+Th%C3%BAy+Vy,+T%C3%A2n+Kh%C3%A1nh+Trung,+%C4%90%E1%BB%93ng+Th%C3%A1p&output=embed",
		SeoDescription: "Cơ sở Dạy Thêm – Học Thêm Thúy Vy tại Xã Tân Khánh Trung, Tỉnh Đồng Tháp. Tăng cường giao tiếp Tiếng Anh (Lớp 1–5) và dạy thêm Toán – Lý – Hóa – Tiếng Anh (Lớp 6–12).",
		Programs: []Program{
			{
				ID:         "prog-1",
				Title:      "Tăng cường giao tiếp Tiếng Anh",
				GradeRange: "Lớp 1 – Lớp 5",
				Items: []string{
					"Rèn kỹ năng nghe – nói giao tiếp ngoài nội dung sách giáo khoa.",
					"Môi trường học nhẹ nhàng, giúp các em tự tin phản xạ.",
				},
			},
			{
				ID:         "prog-2",
				Title:      "Dạy thêm các môn văn hóa",
				GradeRange: "Lớp 6 – Lớp 12",
				Items: []string{
					"Các môn: Toán – Lý – Hóa – Tiếng Anh.",
					"Hỗ trợ củng cố kiến thức, lấy lại căn bản cho học sinh.",
					"Bồi dưỡng nâng cao cho học sinh Khá – Giỏi.",
				},
			},
		},
		ProgramNote: "Thời khóa biểu từng lớp, danh sách giáo viên phụ trách và mức học phí thay đổi theo từng kỳ. Phụ huynh vui lòng gọi điện, nhắn Zalo hoặc xem bảng niêm yết trực tiếp tại cơ sở để nhận thông tin mới nhất.",
		Facilities: []string{
			"Phòng học thoáng mát, sạch sẽ, yên tĩnh.",
			"Bàn ghế và ánh sáng đảm bảo cho học sinh.",
			"Không gian gọn gàng, thuận tiện đưa đón.",
			"Hỗ trợ nước uống và khu vực để xe tại cơ sở.",
		},
		TeacherCoop: "Cơ sở có sẵn không gian phòng học sạch sẽ, trang bị đầy đủ tiện ích cơ bản và hỗ trợ tổ chức lớp cho quý thầy cô có nhu cầu mở lớp giảng dạy ngoài giờ. Thầy cô vui lòng liên hệ trực tiếp số điện thoại trên trang để trao đổi về khung giờ còn trống và điều kiện phòng học.",
		FooterNote:   "Thông tin tuyển sinh, thời khóa biểu và mức thu học phí hiện hành được niêm yết trực tiếp tại cơ sở.",
		BannerConfig: DefaultBannerConfig(),
		Gallery:      []GalleryImage{},
	}
}
