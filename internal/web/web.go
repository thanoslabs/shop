package web

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/thanoslabs/shop/internal/catalog"
)

//go:embed static/*
var staticFiles embed.FS

type Config struct {
	StoreName      string
	Tagline        string
	Currency       string
	AdminPass      string
	StorePass      string
	SessionKey     []byte
	DataDir        string
	ModelViewerURL string
}

type Site struct {
	store     *catalog.Store
	config    Config
	templates *template.Template
}

func New(store *catalog.Store, config Config) http.Handler {
	config.Currency = strings.ToUpper(config.Currency)
	if !validCurrency(config.Currency) {
		config.Currency = "USD"
	}
	funcs := template.FuncMap{"price": price, "priceInput": func(cents int64) string { return fmt.Sprintf("%.2f", float64(cents)/100) }}
	tmpl := template.Must(template.New("").Funcs(funcs).ParseFS(staticFiles, "static/*.html"))
	s := &Site{store: store, config: config, templates: tmpl}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /unlock", s.unlockPage)
	mux.HandleFunc("POST /unlock", s.unlock)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSubtree()))))
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /admin", s.admin)
	mux.HandleFunc("GET /admin/login", s.adminLoginPage)
	mux.HandleFunc("POST /admin/login", s.adminLogin)
	mux.HandleFunc("POST /admin/logout", s.adminLogout)
	mux.HandleFunc("POST /admin/products", s.saveProduct)
	mux.HandleFunc("POST /admin/products/delete", s.deleteProduct)
	mux.HandleFunc("POST /admin/settings", s.saveSettings)
	mux.HandleFunc("POST /api/offers", s.submitOffer)
	mux.HandleFunc("GET /uploads/", s.uploadedFile)
	return securityHeaders(s.storeGate(mux))
}

func staticSubtree() fs.FS {
	subtree, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}
	return subtree
}

type HomeData struct {
	Settings       catalog.Settings
	Products       []catalog.Product
	Categories     []string
	Query          string
	ActiveCategory string
	HasProducts    bool
	HasModels      bool
	ModelViewerURL string
}

func (s *Site) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	catalogData := s.store.Snapshot()
	if catalogData.Settings.Name == "" {
		catalogData.Settings.Name = s.config.StoreName
	}
	if catalogData.Settings.Tagline == "" {
		catalogData.Settings.Tagline = s.config.Tagline
	}
	if catalogData.Settings.Currency == "" {
		catalogData.Settings.Currency = s.config.Currency
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	products := make([]catalog.Product, 0, len(catalogData.Products))
	categoriesSet := map[string]bool{}
	for _, product := range catalogData.Products {
		if product.Category != "" {
			categoriesSet[product.Category] = true
		}
		if query != "" && !strings.Contains(strings.ToLower(product.Name), strings.ToLower(query)) {
			continue
		}
		if category != "" && product.Category != category {
			continue
		}
		products = append(products, product)
	}
	categories := make([]string, 0, len(categoriesSet))
	for value := range categoriesSet {
		categories = append(categories, value)
	}
	sort.Strings(categories)
	hasModels := false
	for _, product := range products {
		if product.ModelURL != "" {
			hasModels = true
			break
		}
	}
	data := HomeData{Settings: catalogData.Settings, Products: products, Categories: categories, Query: query, ActiveCategory: category, HasProducts: len(products) > 0, HasModels: hasModels, ModelViewerURL: s.config.ModelViewerURL}
	s.render(w, "index.html", data)
}

type AdminData struct {
	Settings catalog.Settings
	Products []catalog.Product
	Edit     catalog.Product
	Editing  bool
	Error    string
	Currency string
}

func (s *Site) admin(w http.ResponseWriter, r *http.Request) {
	if !s.adminAuthorized(r) {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}
	snapshot := s.store.Snapshot()
	if snapshot.Settings.Name == "" {
		snapshot.Settings.Name = s.config.StoreName
	}
	if snapshot.Settings.Tagline == "" {
		snapshot.Settings.Tagline = s.config.Tagline
	}
	if snapshot.Settings.Currency == "" {
		snapshot.Settings.Currency = s.config.Currency
	}
	data := AdminData{Settings: snapshot.Settings, Products: snapshot.Products, Currency: s.config.Currency}
	if id := r.URL.Query().Get("edit"); id != "" {
		if product, ok := s.store.Product(id); ok {
			data.Edit, data.Editing = product, true
		}
	}
	if !data.Editing {
		data.Edit.AcceptOffers = true
	}
	s.render(w, "admin.html", data)
}

func (s *Site) adminLoginPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, "login.html", nil)
}

func (s *Site) adminLogin(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		http.Error(w, "Origin check failed.", http.StatusForbidden)
		return
	}
	if !allowAuth(r) {
		http.Error(w, "Too many attempts. Wait a minute and try again.", http.StatusTooManyRequests)
		return
	}
	if s.config.AdminPass == "" {
		http.Error(w, "Admin access is disabled until ADMIN_PASSWORD is configured.", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	password := r.FormValue("password")
	if subtle.ConstantTimeCompare([]byte(password), []byte(s.config.AdminPass)) != 1 {
		http.Error(w, "Password did not match.", http.StatusUnauthorized)
		return
	}
	s.setCookie(w, r, "shop_admin", s.signedValue("admin"))
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (s *Site) adminLogout(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		http.Error(w, "Origin check failed.", http.StatusForbidden)
		return
	}
	s.clearCookie(w, r, "shop_admin")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Site) saveProduct(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		http.Error(w, "Origin check failed.", http.StatusForbidden)
		return
	}
	if !s.adminAuthorized(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		http.Error(w, "Invalid form or image is too large.", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	category := strings.TrimSpace(r.FormValue("category"))
	if name == "" || len(name) > 100 || category == "" || len(category) > 80 || len(r.FormValue("description")) > 2000 {
		http.Error(w, "Name and category are required.", http.StatusBadRequest)
		return
	}
	price, err := strconv.ParseFloat(strings.TrimSpace(r.FormValue("desired_price")), 64)
	if err != nil || price <= 0 || price > 100000000 {
		http.Error(w, "Enter a valid desired price.", http.StatusBadRequest)
		return
	}
	imageURL := strings.TrimSpace(r.FormValue("image_url"))
	modelURL := strings.TrimSpace(r.FormValue("model_url"))
	if imageURL != "" {
		parsed, err := url.ParseRequestURI(imageURL)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http" && !strings.HasPrefix(imageURL, "/")) {
			http.Error(w, "Use an HTTPS image URL or a local path.", http.StatusBadRequest)
			return
		}
	}
	if file, header, err := r.FormFile("image_file"); err == nil {
		defer file.Close()
		if header.Size > 5<<20 {
			http.Error(w, "Image must be 5 MB or smaller.", http.StatusBadRequest)
			return
		}
		content, readErr := io.ReadAll(io.LimitReader(file, (5<<20)+1))
		if readErr != nil || len(content) > 5<<20 {
			http.Error(w, "Could not read image.", http.StatusBadRequest)
			return
		}
		imageType := http.DetectContentType(content)
		extensions := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif"}
		extension, ok := extensions[imageType]
		if !ok {
			http.Error(w, "Upload a JPEG, PNG, WebP, or GIF image.", http.StatusBadRequest)
			return
		}
		idBytes := make([]byte, 12)
		if _, err := rand.Read(idBytes); err != nil {
			http.Error(w, "Could not save image.", http.StatusInternalServerError)
			return
		}
		fileName := hex.EncodeToString(idBytes) + extension
		uploadDir := filepath.Join(s.config.DataDir, "uploads")
		if err := os.MkdirAll(uploadDir, 0o750); err != nil {
			http.Error(w, "Could not save image.", http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(filepath.Join(uploadDir, fileName), content, 0o640); err != nil {
			http.Error(w, "Could not save image.", http.StatusInternalServerError)
			return
		}
		imageURL = "/uploads/" + fileName
	} else if err != http.ErrMissingFile {
		http.Error(w, "Could not read image upload.", http.StatusBadRequest)
		return
	}
	if modelURL != "" {
		parsed, err := url.ParseRequestURI(modelURL)
		path := modelURL
		if err == nil {
			path = parsed.Path
		}
		if err != nil || (parsed.Scheme != "https" && !strings.HasPrefix(modelURL, "/")) || (!strings.HasSuffix(strings.ToLower(path), ".glb") && !strings.HasSuffix(strings.ToLower(path), ".gltf")) {
			http.Error(w, "Use a secure HTTPS URL to a GLB or glTF model, or a local model path.", http.StatusBadRequest)
			return
		}
	}
	id := strings.TrimSpace(r.FormValue("id"))
	if id == "" {
		random := make([]byte, 8)
		if _, err := rand.Read(random); err != nil {
			http.Error(w, "Could not create product.", http.StatusInternalServerError)
			return
		}
		id = hex.EncodeToString(random)
	}
	product := catalog.Product{
		ID: id, Name: name, Category: category, Description: strings.TrimSpace(r.FormValue("description")),
		ImageURL: imageURL, ModelURL: modelURL, DesiredPriceCents: int64(price*100 + 0.5),
		AcceptOffers: r.FormValue("accept_offers") == "on", CreatedAt: time.Now().UTC(),
	}
	if err := s.store.UpsertProduct(product); err != nil {
		http.Error(w, "Could not save product.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (s *Site) deleteProduct(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		http.Error(w, "Origin check failed.", http.StatusForbidden)
		return
	}
	if !s.adminAuthorized(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	if err := s.store.DeleteProduct(r.FormValue("id")); err != nil {
		http.Error(w, "Could not delete product.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (s *Site) saveSettings(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		http.Error(w, "Origin check failed.", http.StatusForbidden)
		return
	}
	if !s.adminAuthorized(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	settings := catalog.Settings{
		Name: strings.TrimSpace(r.FormValue("name")), Tagline: strings.TrimSpace(r.FormValue("tagline")),
		Banner: strings.TrimSpace(r.FormValue("banner")), Currency: strings.ToUpper(strings.TrimSpace(r.FormValue("currency"))),
	}
	if settings.Name == "" {
		settings.Name = s.config.StoreName
	}
	if settings.Currency == "" {
		settings.Currency = s.config.Currency
	}
	if !validCurrency(settings.Currency) {
		http.Error(w, "Currency must be a three-letter code such as USD.", http.StatusBadRequest)
		return
	}
	if err := s.store.UpdateSettings(settings); err != nil {
		http.Error(w, "Could not save settings.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (s *Site) adminAuthorized(r *http.Request) bool {
	cookie, err := r.Cookie("shop_admin")
	return err == nil && s.validCookie(cookie.Value, "admin")
}

func (s *Site) setCookie(w http.ResponseWriter, r *http.Request, name, value string) {
	secure := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: 60 * 24 * 60 * 60})
}

func (s *Site) clearCookie(w http.ResponseWriter, r *http.Request, name string) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: "", Path: "/", HttpOnly: true, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", SameSite: http.SameSiteLaxMode, MaxAge: -1})
}

func (s *Site) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "Could not render page.", http.StatusInternalServerError)
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func validCurrency(value string) bool {
	if len(value) != 3 {
		return false
	}
	for _, char := range value {
		if char < 65 || char > 90 {
			return false
		}
	}
	return true
}

func price(cents int64, currency string) string {
	return fmt.Sprintf("%s %.2f", strings.ToUpper(currency), float64(cents)/100)
}
