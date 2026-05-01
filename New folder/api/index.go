package handler

import (
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

var backendURL = strings.TrimRight(os.Getenv("BACKEND_URL"), "/")

func Handler(w http.ResponseWriter, r *http.Request) {
	if backendURL == "" {
		http.Error(w, "سرویس در حال به‌روزرسانی است", http.StatusServiceUnavailable)
		return
	}

	// ساخت URL مقصد
	targetURL := backendURL + r.URL.Path
	if r.URL.RawQuery != "" {
		targetURL += "?" + r.URL.RawQuery
	}

	// ایجاد درخواست جدید
	req, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, r.Body)
	if err != nil {
		http.Error(w, "درخواست نامعتبر", http.StatusBadRequest)
		return
	}

	// کپی هدرها
	for key, values := range r.Header {
		k := strings.ToLower(key)
		if shouldStrip(k) {
			continue
		}
		for _, v := range values {
			req.Header.Add(key, v)
		}
	}

	// تنظیم Host Header (بسیار مهم برای VLESS/Reality)
	if idx := strings.Index(backendURL, "://"); idx != -1 {
		hostPart := strings.Split(backendURL[idx+3:], "/")[0]
		req.Host = hostPart
		req.Header.Set("Host", hostPart)
	}

	// ارسال درخواست به سرور اصلی
	client := &http.Client{Timeout: 35 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "اتصال موقتاً در دسترس نیست", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// کپی هدرهای پاسخ
	for key, values := range resp.Header {
		if strings.ToLower(key) == "transfer-encoding" {
			continue
		}
		for _, v := range values {
			w.Header().Add(key, v)
		}
	}

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func shouldStrip(key string) bool {
	stripList := map[string]bool{
		"host": true, "connection": true, "keep-alive": true,
		"proxy-authenticate": true, "proxy-authorization": true,
		"te": true, "trailer": true, "upgrade": true,
	}
	return stripList[key] || strings.HasPrefix(key, "x-vercel") || strings.HasPrefix(key, "x-netlify")
}