package models

import (
    "time"

    "go.mongodb.org/mongo-driver/bson/primitive"
)

type URL struct {
    ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    ShortCode   string             `bson:"shortCode" json:"shortCode"`
    OriginalURL string             `bson:"originalURL" json:"originalURL"`
    ClickCount  int64              `bson:"clickCount" json:"clickCount"`
    CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
}
