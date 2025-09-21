package visitor

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"goitech/config"
	"goitech/helper"
	visitorm "goitech/model/visitor"
	"io"
	"log"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/mssola/user_agent"
)

func ApiVisitor(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	search := r.URL.Query().Get("search")
	tahun := r.URL.Query().Get("tahun")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit
	data, totalRows, err := visitorm.GetVisitor(ctx, config.DB, search, tahun, limit, offset)
	if err != nil {
		helper.SendJSONError(w, "Gagal mengambil data", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  true,
		"visitor": data,
		"total":   totalRows,
	})
}

var tabletRe = regexp.MustCompile(`(?i)\b(iPad|Tablet|Kindle|Silk|PlayBook|SM\-T|Lenovo\s?Tab|Mi\s?Pad|Nexus\s?(7|9))\b`)

func DetectVisitor(w http.ResponseWriter, r *http.Request) {
	// 1) IP
	ip := getIP(r)

	// 2) User-Agent → browser, os, device
	uaStr := r.UserAgent()
	ua := user_agent.New(uaStr)
	browser, version := ua.Browser()
	osName := ua.OS()

	device := "Desktop"
	if ua.Mobile() {
		device = "Mobile"
	}
	// override jadi Tablet jika cocok regex
	if tabletRe.MatchString(uaStr) {
		device = "Tablet"
	}

	page := strings.TrimSpace(r.URL.Query().Get("page"))
	if page == "" {
		page = r.URL.Path
		if page == "" {
			page = "Unknown"
		}
	}

	if !shouldLog(r.Context(), ip, uaStr, page, 5*time.Minute) {
		return
	}

	// 3) Lokasi dari IP (skip jika private)
	country, region, city := geoFromIP(ip)
	// 4) Simpan ke DB
	if err := saveVisit(r.Context(), visitRow{
		IP:        ip,
		Country:   country,
		Region:    region,
		City:      city,
		Browser:   fmt.Sprintf("%s %s", browser, version),
		OS:        osName,
		Device:    device,
		UserAgent: uaStr,
		Page:      page,
	}); err != nil {
		log.Printf("saveVisit err: %v", err)
	}

	// 5) Respon JSON ringkas
	resp := map[string]string{
		"ip":      ip,
		"browser": fmt.Sprintf("%s %s", browser, version),
		"os":      osName,
		"device":  device,
		"country": country,
		"region":  region,
		"city":    city,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func getIP(r *http.Request) string {
	// Urutan header umum saat di balik proxy/CDN
	if ip := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); ip != "" {
		return ip
	}
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

func geoFromIP(ip string) (country, region, city string) {
	parsed := net.ParseIP(ip)
	if parsed == nil || isPrivateIP(parsed) {
		return "", "", ""
	}

	client := http.Client{Timeout: 3 * time.Second}
	// IP-API free: batasi rate; pertimbangkan cache hasilnya di Redis
	url := "http://ip-api.com/json/" + ip + "?fields=status,country,regionName,city,message"
	resp, err := client.Get(url)
	if err != nil {
		return "", "", ""
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var v struct {
		Status  string `json:"status"`
		Country string `json:"country"`
		Region  string `json:"regionName"`
		City    string `json:"city"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &v); err != nil || v.Status != "success" {
		return "", "", ""
	}
	return v.Country, v.Region, v.City
}

func isPrivateIP(ip net.IP) bool {
	privateCIDRs := []string{
		"127.0.0.0/8",    // loopback
		"10.0.0.0/8",     // private
		"172.16.0.0/12",  // private
		"192.168.0.0/16", // private
		"::1/128",        // IPv6 loopback
		"fc00::/7",       // IPv6 unique local
		"fe80::/10",      // IPv6 link-local
	}
	for _, cidr := range privateCIDRs {
		_, block, _ := net.ParseCIDR(cidr)
		if block.Contains(ip) {
			return true
		}
	}
	return false
}

type visitRow struct {
	IP, Country, Region, City string
	Browser, OS, Device, Page string
	UserAgent                 string
}

func saveVisit(ctx context.Context, v visitRow) error {
	const q = `
		INSERT INTO visitor (ip, country, region, city, browser, os, device, user_agent,page,tanggal,waktu)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?,?,?,?)
	`
	tanggal := time.Now().Format("2006-01-02")
	waktu := time.Now().Format("15:04:05")
	_, err := config.DB.ExecContext(ctx, q,
		v.IP, v.Country, v.Region, v.City, v.Browser, v.OS, v.Device, v.UserAgent, v.Page,
		tanggal, waktu,
	)
	return err
}

func DetectVisitorRoute(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	DetectVisitor(w, r)
}

func shortHash(s string) string {
	sum := sha1.Sum([]byte(s))
	return hex.EncodeToString(sum[:8]) // 8 bytes cukup
}

func shouldLog(ctx context.Context, ip, ua, page string, ttl time.Duration) bool {
	// kunci dedupe: ip + hash(ua) + page
	key := fmt.Sprintf("visit:dedupe:%s:%s:%s", ip, shortHash(ua), page)
	ok, err := config.Redis.SetNX(ctx, key, 1, ttl).Result()
	if err != nil {
		// kalau Redis error, jangan panik—tetap log (return true)
		return true
	}
	return ok // true = belum ada → boleh log; false = sudah ada → skip
}
