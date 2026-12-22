package main

import (
	"encoding/json"
	"net/http"
	"net/netip"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/zxcv32/capture-maps/internal/service"
)

func main() {
	viper.AddConfigPath("configs")
	viper.SetConfigName("config")
	viper.BindEnv("google-maps.api_key", "GOOGLE_MAPS_API_KEY")
	viper.BindEnv("server.trusted_proxies", "TRUSTED_PROXIES")
	viper.BindEnv("ui.dir", "UI_DIR")
	viper.BindEnv("ui.google_maps_browser_key", "GOOGLE_MAPS_BROWSER_KEY")
	viper.AutomaticEnv()
	err := viper.ReadInConfig()
	if err != nil {
		log.Fatal(err.Error())
	}

	apiKey := viper.GetString("google-maps.api_key")
	if len(apiKey) == 0 {
		log.Fatalln("Google Maps API Key not set")
	}
	trustedProxies, err := service.ParseTrustedProxies(viper.GetString("server.trusted_proxies"))
	if err != nil {
		log.Fatalf("Invalid server.trusted_proxies: %v", err)
	}
	mux := newMux(apiKey, trustedProxies, viper.GetString("ui.dir"), viper.GetString("ui.google_maps_browser_key"))

	server := &http.Server{
		Addr:         ":" + viper.GetString("server.port"),
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second, // a full tile fan-out + merge can take a while
		IdleTimeout:  60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}

// newMux serves the API, plus the UI when both its directory and its browser key
// are configured. Without them, "/" redirects as configured in server.redirect.
func newMux(apiKey string, trustedProxies []netip.Prefix, uiDir string, browserKey string) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/print", service.RateLimit(trustedProxies, service.PrintHandler(apiKey)))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	if uiDir == "" || browserKey == "" {
		mux.HandleFunc("/", Home)
		return mux
	}
	mux.HandleFunc("/config.js", uiConfig(browserKey))
	mux.Handle("/", http.FileServer(http.Dir(uiDir)))
	return mux
}

// uiConfig hands the UI its settings at runtime, so published images contain no
// key. The browser key is public by design; restrict it by HTTP referrer.
func uiConfig(browserKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		config, err := json.Marshal(map[string]string{"googleMapsApiKey": browserKey, "apiHost": ""})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte("window.CAPTURE_MAPS_CONFIG = " + string(config) + ";\n"))
	}
}

func Home(writer http.ResponseWriter, request *http.Request) {
	http.Redirect(writer, request, viper.GetString("server.redirect"), http.StatusSeeOther)
}
