package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/BHUPE01/url-shortener/db"
	"github.com/BHUPE01/url-shortener/models"
	"github.com/BHUPE01/url-shortener/utils"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
)

func ShortenURL(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	shortCode := utils.GenerateShortCode(req.URL)

	url := models.URL{
		ShortCode:   shortCode,
		OriginalURL: req.URL,
		ClickCount:  0,
		CreatedAt:   time.Now(),
	}

	_, err := db.URLCollection.InsertOne(context.TODO(), url)
	if err != nil {
		http.Error(w, "URL already exists", http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"short_url": shortCode,
	})
}

func RedirectURL(w http.ResponseWriter, r *http.Request) {
	code := mux.Vars(r)["code"]

	var url models.URL
	err := db.URLCollection.FindOneAndUpdate(
		context.TODO(),
		bson.M{"shortCode": code},
		bson.M{"$inc": bson.M{"clickCount": 1}},
	).Decode(&url)

	if err != nil {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url.OriginalURL, http.StatusFound)
}

func GetURLInfo(w http.ResponseWriter, r *http.Request) {
	code := mux.Vars(r)["code"]

	var url models.URL
	err := db.URLCollection.FindOne(context.TODO(), bson.M{"shortCode": code}).Decode(&url)
	if err != nil {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(url)
}
