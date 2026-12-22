package main

import (
	"net/http"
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
	http.HandleFunc("/", Home)
	http.HandleFunc("/print", service.RateLimit(trustedProxies, service.PrintHandler(apiKey)))

	server := &http.Server{
		Addr:         ":" + viper.GetString("server.port"),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second, // a full tile fan-out + merge can take a while
		IdleTimeout:  60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}

func Home(writer http.ResponseWriter, request *http.Request) {
	http.Redirect(writer, request, viper.GetString("server.redirect"), http.StatusSeeOther)
}
